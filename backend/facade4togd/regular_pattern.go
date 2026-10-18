package facade4togd

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
)

// reflectString is the key kind used by the intent collection-group queries.
var reflectString = reflect.String

// EditRegularPatternRequest edits the weekly pattern of a recurring activity
// (REC-060 "move Thursdays to 19:00").
type EditRegularPatternRequest struct {
	SpotID      string
	HappeningID string
	// Weekly is the new weekly slot set (empty turns it into "when conditions
	// suit"). Validated per-slot.
	Weekly []models4togd.RegularWeeklySlot
	TzHint string
}

// Validate validates the pattern-edit request.
func (r EditRegularPatternRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.HappeningID == "" {
		return validation.NewErrRequestIsMissingRequiredField("happeningID")
	}
	for i, s := range r.Weekly {
		if err := s.Validate(); err != nil {
			return validation.NewErrBadRequestFieldValue(fmt.Sprintf("weekly[%d]", i), err.Error())
		}
	}
	return nil
}

// EditPatternResult reports the outcome of EditPattern, splitting the horizon's
// occurrences into those that must be regenerated vs those already notified.
//
// SYS-SCH-050: "pattern edits regenerate only un-notified occurrences;
// already-notified occurrences get a change notice instead". This module
// computes the boundary from the occurrence-processed idempotency records; the
// caller (horizon job or command handler) acts on the two lists.
type EditPatternResult struct {
	Activity models4togd.RegularActivity
	// RegenerateDates are occurrence dates (yyyy-mm-dd) in the checked window
	// whose notices have NOT been sent — safe to (re)generate against the new
	// pattern. Sorted ascending.
	RegenerateDates []string
	// NotifiedDates are occurrence dates already processed (notified) — these
	// must NOT be silently regenerated; they get change notices (NTF-020).
	// Sorted ascending.
	NotifiedDates []string
}

// EditPattern replaces the weekly slots via the ScheduleStore, then classifies
// the OLD pattern's occurrences within [from, to) into notified vs
// to-regenerate by consulting the per-occurrence processed markers. The window
// SHOULD span at least the notify horizon (T-0..48h) so the boundary is
// meaningful; callers typically pass from=now, to=now+horizon.
//
// The write happens first (last-write-wins on the pattern); the classification
// is a read of the processed records that existed BEFORE any regeneration, so
// already-notified occurrences are protected.
func (f Facade) EditPattern(
	ctx context.Context,
	r EditRegularPatternRequest,
	expander OccurrenceExpander,
	from, to time.Time,
) (EditPatternResult, error) {
	if err := f.requireScheduleStore(); err != nil {
		return EditPatternResult{}, err
	}
	if err := r.Validate(); err != nil {
		return EditPatternResult{}, err
	}
	if expander == nil {
		return EditPatternResult{}, errors.New("EditPattern requires an OccurrenceExpander")
	}
	activity, err := f.schedules.ReadRegular(ctx, r.SpotID, r.HappeningID)
	if err != nil {
		return EditPatternResult{}, fmt.Errorf("failed to read regular activity: %w", err)
	}

	// Classify the CURRENT (pre-edit) occurrences before mutating the pattern,
	// so notified occurrences are protected against the new pattern's shape.
	occs, err := expander.Occurrences(ctx, r.SpotID, r.HappeningID, from, to)
	if err != nil {
		return EditPatternResult{}, fmt.Errorf("failed to expand occurrences: %w", err)
	}
	var regen, notified []string
	for _, occ := range occs {
		processed, e := f.occurrenceProcessed(ctx, r.SpotID, r.HappeningID, occ.Date)
		if e != nil {
			return EditPatternResult{}, e
		}
		if processed {
			notified = append(notified, occ.Date)
		} else {
			regen = append(regen, occ.Date)
		}
	}

	if err = f.schedules.EditPattern(ctx, r.SpotID, r.HappeningID, r.Weekly, r.TzHint); err != nil {
		return EditPatternResult{}, fmt.Errorf("failed to edit pattern: %w", err)
	}
	activity.Slots = r.Weekly
	if r.TzHint != "" {
		activity.TzHint = r.TzHint
	}

	sort.Strings(regen)
	sort.Strings(notified)
	return EditPatternResult{
		Activity:        activity,
		RegenerateDates: regen,
		NotifiedDates:   notified,
	}, nil
}

// occurrenceProcessed reports whether the (happeningID, date) occurrence has a
// processed marker (i.e. its spot-day was materialised and notices sent).
func (f Facade) occurrenceProcessed(ctx context.Context, spotID, happeningID, date string) (bool, error) {
	entry := models4togd.NewRegularOccurrenceProcessedEntry(spotID, happeningID, date)
	if err := f.db.Get(ctx, entry.Record); err != nil {
		if record.IsNotFound(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// AdjustOccurrence records a single-date cancel or modify against the recurring
// pattern (REC-060 "Move this Thursday to 19:00" / cancel one date) via the
// ScheduleStore. Overrides never touch the pattern's other occurrences.
func (f Facade) AdjustOccurrence(ctx context.Context, adj RegularOccurrenceAdjustment) error {
	if err := f.requireScheduleStore(); err != nil {
		return err
	}
	if adj.HappeningID == "" {
		return validation.NewErrRequestIsMissingRequiredField("happeningID")
	}
	if adj.Date == "" {
		return validation.NewErrRequestIsMissingRequiredField("date")
	}
	if _, err := parseDate(adj.Date); err != nil {
		return validation.NewErrBadRequestFieldValue("date", err.Error())
	}
	if !adj.CancelDate && adj.Modify == nil {
		return validation.NewErrBadRequestFieldValue("adjustment", "must set either cancelDate or modify")
	}
	if adj.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if adj.Modify != nil {
		if err := adj.Modify.Validate(); err != nil {
			return validation.NewErrBadRequestFieldValue("modify", err.Error())
		}
	}
	return f.schedules.AdjustOccurrence(ctx, adj.SpotID, adj)
}

// cancelProvisionalIntents drops every outstanding provisional intent (origin
// == occurrence, OccurrenceRef prefixed with the happeningID, likelihood != no)
// for the happening to `no`, SILENTLY (no fan-out). Returns the affected IDs.
func (f Facade) cancelProvisionalIntents(ctx context.Context, spotID, happeningID string) ([]string, error) {
	source := dal.NewCollectionRef(models4togd.IntentsCollection, "i", models4togd.NewSpotExtKey(spotID))
	query := dal.From(source).NewQuery().
		Where(dal.WhereField("origin", dal.Equal, models4togd.IntentOriginOccurrence)).
		Limit(1000).
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithIncompleteKey(models4togd.IntentsCollection, reflectString, new(models4togd.IntentDbo))
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, query, f.db)
	if err != nil {
		return nil, fmt.Errorf("failed to query provisional intents: %w", err)
	}
	prefix := happeningID + "@"
	var affected []string
	for _, rec := range records {
		dbo := rec.Data().(*models4togd.IntentDbo)
		if len(dbo.OccurrenceRef) < len(prefix) || dbo.OccurrenceRef[:len(prefix)] != prefix {
			continue // different happening
		}
		if dbo.Likelihood == models4togd.LikelihoodNo {
			continue // already cancelled
		}
		intentID := rec.Key().ID.(string)
		var cancelled bool
		if e := f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			intent := models4togd.NewIntentEntry(spotID, intentID)
			if ge := tx.Get(ctx, intent.Record); ge != nil {
				if record.IsNotFound(ge) {
					return nil
				}
				return ge
			}
			intent.Data.Likelihood = models4togd.LikelihoodNo
			if ue := tx.Update(ctx, intent.Key, []update.Update{
				update.ByFieldName("likelihood", models4togd.LikelihoodNo),
			}); ue != nil {
				return ue
			}
			cancelled = true
			return nil
		}); e != nil {
			return affected, fmt.Errorf("failed to silently cancel provisional intent %s: %w", intentID, e)
		}
		if cancelled {
			affected = append(affected, intentID)
		}
	}
	sort.Strings(affected)
	return affected, nil
}

// CancelRegularResult reports the outcome of cancelling a recurring activity.
type CancelRegularResult struct {
	// CancelledIntentIDs are the provisional (occurrence) intents that were
	// cancelled silently (SYS-SCH-050: "outstanding provisional intents
	// cancelled silently").
	CancelledIntentIDs []string
	// NotifiedMembers are the members who received the single cancellation
	// notice (SYS-SCH-050: "members notified once").
	NotifiedMembers []string
}

// CancelRegular cancels a recurring activity (REC-060 / SYS-SCH-050): the
// happening is set to canceled, every OUTSTANDING provisional intent (origin ==
// occurrence, likelihood != no) for this happening is cancelled silently, and
// each member is sent EXACTLY ONE cancellation notice via the NotificationSender
// port.
//
// "Cancelled silently" means: the provisional intents are dropped to `no` (soft
// cancel, honesty rule) WITHOUT the usual fan-out — no per-intent notices are
// emitted. The only notification is the one-per-member activity-cancelled notice.
func (f Facade) CancelRegular(ctx context.Context, spotID, happeningID string, sender delayed4togd.NotificationSender) (CancelRegularResult, error) {
	var result CancelRegularResult
	if err := f.requireScheduleStore(); err != nil {
		return result, err
	}
	if spotID == "" || happeningID == "" {
		return result, errors.New("CancelRegular got empty spotID/happeningID")
	}
	activity, err := f.schedules.ReadRegular(ctx, spotID, happeningID)
	if err != nil {
		return result, fmt.Errorf("failed to read regular activity: %w", err)
	}

	// 1) Cancel the happening (recurring-activities.md §4).
	if err = f.schedules.CancelRegular(ctx, spotID, happeningID); err != nil {
		return result, fmt.Errorf("failed to cancel happening: %w", err)
	}

	// 2) Silently cancel outstanding provisional intents for this happening.
	cancelledIDs, err := f.cancelProvisionalIntents(ctx, spotID, happeningID)
	if err != nil {
		return result, err
	}
	result.CancelledIntentIDs = cancelledIDs

	// 3) One cancellation notice per member (SYS-SCH-050).
	if sender != nil {
		now := time.Now()
		members := make([]string, 0, len(activity.Overlay.Members))
		for userID := range activity.Overlay.Members {
			members = append(members, userID)
		}
		sort.Strings(members)
		for _, userID := range members {
			nr := delayed4togd.AddNotificationRequest{
				Extension:   "togethered",
				UserID:      userID,
				SubjectKind: "regularActivity",
				SubjectID:   happeningID,
				SpotID:      spotID,
				EventID:     "canceled",
				CreateAt:    now,
				NotBefore:   now,
			}
			if e := sender.AddNotification(ctx, nr); e != nil {
				return result, fmt.Errorf("failed to send cancellation notice to %s: %w", userID, e)
			}
			result.NotifiedMembers = append(result.NotifiedMembers, userID)
		}
	}
	return result, nil
}
