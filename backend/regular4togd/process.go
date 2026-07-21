package regular4togd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
)

// ProvisionalIntentSetter is the slice of the facade the horizon job needs to
// create a provisional intent through the ordinary SetIntent path (so fan-out to
// spot followers, co-presence and card updates behave exactly as for a
// hand-posted intent). facade4togd.Facade satisfies it.
type ProvisionalIntentSetter interface {
	SetIntent(ctx context.Context, userID string, r facade4togd.SetIntentRequest) (models4togd.IntentEntry, error)
}

// Deps bundles the ports the horizon job composes. The host wires the real
// adapters; tests inject fakes.
type Deps struct {
	DB        dal.DB
	Schedules facade4togd.RegularScheduleStore
	Expander  facade4togd.OccurrenceExpander
	Intents   ProvisionalIntentSetter
	Sender    delayed4togd.NotificationSender
}

// ProcessResult summarises one sweep for observability and tests.
type ProcessResult struct {
	// OccurrencesProcessed is the number of (happening, date) occurrences newly
	// materialised this run (already-processed ones are skipped).
	OccurrencesProcessed int
	// ProvisionalIntentsCreated is the number of provisional intents created.
	ProvisionalIntentsCreated int
	// NoticesSent is the number of member occurrence notices sent.
	NoticesSent int
	// SkippedAlreadyProcessed counts occurrences skipped as already processed
	// (idempotency; a re-run reports these > 0 and Processed == 0).
	SkippedAlreadyProcessed int
	// LateOccurrences counts occurrences materialised inside the T-2h late
	// window (missed-run catch-up, SYS-SCH-010).
	LateOccurrences int
}

// ProcessRegularOccurrences runs the horizon sweep at now: for every active
// recurring activity it expands occurrences over [now, now+horizon] in the
// spot's timezone (via the OccurrenceExpander port), and for each occurrence not
// yet processed it materialises the spot-day + provisional intents and emits
// member notices, marking the occurrence processed. It is idempotent: a re-run
// with the same now skips already-processed occurrences and re-sends no notices.
//
// A missed run (outage) is caught up by the next sweep: occurrences still in
// [now, now+horizon] are generated, and those inside T-2h are marked late
// (SYS-SCH-010). Cancelled activities are not returned by ListActiveRegulars, so
// they are naturally excluded.
func ProcessRegularOccurrences(ctx context.Context, deps Deps, now time.Time) (ProcessResult, error) {
	var result ProcessResult
	if err := deps.validate(); err != nil {
		return result, err
	}
	activities, err := deps.Schedules.ListActiveRegulars(ctx)
	if err != nil {
		return result, fmt.Errorf("failed to list active regular activities: %w", err)
	}
	var errs []error
	for _, activity := range activities {
		horizon := time.Duration(activity.Overlay.EffectiveNotifyHorizonHours()) * time.Hour
		occs, e := deps.Expander.Occurrences(ctx, activity.SpotID, activity.HappeningID, now, horizonEnd(now, horizon))
		if e != nil {
			errs = append(errs, fmt.Errorf("expand %s: %w", activity.HappeningID, e))
			continue
		}
		for _, occ := range occs {
			if !isDue(now, occ.Start, horizon) {
				continue
			}
			if e = processOccurrence(ctx, deps, now, activity, occ, &result); e != nil {
				errs = append(errs, fmt.Errorf("occurrence %s@%s: %w", activity.HappeningID, occ.Date, e))
			}
		}
	}
	if len(errs) > 0 {
		return result, fmt.Errorf("%d occurrence error(s): %w", len(errs), errors.Join(errs...))
	}
	return result, nil
}

// processOccurrence materialises one occurrence idempotently.
func processOccurrence(
	ctx context.Context,
	deps Deps,
	now time.Time,
	activity models4togd.RegularActivity,
	occ models4togd.OccurrenceInfo,
	result *ProcessResult,
) error {
	spotID := activity.SpotID
	happeningID := activity.HappeningID

	// Idempotency gate (SYS-SCH-010: keyed (happeningID, date)).
	processed := models4togd.NewRegularOccurrenceProcessedEntry(spotID, happeningID, occ.Date)
	if err := deps.DB.Get(ctx, processed.Record); err != nil {
		if !record.IsNotFound(err) {
			return fmt.Errorf("failed to read processed marker: %w", err)
		}
	} else {
		result.SkippedAlreadyProcessed++
		return nil // already materialised this occurrence — no re-notify
	}

	late := isLate(now, occ.Start)

	// Create a provisional intent for each active (non-paused) member at their
	// clamped default likelihood, via the SetIntent path (fan-out to followers,
	// co-presence, card updates behave normally). The member does NOT get the
	// generic intent fan-out for their OWN intent (they aren't a subscriber of
	// their own intent); instead they get the occurrence notice below.
	arrival := occ.Start
	occRef := models4togd.OccurrenceRef(happeningID, occ.Date)
	for _, userID := range activity.Overlay.ActiveMembersOn(occ.Date) {
		member := activity.Overlay.Members[userID]
		likelihood := models4togd.ClampDefaultLikelihood(member.DefaultLikelihood)
		req := facade4togd.SetIntentRequest{
			SpotID:        spotID,
			Activities:    activity.Overlay.Activities,
			Likelihood:    likelihood,
			Arrival:       arrival,
			CreatedOn:     const4togd.ExtensionID, // system-originated
			Visibility:    member.VisibilityDefault,
			Origin:        models4togd.IntentOriginOccurrence,
			OccurrenceRef: occRef,
		}
		intent, err := deps.Intents.SetIntent(ctx, userID, req)
		if err != nil {
			return fmt.Errorf("failed to create provisional intent for %s: %w", userID, err)
		}
		result.ProvisionalIntentsCreated++

		// Member occurrence notice (NTF-010 variant): "you're down as likely —
		// [Still in][Skip this week][Change]". Idempotent per (happening, date,
		// user): the notice marker guards against re-sends on catch-up re-runs.
		sent, err := sendMemberNotice(ctx, deps, spotID, happeningID, occ.Date, userID, intent.ID, likelihood, now)
		if err != nil {
			return fmt.Errorf("failed to send occurrence notice to %s: %w", userID, err)
		}
		if sent {
			result.NoticesSent++
		}
	}

	// Mark the occurrence processed (crash-safe: intents+notices are idempotent,
	// so a crash before this line is recovered by the next sweep re-doing them).
	processed.Data.HappeningID = happeningID
	processed.Data.SpotID = spotID
	processed.Data.Date = occ.Date
	processed.Data.Late = late
	processed.Data.CreatedAt = now
	if err := deps.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, processed.Record)
	}); err != nil {
		return fmt.Errorf("failed to mark occurrence processed: %w", err)
	}
	result.OccurrencesProcessed++
	if late {
		result.LateOccurrences++
		logus.Infof(ctx, "occurrence %s@%s materialised LATE (inside T-2h)", happeningID, occ.Date)
	}
	return nil
}

// sendMemberNotice emits one occurrence notice to a member, guarded by the
// per-(happening,date,user) notice marker so re-runs never double-ping
// (SYS-NTF-040 spirit). Returns whether a notice was actually sent.
func sendMemberNotice(
	ctx context.Context,
	deps Deps,
	spotID, happeningID, date, userID, intentID string,
	likelihood models4togd.Likelihood,
	now time.Time,
) (bool, error) {
	notice := models4togd.NewRegularOccurrenceNoticeEntry(spotID, happeningID, date, userID)
	if err := deps.DB.Get(ctx, notice.Record); err != nil {
		if !record.IsNotFound(err) {
			return false, fmt.Errorf("failed to read notice marker: %w", err)
		}
	} else {
		return false, nil // already notified this member for this occurrence
	}

	nr := delayed4togd.AddNotificationRequest{
		Extension:   const4togd.ExtensionID,
		UserID:      userID,
		SubjectKind: "regularOccurrence",
		SubjectID:   models4togd.OccurrenceRef(happeningID, date),
		SpotID:      spotID,
		EventID:     "occurrence-" + likelihood, // payload data: default likelihood
		CreatedOn:   const4togd.ExtensionID,
		CreateAt:    now,
		NotBefore:   now,
	}
	if err := deps.Sender.AddNotification(ctx, nr); err != nil {
		return false, err
	}

	// Record the notice marker AFTER a successful send. A crash between send and
	// marker write can re-send at most once on the next run — the notificator's
	// own idempotency key (extension, subjectKind, subjectID, eventID) absorbs
	// that duplicate (SYS-NTF-050), so at-most-once is preserved end to end.
	notice.Data.HappeningID = happeningID
	notice.Data.Date = date
	notice.Data.UserID = userID
	notice.Data.IntentID = intentID
	notice.Data.CreatedAt = now
	if err := deps.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, notice.Record)
	}); err != nil {
		return false, fmt.Errorf("failed to write notice marker: %w", err)
	}
	return true, nil
}

func (d Deps) validate() error {
	if d.DB == nil {
		return errors.New("regular4togd: Deps.DB is nil")
	}
	if d.Schedules == nil {
		return errors.New("regular4togd: Deps.Schedules is nil")
	}
	if d.Expander == nil {
		return errors.New("regular4togd: Deps.Expander is nil")
	}
	if d.Intents == nil {
		return errors.New("regular4togd: Deps.Intents is nil")
	}
	if d.Sender == nil {
		return errors.New("regular4togd: Deps.Sender is nil")
	}
	return nil
}
