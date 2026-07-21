package delayed4togd

// process_card_update.go — orchestrates the full card update cycle.
//
// ProcessCardUpdate is the service function called by the host's delayed
// handler when a card is due for an update. It:
//
//  1. Loads the card projection and spot-day from DB.
//  2. Builds content via BuildSpotDayCardContent.
//  3. Computes the content hash; skips the platform call if unchanged (SYS-CARD-020).
//  4. Edits or reposts the card according to the state machine (§3.3).
//  5. Persists the updated projection.
//
// The CardContentHasher port is satisfied by a plain function var in this
// package (SHA-256 based) so no crypto import is required in caller packages.

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
)

// HashCardContent computes the content hash used as RenderedVersion.
// It serialises content to canonical JSON and returns the first 16 hex chars
// of the SHA-256 digest.  This is the default implementation used by
// ProcessCardUpdate; callers may override it in tests.
func HashCardContent(content models4togd.CardContent) string {
	b, _ := json.Marshal(content)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}

// ProcessCardUpdate is the top-level orchestrator for a single card update
// cycle. It is called by the host's delayed task handler with a DB reference,
// the CardMessenger adapter, and the card's identity (spotID, platform,
// groupChatID, date).
//
//   - resolveDisplay is the visibility resolver (see BuildSpotDayCardContent doc).
//     Pass nil to get aggregate-only rendering (no names).
//   - reason is the DirtyReason that triggered this update; used by
//     ShouldEditNow for throttle decisions.
//   - now is the caller's clock (allows deterministic tests).
func ProcessCardUpdate(
	ctx context.Context,
	db dal.DB,
	messenger CardMessenger,
	spotID, platform, groupChatID, date string,
	resolveDisplay func(userID string, likelihood models4togd.Likelihood) string,
	reason DirtyReason,
	now time.Time,
) error {
	logus.Infof(ctx, "ProcessCardUpdate spot=%s platform=%s chat=%s date=%s reason=%s",
		spotID, platform, groupChatID, date, reason)

	// Parse date for spot-day lookup.
	parsedDate, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return fmt.Errorf("invalid date %q: %w", date, err)
	}

	// Load records (card projection + spot + spot-day) in one batch.
	cardEntry := models4togd.NewSpotDayCardEntry(spotID, platform, groupChatID, date)
	spotEntry := models4togd.NewSpotEntry(spotID)
	spotDayEntry := models4togd.NewSpotDayEntry(spotID, parsedDate)
	bindingEntry := models4togd.NewGroupBindingEntry(spotID, platform, groupChatID)

	if err = db.GetMulti(ctx, []record.Record{
		cardEntry.Record,
		spotEntry.Record,
		spotDayEntry.Record,
		bindingEntry.Record,
	}); err != nil {
		// GetMulti wraps not-found errors per-record; check critical ones.
		return fmt.Errorf("ProcessCardUpdate: load failed: %w", err)
	}

	// Card may not exist yet (first /date invocation creates it).
	if err = cardEntry.Record.Error(); err != nil && !record.IsNotFound(err) {
		return fmt.Errorf("card record error: %w", err)
	}
	if err = spotEntry.Record.Error(); err != nil {
		return fmt.Errorf("spot record error: %w", err)
	}
	if err = bindingEntry.Record.Error(); err != nil {
		return fmt.Errorf("binding record error: %w", err)
	}

	card := cardEntry.Data
	if !cardEntry.Record.Exists() {
		card.Platform = platform
		card.GroupChatID = groupChatID
		card.SpotID = spotID
		card.Date = date
		card.CreatedAt = now
	}

	// Archived cards are never updated.
	if models4togd.IsArchived(card) {
		logus.Infof(ctx, "ProcessCardUpdate: card is archived, skipping")
		return nil
	}

	// Throttle check for non-forced paths.
	if !ShouldEditNow(card, now, reason) {
		logus.Infof(ctx, "ProcessCardUpdate: throttled, skipping edit")
		return nil
	}

	// Build content.
	var intents map[string]*models4togd.SpotDayIntent
	if err = spotDayEntry.Record.Error(); err != nil {
		if !record.IsNotFound(err) {
			return fmt.Errorf("spot day error: %w", err)
		}
		// No spot-day yet → empty intents (card still needs to be posted).
		intents = map[string]*models4togd.SpotDayIntent{}
	} else {
		intents = spotDayEntry.Data.Intents
	}

	content := models4togd.BuildSpotDayCardContent(
		spotEntry.Data,
		parsedDate,
		intents,
		bindingEntry.Data,
		resolveDisplay,
		now,
	)

	newHash := HashCardContent(content)

	// No-op guard (SYS-CARD-020): skip if content hasn't changed.
	if card.RenderedVersion == newHash && card.MessageRef != "" {
		logus.Infof(ctx, "ProcessCardUpdate: content unchanged (hash=%s), skipping", newHash)
		return nil
	}

	// Determine whether to edit or repost.
	var newMsgRef string
	if models4togd.NeedsRepost(card) {
		// STALE or first post → PostCard.
		newMsgRef, err = messenger.PostCard(ctx, bindingEntry.Data, content)
		if err != nil {
			return fmt.Errorf("PostCard failed: %w", err)
		}
		if txErr := models4togd.TransitionToLive(card, newMsgRef, newHash, now); txErr != nil {
			return txErr
		}
	} else {
		// LIVE or DIRTY → EditCard.
		editErr := messenger.EditCard(ctx, bindingEntry.Data, card.MessageRef, content)
		if editErr != nil {
			if errors.Is(editErr, ErrMessageGone) || errors.Is(editErr, ErrEditRejected) {
				// Transition to STALE then repost immediately.
				if txErr := models4togd.TransitionToStale(card); txErr != nil {
					return txErr
				}
				newMsgRef, err = messenger.PostCard(ctx, bindingEntry.Data, content)
				if err != nil {
					return fmt.Errorf("PostCard after stale failed: %w", err)
				}
				if txErr := models4togd.TransitionToLive(card, newMsgRef, newHash, now); txErr != nil {
					return txErr
				}
			} else {
				return fmt.Errorf("EditCard failed: %w", editErr)
			}
		} else {
			if txErr := models4togd.TransitionToLive(card, card.MessageRef, newHash, now); txErr != nil {
				return txErr
			}
		}
	}

	// Persist updated card projection.
	return db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if cardEntry.Record.Exists() {
			updates := []update.Update{
				update.ByFieldName("state", card.State),
				update.ByFieldName("messageRef", card.MessageRef),
				update.ByFieldName("renderedVersion", card.RenderedVersion),
				update.ByFieldName("lastEditAt", card.LastEditAt),
			}
			return tx.Update(ctx, cardEntry.Key, updates)
		}
		return tx.Insert(ctx, cardEntry.Record)
	})
}

// MarkCardsDirty marks all cards for a spot-day as dirty, to be re-rendered.
// It is called when any domain event that affects card content occurs
// (intent create/change/cancel/visibility-change, lift change, merge).
//
// The DB write transitions LIVE cards to DIRTY and is idempotent (DIRTY and
// STALE cards stay as-is — the pending update already covers the new change).
func MarkCardsDirty(ctx context.Context, db dal.DB, spotID, date string, reason DirtyReason) error {
	logus.Infof(ctx, "MarkCardsDirty spot=%s date=%s reason=%s", spotID, date, reason)

	// Query all cards for this spot-day across all platforms/groups.
	// Cards are stored under spaces/spot~{spotID}/ext/togethered/cards/.
	extKey := models4togd.NewSpotExtKey(spotID)
	q := dal.From(dal.NewCollectionRef(models4togd.CardsCollection, "", extKey)).
		NewQuery().
		WhereField("date", dal.Equal, date).
		Limit(100)

	query := q.SelectIntoRecord(func() record.Record {
		return record.NewRecordWithIncompleteKey(models4togd.CardsCollection, reflect.String, new(models4togd.SpotDayCardDbo))
	})

	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, query, db)
	if err != nil {
		return fmt.Errorf("MarkCardsDirty query failed: %w", err)
	}

	for _, rec := range records {
		card := rec.Data().(*models4togd.SpotDayCardDbo)
		if models4togd.IsArchived(card) {
			continue
		}
		if txErr := models4togd.TransitionToDirty(card); txErr != nil {
			logus.Warningf(ctx, "MarkCardsDirty: TransitionToDirty failed for %s: %v", rec.Key().String(), txErr)
			continue
		}
		if err2 := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Update(ctx, rec.Key(), []update.Update{
				update.ByFieldName("state", card.State),
			})
		}); err2 != nil {
			logus.Warningf(ctx, "MarkCardsDirty: update failed for %s: %v", rec.Key().String(), err2)
		}
	}
	return nil
}
