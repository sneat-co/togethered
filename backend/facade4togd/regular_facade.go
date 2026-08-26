package facade4togd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
	"github.com/strongo/validation"
)

// parseDate parses a yyyy-mm-dd occurrence date.
func parseDate(date string) (time.Time, error) {
	return time.Parse(time.DateOnly, date)
}

// logusWarn is a thin wrapper so REC ops log non-fatal side-effect failures the
// same way SetIntent does.
func logusWarn(ctx context.Context, format string, args ...any) {
	logus.Warningf(ctx, format, args...)
}

// Regular activities (REC family) facade ops. A Regular Activity is a
// Calendarius recurring happening + a ToGethered overlay in the spot space; all
// happening/overlay/adjustment writes cross the RegularScheduleStore port, and
// occurrence expansion crosses the OccurrenceExpander port (ports.go). This
// facade owns the DOMAIN rules (membership, clamp, pause, provisional-intent
// policy) and delegates only mechanics.
//
// The provisional intents these ops touch are ordinary IntentDbo's flagged
// origin: occurrence — created by the horizon job (delayed4togd), edited/cancelled
// by the same INT-040/INT-050 paths as hand-posted intents.

// errNoScheduleStore is returned when a REC op runs on a Facade whose
// RegularScheduleStore was not wired (WithRegularScheduleStore).
var errNoScheduleStore = errors.New("facade4togd: RegularScheduleStore port not wired (call WithRegularScheduleStore)")

func (f Facade) requireScheduleStore() error {
	if f.schedules == nil {
		return errNoScheduleStore
	}
	return nil
}

// CreateRegularActivityRequest creates a recurring activity (REC-010). Weekly may
// be empty for a "when conditions suit" activity (MVP-lite).
type CreateRegularActivityRequest struct {
	SpotID     string
	Title      string
	Activities []string
	Weekly     []models4togd.RegularWeeklySlot
	// TzHint is the spot's IANA timezone (slot times are wall-clock local to it).
	TzHint string
	// CreatorDefaultLikelihood is the creator's seed default likelihood. Empty
	// defaults to likely; anything above likely is clamped (§2.1).
	CreatorDefaultLikelihood models4togd.Likelihood
}

// Validate validates the create request.
func (r CreateRegularActivityRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.Title == "" {
		return validation.NewErrRequestIsMissingRequiredField("title")
	}
	if len(r.Activities) == 0 {
		return validation.NewErrRequestIsMissingRequiredField("activities")
	}
	for i, s := range r.Weekly {
		if err := s.Validate(); err != nil {
			return validation.NewErrBadRequestFieldValue(fmt.Sprintf("weekly[%d]", i), err.Error())
		}
	}
	return nil
}

// CreateRegularActivity creates the recurring happening + overlay via the
// ScheduleStore, with the creator as the first member at their (clamped) default
// likelihood (REC-010: "creator becomes first member (likely by default)").
func (f Facade) CreateRegularActivity(ctx context.Context, userID string, r CreateRegularActivityRequest) (models4togd.RegularActivity, error) {
	if err := f.requireScheduleStore(); err != nil {
		return models4togd.RegularActivity{}, err
	}
	if userID == "" {
		return models4togd.RegularActivity{}, errors.New("CreateRegularActivity got empty userID")
	}
	if err := r.Validate(); err != nil {
		return models4togd.RegularActivity{}, err
	}
	// Ensure the spot space exists (records live under spaces/spot~{spotID}/...).
	if _, err := f.spotSpaces.EnsureSpotSpace(ctx, r.SpotID); err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("failed to ensure spot space: %w", err)
	}
	overlay := models4togd.RegularOverlay{
		SpotID:             r.SpotID,
		Activities:         r.Activities,
		NotifyHorizonHours: models4togd.NotifyHorizonHoursDefault,
	}
	overlay = overlay.WithMember(userID, models4togd.RegularMember{
		DefaultLikelihood: models4togd.ClampDefaultLikelihood(r.CreatorDefaultLikelihood),
	})
	if err := overlay.Validate(); err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("invalid overlay: %w", err)
	}
	spec := RegularActivitySpec{
		SpotID:     r.SpotID,
		Title:      r.Title,
		Activities: r.Activities,
		Weekly:     r.Weekly,
		TzHint:     r.TzHint,
		Overlay:    overlay,
	}
	happeningID, err := f.schedules.CreateRegular(ctx, spec)
	if err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("failed to create recurring happening: %w", err)
	}
	return models4togd.RegularActivity{
		HappeningID: happeningID,
		SpotID:      r.SpotID,
		Active:      true,
		TzHint:      r.TzHint,
		Slots:       r.Weekly,
		Overlay:     overlay,
	}, nil
}

// ListSpotRegulars returns the active recurring activities at one spot — the
// discovery step before JoinRegular (a caller who only knows the spot needs to
// pick a happeningID). It filters the cross-space active list by spotID.
func (f Facade) ListSpotRegulars(ctx context.Context, spotID string) ([]models4togd.RegularActivity, error) {
	if err := f.requireScheduleStore(); err != nil {
		return nil, err
	}
	if spotID == "" {
		return nil, validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	all, err := f.schedules.ListActiveRegulars(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]models4togd.RegularActivity, 0, len(all))
	for _, a := range all {
		if a.SpotID == spotID {
			out = append(out, a)
		}
	}
	return out, nil
}

// JoinRegular adds the user as a member at the given default likelihood
// (REC-020; empty/above-likely clamped to likely). Re-joining updates the
// default (idempotent last-write-wins on the member entry).
func (f Facade) JoinRegular(ctx context.Context, userID, spotID, happeningID string, defaultLikelihood models4togd.Likelihood) (models4togd.RegularActivity, error) {
	return f.mutateOverlay(ctx, userID, spotID, happeningID, func(a models4togd.RegularActivity) (models4togd.RegularOverlay, error) {
		return a.Overlay.WithMember(userID, models4togd.RegularMember{
			DefaultLikelihood: models4togd.ClampDefaultLikelihood(defaultLikelihood),
		}), nil
	})
}

// LeaveRegular removes the user's membership (REC-020). Leaving when not a member
// is a no-op. Outstanding provisional intents are not touched here — a member who
// leaves keeps any already-materialised occurrence intent and can skip/cancel it
// via the normal INT paths.
func (f Facade) LeaveRegular(ctx context.Context, userID, spotID, happeningID string) (models4togd.RegularActivity, error) {
	return f.mutateOverlay(ctx, userID, spotID, happeningID, func(a models4togd.RegularActivity) (models4togd.RegularOverlay, error) {
		return a.Overlay.WithoutMember(userID), nil
	})
}

// PauseRegular sets the member's pausedUntil (REC-050); no provisional intents
// are generated for occurrences before that date. until is yyyy-mm-dd; empty
// clears the pause.
func (f Facade) PauseRegular(ctx context.Context, userID, spotID, happeningID, until string) (models4togd.RegularActivity, error) {
	return f.mutateOverlay(ctx, userID, spotID, happeningID, func(a models4togd.RegularActivity) (models4togd.RegularOverlay, error) {
		m, ok := a.Member(userID)
		if !ok {
			return models4togd.RegularOverlay{}, validation.NewErrBadRequestFieldValue("userID", "is not a member of this activity")
		}
		m.PausedUntil = until
		return a.Overlay.WithMember(userID, m), nil
	})
}

// mutateOverlay reads the activity, applies the overlay transform, validates,
// and writes it back via the ScheduleStore (overlay-only; slots untouched).
func (f Facade) mutateOverlay(
	ctx context.Context,
	userID, spotID, happeningID string,
	transform func(models4togd.RegularActivity) (models4togd.RegularOverlay, error),
) (models4togd.RegularActivity, error) {
	if err := f.requireScheduleStore(); err != nil {
		return models4togd.RegularActivity{}, err
	}
	if userID == "" || spotID == "" || happeningID == "" {
		return models4togd.RegularActivity{}, errors.New("mutateOverlay got empty userID/spotID/happeningID")
	}
	activity, err := f.schedules.ReadRegular(ctx, spotID, happeningID)
	if err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("failed to read regular activity: %w", err)
	}
	overlay, err := transform(activity)
	if err != nil {
		return models4togd.RegularActivity{}, err
	}
	if err = overlay.Validate(); err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("invalid overlay after mutation: %w", err)
	}
	if err = f.schedules.UpdateOverlay(ctx, spotID, happeningID, overlay); err != nil {
		return models4togd.RegularActivity{}, fmt.Errorf("failed to update overlay: %w", err)
	}
	activity.Overlay = overlay
	return activity, nil
}

// SkipOccurrence records a per-occurrence skip (REC-040): the member's
// provisional intent for that date is dropped to `no`, silently (§2.1 — a `no`
// never notifies followers). It updates the ordinary provisional intent in
// place (INT-050 semantics), so co-presence retraction and card updates behave
// normally via the scheduler's material-change path. Skipping an
// absent/already-`no` intent is a friendly no-op.
func (f Facade) SkipOccurrence(ctx context.Context, userID, spotID, date string) (skipped bool, err error) {
	return f.changeOccurrenceLikelihood(ctx, userID, spotID, date, models4togd.LikelihoodNo)
}

// changeOccurrenceLikelihood finds the user's intent on (spotID, date) via the
// spot-day, and updates its likelihood in place. Returns false when there is no
// such intent (no-op) or the likelihood already matches.
func (f Facade) changeOccurrenceLikelihood(ctx context.Context, userID, spotID, date string, lk models4togd.Likelihood) (changed bool, err error) {
	d, err := parseDate(date)
	if err != nil {
		return false, validation.NewErrBadRequestFieldValue("date", err.Error())
	}
	if userID == "" || spotID == "" {
		return false, errors.New("changeOccurrenceLikelihood got empty userID/spotID")
	}
	var intentID string
	var material bool
	err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Reset every value captured out of this closure on entry: a retried
		// attempt (e.g. after a write-conflict abort) must not inherit a prior
		// attempt's intentID/material/changed when this run takes an earlier
		// no-op return path.
		intentID = ""
		material = false
		changed = false
		spotDay := models4togd.NewSpotDayEntry(spotID, d)
		if e := tx.Get(ctx, spotDay.Record); e != nil {
			if record.IsNotFound(e) {
				return nil // no spot-day → no intent to change
			}
			return e
		}
		id, dayIntent := spotDay.Data.GetIntentByUserID(userID)
		if dayIntent == nil {
			return nil // no intent for this user on this day
		}
		intentID = id
		if dayIntent.Likelihood == lk {
			return nil // already at target likelihood
		}
		intent := models4togd.NewIntentEntry(spotID, id)
		if e := tx.Get(ctx, intent.Record); e != nil {
			return e
		}
		oldBase := intent.Data.IntentBase
		intent.Data.Likelihood = lk
		dayIntent.Likelihood = lk
		if e := tx.Update(ctx, intent.Key, []update.Update{
			update.ByFieldName("likelihood", lk),
		}); e != nil {
			return e
		}
		if e := tx.Update(ctx, spotDay.Key, []update.Update{
			update.ByFieldPath([]string{"intents", id}, dayIntent),
		}); e != nil {
			return e
		}
		changed = true
		_, material = delayed4togd.IsMaterialChange(oldBase, intent.Data.IntentBase, date, date, spotID, spotID)
		return nil
	})
	if err != nil {
		return false, fmt.Errorf("failed to change occurrence likelihood: %w", err)
	}
	if changed && material {
		// INT-050: a drop to `no` is not a material re-notify (materiality only
		// fires on a raise); still, run co-presence re-eval like any change.
		if e := f.EvaluateCoPresence(ctx, spotID, intentID); e != nil {
			logusWarn(ctx, "co-presence re-eval after occurrence skip failed: %v", e)
		}
	} else if changed {
		if e := f.EvaluateCoPresence(ctx, spotID, intentID); e != nil {
			logusWarn(ctx, "co-presence re-eval after occurrence change failed: %v", e)
		}
	}
	return changed, nil
}

// ChangeOccurrence applies an INT-040 field edit to the member's provisional
// intent for that date (REC-040 "[Change] → INT-040 on the provisional intent").
// It delegates to SetIntent, which upserts per (user, spot, date) — the change
// never touches the recurring pattern. Returns a bad-request error if no
// provisional (or own) intent exists for that occurrence yet.
func (f Facade) ChangeOccurrence(ctx context.Context, userID string, r SetIntentRequest) (models4togd.IntentEntry, error) {
	date := r.Arrival.Format("2006-01-02")
	ok, err := f.ownIntentExists(ctx, userID, r.SpotID, date)
	if err != nil {
		return models4togd.IntentEntry{}, err
	}
	if !ok {
		return models4togd.IntentEntry{}, validation.NewErrBadRequestFieldValue("date", "no occurrence intent to change on this date")
	}
	return f.SetIntent(ctx, userID, r)
}

// ownIntentExists reports whether the user has any intent on (spotID, date).
func (f Facade) ownIntentExists(ctx context.Context, userID, spotID, date string) (bool, error) {
	d, err := parseDate(date)
	if err != nil {
		return false, validation.NewErrBadRequestFieldValue("date", err.Error())
	}
	spotDay := models4togd.NewSpotDayEntry(spotID, d)
	if err = f.db.Get(ctx, spotDay.Record); err != nil {
		if record.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	_, dayIntent := spotDay.Data.GetIntentByUserID(userID)
	return dayIntent != nil, nil
}
