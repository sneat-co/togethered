package facade4togd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
	"github.com/strongo/validation"
)

type DeleteIntentRequest struct {
	SpotID   string `json:"spotID"`
	IntentID string `json:"intentID"`
}

func (v DeleteIntentRequest) Validate() error {
	if v.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if v.IntentID == "" {
		return validation.NewErrRequestIsMissingRequiredField("intentID")
	}
	return nil
}

func (f Facade) DeleteIntent(ctx context.Context, r DeleteIntentRequest) (intent models4togd.IntentEntry, err error) {
	if err = r.Validate(); err != nil {
		return
	}
	intent = models4togd.NewIntentEntry(r.SpotID, r.IntentID)
	err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		if err = tx.Get(ctx, intent.Record); err != nil {
			if record.IsNotFound(err) {
				return nil
			}
			return
		}
		var date time.Time
		if date, err = intent.Data.GetDate(); err != nil {
			return
		}
		spotDay := models4togd.NewSpotDayEntry(intent.Data.SpotID, date)
		if err = tx.Get(ctx, spotDay.Record); err != nil {
			if record.IsNotFound(err) {
				return nil
			}
			return
		}

		if err = tx.Delete(ctx, intent.Key); err != nil {
			return
		}

		if _, ok := spotDay.Data.Intents[intent.ID]; ok {
			delete(spotDay.Data.Intents, intent.ID)
			if len(spotDay.Data.Intents) == 0 {
				if err = tx.Delete(ctx, spotDay.Key); err != nil {
					return
				}
			} else {
				if err = spotDay.Data.Validate(); err != nil {
					return fmt.Errorf("spot day record data is invalid before saving: %w", err)
				}
				if spotDay.Record.Exists() {
					if err = tx.Update(ctx, spotDay.Key, []update.Update{
						update.ByFieldPath([]string{"intents", intent.ID}, update.DeleteField),
					}); err != nil {
						if strings.Contains(err.Error(), "No document to update") {
							logus.Errorf(ctx, "failed to update spotDay record that has Exists()==true: %v", err)
							if err = tx.Insert(ctx, spotDay.Record); err != nil {
								return
							}
						}
						return
					}
				} else if err = tx.Insert(ctx, spotDay.Record); err != nil {
					return
				}
			}
		}
		return
	})
	return
}
