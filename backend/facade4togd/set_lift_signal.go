package facade4togd

import (
	"context"
	"errors"
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
)

// SetLiftSignalRequest holds the fields for updating ride/lift signals on an intent.
type SetLiftSignalRequest struct {
	SpotID        string
	IntentID      string
	RideNeeded    bool
	RideAvailable bool
	RideNote      string
	LiftSeats     int
	LiftArea      string
}

// Validate checks the request is well-formed.
func (v SetLiftSignalRequest) Validate() error {
	if v.IntentID == "" {
		return validation.NewErrRequestIsMissingRequiredField("intentID")
	}
	if v.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if v.LiftSeats < 0 {
		return validation.NewErrBadRequestFieldValue("liftSeats", "must be >= 0")
	}
	if s := strings.TrimSpace(v.LiftArea); s != v.LiftArea {
		return validation.NewErrBadRequestFieldValue("liftArea", "has leading or trailing spaces")
	}
	if v.RideNote != "" && !v.RideNeeded && !v.RideAvailable {
		return validation.NewErrBadRequestFieldValue("rideNote", "should be empty if RideNeeded==false && RideAvailable==false")
	}
	return nil
}

// SetLiftSignal updates the ride/lift signals on an existing intent.
func (f Facade) SetLiftSignal(ctx context.Context, userID string, request SetLiftSignalRequest) (err error) {
	if err = request.Validate(); err != nil {
		return
	}
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		intent := models4togd.NewIntentEntry(request.SpotID, request.IntentID)
		if err = tx.Get(ctx, intent.Record); err != nil {
			return err
		}
		if intent.Data.UserID != userID {
			return errors.New("user is not the owner of this intent")
		}
		updates := []update.Update{
			update.ByFieldName("rideNeeded", request.RideNeeded),
			update.ByFieldName("rideAvailable", request.RideAvailable),
			update.ByFieldName("rideNote", request.RideNote),
			update.ByFieldName("liftSeats", request.LiftSeats),
			update.ByFieldName("liftArea", request.LiftArea),
		}
		intent.Data.RideNeeded = request.RideNeeded
		intent.Data.RideAvailable = request.RideAvailable
		intent.Data.RideNote = request.RideNote
		intent.Data.LiftSeats = request.LiftSeats
		intent.Data.LiftArea = request.LiftArea
		return tx.Update(ctx, intent.Key, updates)
	})
}
