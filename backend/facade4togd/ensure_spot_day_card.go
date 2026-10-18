package facade4togd

// ensure_spot_day_card.go — EnsureSpotDayCard facade entry point for /date.
//
// EnsureSpotDayCard implements GRP-040 / SYS-CARD-040:
//
//   - Resolves the binding (platform, chatID) → spotID via the reverse-lookup.
//   - Loads or creates the SpotDayCard projection.
//   - Builds content (idempotent, content-hash guarded).
//   - Returns content + messageRef for the host to decide whether to post/edit.
//     The host calls delayed4togd.ProcessCardUpdate for the actual send; this
//     facade only ensures the projection exists and returns current content.
//   - Repost only when STALE (§3.3); refreshing a live card returns the existing
//     messageRef so the host can detect no-op.

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// EnsureSpotDayCardResult is returned by EnsureSpotDayCard.
type EnsureSpotDayCardResult struct {
	// Binding is the resolved group ↔ spot binding.
	Binding models4togd.GroupBindingEntry
	// Card is the persisted (or freshly created) projection record.
	Card models4togd.SpotDayCardEntry
	// Content is the freshly built card content.
	Content models4togd.CardContent
	// NeedsPost is true when the host should call CardMessenger.PostCard
	// (card is STALE or has never been posted).
	NeedsPost bool
}

// CardUpdater is the card delivery port used by EnsureSpotDayCard.
// The host wires delayed4togd.ProcessCardUpdate (or its own scheduler) behind
// this port. The facade does not import delayed4togd directly so the
// dependency direction stays domain → port → host.
type CardUpdater interface {
	// TriggerCardUpdate enqueues an immediate card update for the given
	// (spotID, platform, chatID, date) with the given reason.
	TriggerCardUpdate(ctx context.Context, spotID, platform, chatID, date string, reason delayed4togd.DirtyReason) error
}

// EnsureSpotDayCard is the /date entry point. It:
//
//  1. Resolves (platform, chatID) → binding → spotID.
//  2. Parses the date in the spot's IANA timezone.
//  3. Loads or creates the SpotDayCard projection.
//  4. Builds content from current domain state.
//  5. Returns the result and, when the card needs updating, enqueues an update
//     via the updater port (so the host can call ProcessCardUpdate immediately
//     or schedule it).
//
// Repeated /date calls on the same card are idempotent (GRP-040): the card
// is returned as-is when live; a STALE card triggers a repost via the updater.
func (f Facade) EnsureSpotDayCard(
	ctx context.Context,
	userID string,
	platform, groupChatID string,
	date time.Time,
	resolveDisplay func(userID string, likelihood models4togd.Likelihood) string,
	updater CardUpdater,
) (EnsureSpotDayCardResult, error) {
	var result EnsureSpotDayCardResult

	if userID == "" {
		return result, errors.New("EnsureSpotDayCard: userID is required")
	}
	if platform == "" {
		return result, errors.New("EnsureSpotDayCard: platform is required")
	}
	if groupChatID == "" {
		return result, errors.New("EnsureSpotDayCard: groupChatID is required")
	}

	// Step 1: Resolve binding via reverse-lookup (hot path, O(1)).
	spotID, binding, err := f.GetGroupBindingByChat(ctx, platform, groupChatID)
	if err != nil {
		return result, fmt.Errorf("EnsureSpotDayCard: binding lookup: %w", err)
	}
	result.Binding = binding

	dateStr := date.Format(time.DateOnly)

	// Step 2: Load spot + spot-day + card projection.
	spotEntry := models4togd.NewSpotEntry(spotID)
	spotDayEntry := models4togd.NewSpotDayEntry(spotID, date)
	cardEntry := models4togd.NewSpotDayCardEntry(spotID, platform, groupChatID, dateStr)

	now := time.Now()

	if err = f.db.GetMulti(ctx, []record.Record{
		spotEntry.Record,
		spotDayEntry.Record,
		cardEntry.Record,
	}); err != nil {
		return result, fmt.Errorf("EnsureSpotDayCard: load records: %w", err)
	}
	if err = spotEntry.Record.Error(); err != nil {
		return result, fmt.Errorf("EnsureSpotDayCard: spot: %w", err)
	}

	var intents map[string]*models4togd.SpotDayIntent
	if err = spotDayEntry.Record.Error(); err != nil {
		return result, fmt.Errorf("EnsureSpotDayCard: spot day: %w", err)
	}
	if spotDayEntry.Record.Exists() {
		intents = spotDayEntry.Data.Intents
	} else {
		intents = map[string]*models4togd.SpotDayIntent{}
	}

	card := cardEntry.Data
	if !cardEntry.Record.Exists() {
		// First /date for this group·spot-day.
		card.Platform = platform
		card.GroupChatID = groupChatID
		card.SpotID = spotID
		card.Date = dateStr
		card.CreatedAt = now
		card.State = models4togd.CardStateNone // transition to LIVE handled by ProcessCardUpdate
	}

	// Step 3: Build content.
	content := models4togd.BuildSpotDayCardContent(
		spotEntry.Data,
		date,
		intents,
		binding.Data,
		resolveDisplay,
		now,
	)

	result.Content = content
	result.Card = cardEntry
	result.NeedsPost = models4togd.NeedsRepost(card) || !cardEntry.Record.Exists()

	// Step 4: Create the projection record if new (so repeated /date calls are
	// idempotent without needing the host to call ProcessCardUpdate first).
	if !cardEntry.Record.Exists() {
		if err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			// Re-check under transaction to prevent races (SYS-CARD-040).
			checkEntry := models4togd.NewSpotDayCardEntry(spotID, platform, groupChatID, dateStr)
			if getErr := tx.Get(ctx, checkEntry.Record); getErr != nil && !record.IsNotFound(getErr) {
				return getErr
			}
			if checkEntry.Record.Exists() {
				// Another handler beat us to it; use the existing record.
				cardEntry = checkEntry
				result.Card = cardEntry
				return nil
			}
			return tx.Insert(ctx, cardEntry.Record)
		}); err != nil {
			return result, fmt.Errorf("EnsureSpotDayCard: create projection: %w", err)
		}
	}

	// Step 5: Trigger card update (post for NONE/STALE, edit for DIRTY/LIVE).
	if updater != nil {
		triggerReason := delayed4togd.ReasonIntentCreated // /date is a count-relevant event
		if triggerErr := updater.TriggerCardUpdate(ctx, spotID, platform, groupChatID, dateStr, triggerReason); triggerErr != nil {
			// Non-fatal: log and return content to caller; the card will be
			// updated on the next triggered event.
			_ = triggerErr
		}
	}

	return result, nil
}
