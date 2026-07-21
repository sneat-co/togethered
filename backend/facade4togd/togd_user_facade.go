package facade4togd

import (
	"context"
	"slices"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/slice"
)

type AddActivitiesRequest struct {
	Activities []string `json:"activities"`
}

func (v AddActivitiesRequest) Validate() error {
	return nil
}

func (f Facade) AddActivities(ctx context.Context, userID string, request AddActivitiesRequest) error {
	return f.runUserExtWorker(ctx, userID,
		func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) (err error) {
			if err = tx.Get(ctx, params.UserExt.Record); err != nil {
				if !record.IsNotFound(err) {
					return err
				}
				err = nil // a new user-ext record will be inserted
			}
			for _, a := range request.Activities {
				activityID := models4togd.GetActivityID(a)
				if !slices.Contains(params.UserExt.Data.Activities, activityID) {
					params.UserExt.Data.Activities = append(params.UserExt.Data.Activities, activityID)
					params.UserExt.Record.MarkAsChanged()
				}
			}

			if params.UserExt.Record.HasChanged() {
				if params.UserExt.Record.Exists() {
					params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldName("activities", params.UserExt.Data.Activities))
				}
			}
			return
		},
	)
}

func (f Facade) RemoveUserActivity(ctx context.Context, userID string, activity string) (togdUser *models4togd.UserTogetheredEntry, err error) {
	err = f.runUserExtWorker(ctx, userID,
		func(ctx context.Context, tx dal.ReadwriteTransaction, params *userExtWorkerParams) (err error) {
			if err = tx.Get(ctx, params.UserExt.Record); err != nil {
				if !record.IsNotFound(err) {
					return err
				}
				err = nil // no user-ext record — nothing to remove from
			}
			togdUser = params.UserExt
			if slices.Contains(params.UserExt.Data.Activities, activity) {
				params.UserExt.Data.Activities = slice.RemoveInPlaceByValue(params.UserExt.Data.Activities, activity)
				params.UserExt.Record.MarkAsChanged()
				params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldName("activities", params.UserExt.Data.Activities))
			}
			return
		},
	)
	return
}
