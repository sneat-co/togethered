package facade4togd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
	"github.com/strongo/validation"
)

type SetIntentRequest struct {
	SpotID     string   `json:"spotID"`
	Activities []string `json:"activities"`

	Likelihood models4togd.Likelihood `json:"likelihood" firestore:"likelihood"`

	Arrival time.Time `json:"arrival"`

	Note string `json:"note,omitempty"`

	CreatedOn string `json:"createdOn"`

	Visibility       string // circle|spot-followers|public; empty = default (spot-followers)
	StartFlexMinutes *int   // nil = default (480 min)
	EndFlexMinutes   *int   // nil = default (480 min)
	LiftSeats        int    // 0 = no seats (lift offer detail)
	LiftArea         string // pickup/departure area

	// Origin/OccurrenceRef mark a provisional intent from a recurring activity
	// (REC-030). Empty Origin = an ordinary user-posted intent. The horizon job
	// sets Origin=occurrence + OccurrenceRef="{happeningID}@{date}" so the record
	// carries its provenance; every other INT path leaves them empty.
	Origin        models4togd.IntentOrigin
	OccurrenceRef string
}

func (v SetIntentRequest) Validate() error {
	if v.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if len(v.Activities) == 0 {
		return validation.NewErrRequestIsMissingRequiredField("activities")
	}
	if v.Arrival.IsZero() {
		return validation.NewErrRequestIsMissingRequiredField("arrival")
	}
	switch v.Visibility {
	case "circle", "spot-followers", "public", "":
		break // OK
	default:
		return validation.NewErrBadRequestFieldValue("visibility", "must be one of: circle, spot-followers, public")
	}
	if v.StartFlexMinutes != nil && *v.StartFlexMinutes < 0 {
		return validation.NewErrBadRequestFieldValue("startFlexMinutes", "must be >= 0")
	}
	if v.EndFlexMinutes != nil && *v.EndFlexMinutes < 0 {
		return validation.NewErrBadRequestFieldValue("endFlexMinutes", "must be >= 0")
	}
	if v.LiftSeats < 0 {
		return validation.NewErrBadRequestFieldValue("liftSeats", "must be >= 0")
	}
	if s := strings.TrimSpace(v.LiftArea); s != v.LiftArea {
		return validation.NewErrBadRequestFieldValue("liftArea", "has leading or trailing spaces")
	}
	if !models4togd.IsKnownIntentOrigin(v.Origin) {
		return validation.NewErrBadRequestFieldValue("origin", v.Origin)
	}
	if v.Origin == models4togd.IntentOriginOccurrence {
		if v.OccurrenceRef == "" {
			return validation.NewErrRequestIsMissingRequiredField("occurrenceRef")
		}
		if v.Likelihood == models4togd.LikelihoodYes {
			return validation.NewErrBadRequestFieldValue("likelihood", "a provisional occurrence intent may not exceed likely")
		}
	} else if v.OccurrenceRef != "" {
		return validation.NewErrBadRequestFieldValue("occurrenceRef", "may be set only when origin is occurrence")
	}
	return nil
}

// SetIntent creates or updates the calling user's intent on a spot-day.
// The caller's identity is an explicit userID (host wiring extracts it from
// its auth context). Analytics stays host-side (eventius precedent).
func (f Facade) SetIntent(ctx context.Context, userID string, request SetIntentRequest) (intent models4togd.IntentEntry, err error) {
	if err = request.Validate(); err != nil {
		return
	}
	if userID == "" {
		err = errors.New("SetIntent() got empty userID")
		return
	}
	var userBrief UserBrief
	if userBrief, err = f.users.GetUserBrief(ctx, userID); err != nil {
		err = fmt.Errorf("failed to get user brief: %w", err)
		return
	}
	err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		intent, err = f.setIntentTxWorker(ctx, userID, userBrief, tx, request)
		return
	})
	if err == nil {
		// SYS-CP-010: trigger co-presence evaluation (non-fatal)
		if err2 := f.EvaluateCoPresence(ctx, intent.Data.SpotID, intent.ID); err2 != nil {
			logus.Warningf(ctx, "co-presence evaluation failed for intent %s: %v", intent.ID, err2)
		}
	}
	return
}

func (f Facade) setIntentTxWorker(ctx context.Context, uid string, userBrief UserBrief, tx dal.ReadwriteTransaction, r SetIntentRequest) (intent models4togd.IntentEntry, err error) {
	spot := models4togd.NewSpotEntry(r.SpotID)
	spotDay := models4togd.NewSpotDayEntry(r.SpotID, r.Arrival)
	togetheredUser := models4togd.NewUserTogetheredEntry(uid)

	if err = tx.GetMulti(ctx, []record.Record{
		spot.Record,
		spotDay.Record,
		togetheredUser.Record,
	}); err != nil {
		return
	}
	if err = spot.Record.Error(); err != nil {
		err = fmt.Errorf("spot record has error: %s", err)
		return
	}
	if err = togetheredUser.Record.Error(); err != nil && !record.IsNotFound(err) {
		err = fmt.Errorf("togethered user record has error: %s", err)
		return
	}
	if togetheredUser.Record.Exists() {
		if err = togetheredUser.Data.Validate(); err != nil {
			err = fmt.Errorf("togethered user data is invalid (id=%s): %w", uid, err)
			return
		}
	}
	if err = spotDay.Record.Error(); err != nil && !record.IsNotFound(err) {
		err = fmt.Errorf("spot day record has error: %s", err)
		return
	}

	var tzLocation *time.Location

	if spot.Data.Timezone != nil {
		if tzLocation, err = time.LoadLocation(spot.Data.Timezone.Iana); err != nil {
			err = fmt.Errorf("spot '%s' has invalid timezone: %w", spot.ID, validation.NewErrBadRecordFieldValue("timezone", spot.Data.Timezone.Iana))
			return
		}
	} else if userBrief.IanaTimezone != "" {
		if tzLocation, err = time.LoadLocation(userBrief.IanaTimezone); err != nil {
			err = fmt.Errorf("user '%s' has invalid timezone: %w", uid, validation.NewErrBadRecordFieldValue("timezone", userBrief.IanaTimezone))
			return
		}
	} else {
		tzLocation = time.UTC // neither the spot nor the user has a timezone
	}

	withTimezone := func(t time.Time) time.Time {
		return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), tzLocation)
	}

	arrival := withTimezone(r.Arrival)

	// Resolve the user's existing intent for this spot-day and read its record
	// NOW, while the transaction is still read-only.
	//
	// intent.ID comes from the SPOT-DAY document, which is a different record
	// from the togethered-user one initialised just below — so a user can have
	// an existing spot-day intent while their togethered-user record is missing.
	// That is precisely the legacy shape the initialisation exists to repair,
	// and when both held, this read used to run AFTER that Insert. Firestore
	// requires every read in a transaction to precede every write, so the read
	// was rejected and the client then refused the commit: setting an intention
	// failed outright for those users, saving nothing at all.
	var dayIntent *models4togd.SpotDayIntent
	intent.ID, dayIntent = spotDay.Data.GetIntentByUserID(uid)
	if intent.ID != "" {
		intent = models4togd.NewIntentEntry(r.SpotID, intent.ID)
		if err = tx.Get(ctx, intent.Record); err != nil && !record.IsNotFound(err) {
			return
		}
	}

	// Web participants may authenticate before ever opening ToGethered in a bot.
	// The extension owns this record, so initialize its valid empty document in
	// the same transaction as the first intent rather than rejecting the shared
	// link journey or creating a competing onboarding store.
	//
	// THIS IS THE TRANSACTION'S FIRST WRITE. Every read must stay above it.
	if !togetheredUser.Record.Exists() {
		if err = tx.Insert(ctx, togetheredUser.Record); err != nil {
			err = fmt.Errorf("failed to initialize togethered user: %w", err)
			return
		}
	}

	departure := arrival.Add(time.Hour)

	newIntentBase := func() models4togd.IntentBase {
		return models4togd.IntentBase{
			Activities:       r.Activities,
			Likelihood:       r.Likelihood,
			TimeArrival:      arrival.Format("15:04"),
			TimeDeparture:    departure.Format("15:04"),
			Note:             r.Note,
			Visibility:       r.Visibility,
			StartFlexMinutes: r.StartFlexMinutes,
			EndFlexMinutes:   r.EndFlexMinutes,
			LiftSeats:        r.LiftSeats,
			LiftArea:         r.LiftArea,
			Origin:           r.Origin,
			OccurrenceRef:    r.OccurrenceRef,
		}
	}

	if dayIntent != nil {
		if intent.ID == "" {
			err = errors.New("dayIntent returned without ID")
			return
		}
		newDayIntent := &models4togd.SpotDayIntent{
			UserID:     uid,
			UserTitle:  userBrief.FullName,
			IntentBase: newIntentBase(),
		}
		if !newDayIntent.Equal(dayIntent.IntentBase) {
			spotDay.Data.Intents[intent.ID] = newDayIntent
			spotDay.Record.MarkAsChanged()
		}
		dayIntent = newDayIntent
	} else {
		dayIntent = &models4togd.SpotDayIntent{
			UserID:     uid,
			UserTitle:  userBrief.FullName,
			IntentBase: newIntentBase(),
		}
		if spotDay.Data.Intents == nil {
			spotDay.Data.Intents = make(map[string]*models4togd.SpotDayIntent, 1)
		}
		// spotDay.Data.Intents[intent.ID] = dayIntent -- Do not set here - intent.ID is ""
		spotDay.Record.MarkAsChanged()
	}

	isCreate := intent.ID == ""
	var oldIntentBase models4togd.IntentBase
	var oldDate, oldSpotID string

	if intent.ID != "" {
		// Already loaded above, before the first write.

		// Capture old state before overwriting for materiality check
		oldIntentBase = intent.Data.IntentBase
		oldDate = intent.Data.Date
		oldSpotID = intent.Data.SpotID

		if !intent.Record.Exists() {
			intent.Data.SpotID = spot.ID
			intent.Data.IntentBase = dayIntent.IntentBase
			intent.Data.CreatedOn = r.CreatedOn
			intent.Data.CreatedAt = time.Now()
			intent.Data.UserID = uid
			intent.Data.Date = r.Arrival.Format("2006-01-02")
			intent.Data.WithLocationFields = spot.Data.WithLocationFields
		}

		if !intent.Data.IntentBase.Equal(dayIntent.IntentBase) {
			intent.Data.Date = spotDay.ID
			intent.Data.IntentBase = dayIntent.IntentBase
			intent.Record.MarkAsChanged()
		}
		if !intent.Record.Exists() || intent.Record.HasChanged() {
			if err = tx.Set(ctx, intent.Record); err != nil {
				err = fmt.Errorf("failed to overrwrite intent record: %w", err)
				return
			}
		}
	} else {
		intent = models4togd.NewIntentEntryWithIncompleteKey(r.SpotID)
		intent.Data.CreatedAt = time.Now()
		intent.Data.IntentBase = dayIntent.IntentBase
		intent.Data.Date = r.Arrival.Format("2006-01-02")
		intent.Data.UserID = uid
		intent.Data.SpotID = r.SpotID
		intent.Data.CreatedOn = r.CreatedOn
		intent.Data.WithLocationFields = spot.Data.WithLocationFields
		if err = tx.Insert(ctx, intent.Record, dal.WithRandomStringKey(6, 3)); err != nil {
			return
		}
		intent.ID = intent.Record.Key().ID.(string)
		if spotDay.Data.Intents == nil {
			spotDay.Data.Intents = make(map[string]*models4togd.SpotDayIntent, 1)
		}
		spotDay.Data.Intents[intent.ID] = dayIntent
	}
	if spotDay.Record.HasChanged() {
		if err = spotDay.Data.Validate(); err != nil {
			err = fmt.Errorf("spotDay(key=%s).Validate() returned error: %w", spotDay.Key.String(), err)
			return
		}
		if spotDay.Record.Exists() {
			if err = tx.Update(ctx, spotDay.Key, []update.Update{
				update.ByFieldPath([]string{"intents", intent.ID}, dayIntent),
			}); err != nil {
				err = fmt.Errorf("failed to update existing spot day intent: %w", err)
				if strings.Contains(err.Error(), "No document to update") {
					logus.Errorf(ctx, "unexpected error as spotDay.Exists() returned true (will fall back to tx.Set()): %v", err)
					if err = tx.Set(ctx, spotDay.Record); err != nil {
						return
					}
				} else {
					return
				}
			}
		} else if err = tx.Insert(ctx, spotDay.Record); err != nil {
			err = fmt.Errorf("failed to insert new spotDay record: %w", err)
			return
		}
	}

	// SYS-NTF-030: only schedule delayed notification processing on create or
	// material change. The scheduler port enqueues host-side; the decision
	// logic that runs later is delayed4togd.ProcessIntentCreated.
	if isCreate {
		if err = f.scheduler.ScheduleIntentCreated(ctx, intent.Data.SpotID, intent.ID); err != nil {
			return
		}
	} else {
		newDate := intent.Data.Date
		newSpotID := intent.Data.SpotID
		_, material := delayed4togd.IsMaterialChange(oldIntentBase, intent.Data.IntentBase, oldDate, newDate, oldSpotID, newSpotID)
		if material {
			if err = f.scheduler.ScheduleIntentChanged(ctx, intent.Data.SpotID, intent.ID); err != nil {
				return
			}
		}
	}
	return
}
