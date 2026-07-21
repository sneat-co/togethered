package facade4togd

import (
	"context"
	"errors"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
)

// SetIntentVisibilityRequest holds the fields for changing an intent's visibility.
type SetIntentVisibilityRequest struct {
	SpotID     string // the spot whose space the intent lives in
	IntentID   string // set by intent ID
	Visibility string // circle|spot-followers|public
}

// Validate checks the request is well-formed.
func (v SetIntentVisibilityRequest) Validate() error {
	if v.IntentID == "" {
		return validation.NewErrRequestIsMissingRequiredField("intentID")
	}
	if v.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	switch v.Visibility {
	case "circle", "spot-followers", "public":
		return nil
	case "":
		return validation.NewErrRequestIsMissingRequiredField("visibility")
	default:
		return validation.NewErrBadRequestFieldValue("visibility", "must be circle|spot-followers|public")
	}
}

// SetIntentVisibility changes the visibility of an existing intent.
func (f Facade) SetIntentVisibility(ctx context.Context, userID string, request SetIntentVisibilityRequest) (err error) {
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
		if intent.Data.Visibility == request.Visibility {
			return nil // no change
		}
		intent.Data.Visibility = request.Visibility
		return tx.Update(ctx, intent.Key, []update.Update{
			update.ByFieldName("visibility", request.Visibility),
		})
	})
}
