package facade4togd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
)

type FollowingRequest struct {
	Target     models4togd.FollowTarget `json:"target"`
	Activities []string                 `json:"activities"`
}

func (v FollowingRequest) Validate() error {
	if err := v.Target.Validate(); err != nil {
		return validation.NewErrBadRequestFieldValue("target", err.Error())
	}
	if len(v.Activities) == 0 {
		return validation.NewErrRequestIsMissingRequiredField("activities")
	}
	return nil
}

type AddFollowRequest = FollowingRequest
type UnfollowRequest = FollowingRequest

type SetFollowResult struct {
	HasChanged bool
	//
	Subscription models4togd.SubscriptionEntry
	// TargetUser is set for user-follow targets (resolved via the
	// UserBriefProvider port; the platform user record stays host-side).
	TargetUser *UserBrief
	//
	Spot        models4togd.SpotEntry
	IsAllAction bool
}

// AddFollows subscribes the user to the target for the given activities.
// Analytics stays host-side (eventius precedent).
func (f Facade) AddFollows(ctx context.Context, userID string, r AddFollowRequest) (result SetFollowResult, err error) {
	return f.modifySubscription(ctx, userID, r, f.addFollowsTxWorker)
}

// Unfollow removes the user's subscription to the target for the given activities.
func (f Facade) Unfollow(ctx context.Context, userID string, r FollowingRequest) (result SetFollowResult, err error) {
	return f.modifySubscription(ctx, userID, r, f.unfollowTxWorker)
}

func (f Facade) modifySubscription(ctx context.Context, userID string, r FollowingRequest, worker modifySubscriptionTxFunc) (result SetFollowResult, err error) {
	if err = r.Validate(); err != nil {
		return
	}
	// Resolve the target BEFORE the transaction: user targets go through the
	// UserBriefProvider port (the platform user record is host-owned).
	var targetUser *UserBrief
	if r.Target.Kind == models4togd.FollowUser {
		var brief UserBrief
		if brief, err = f.users.GetUserBrief(ctx, r.Target.ID); err != nil {
			err = fmt.Errorf("failed to get a record for target of the subscription: %w", err)
			return
		}
		targetUser = &brief
	}
	err = f.db.RunReadwriteTransaction(ctx,
		func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
			result, err = worker(ctx, tx, userID, r)
			return err
		},
	)
	result.TargetUser = targetUser
	result.IsAllAction = len(r.Activities) == 0 || r.Activities[0] == models4togd.All
	return
}

type modifySubscriptionTxFunc func(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	userID string,
	r AddFollowRequest,
) (
	result SetFollowResult,
	err error,
)

func (f Facade) addFollowsTxWorker(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	userID string,
	r AddFollowRequest,
) (
	result SetFollowResult,
	err error,
) {
	addToSubscription := func(subscription models4togd.SubscriptionEntry) (updates []update.Update) {
		if len(r.Activities) > 0 {
			updates = append(updates, subscription.Data.AddActivities(r.Activities)...)
			if len(subscription.Data.Activities) > 0 && len(subscription.Data.Weekdays) == 0 {
				subscription.Data.Weekdays = []string{models4togd.All}
				if subscription.Record.Exists() {
					updates = append(updates, update.ByFieldName("weekdays", subscription.Data.Weekdays))
				}
			}
		}
		return updates
	}
	return modifySubscriptionTxWorker(ctx, tx, userID, r, addToSubscription)
}

type modifySubscriptionFunc func(subscription models4togd.SubscriptionEntry) (updates []update.Update)

func modifySubscriptionTxWorker(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	userID string,
	r AddFollowRequest,
	modifySubscription modifySubscriptionFunc,
) (
	result SetFollowResult, err error,
) {
	if result, err = getTargetRecord(ctx, tx, r); err != nil {
		err = fmt.Errorf("failed to get a record for target of the subscription: %w", err)
		return
	}
	subscription := models4togd.NewSubscriptionEntry(r.Target, userID)
	result.Subscription = subscription
	if err = tx.Get(ctx, subscription.Record); err != nil && !record.IsNotFound(err) {
		err = fmt.Errorf("failed to load subscription record: %w", err)
		return
	}
	updates := modifySubscription(subscription)
	if len(subscription.Data.Activities) == 0 || len(subscription.Data.Weekdays) == 0 {
		if subscription.Record.Exists() {
			if err = tx.Delete(ctx, subscription.Key); err != nil {
				err = fmt.Errorf("failed to delete subscription record: %w", err)
			}
			subscription.Record.SetError(record.ErrRecordNotFound)
		}
	} else if len(updates) > 0 {
		now := time.Now()
		if subscription.Record.Exists() {
			updates = append(updates, update.ByFieldName("updatedAt", now))
			if err = tx.Update(ctx, subscription.Key, updates); err != nil {
				err = fmt.Errorf("failed to update subscription record: %w", err)
				return
			}
		} else {
			subscription.Data.CreatedAt = now
			subscription.Data.UpdatedAt = now
			if err = tx.Insert(ctx, subscription.Record); err != nil {
				err = fmt.Errorf("failed to insert subscription record: %w", err)
				return
			}
		}
	}
	return
}

// getTargetRecord loads the target's ToGethered record inside the
// transaction. User targets are resolved via the UserBriefProvider port
// before the transaction (see modifySubscription).
func getTargetRecord(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	r AddFollowRequest,
) (
	result SetFollowResult, err error,
) {
	switch r.Target.Kind {
	case models4togd.FollowUser:
		// Existence already verified via the UserBriefProvider port.
	case models4togd.FollowSpot:
		result.Spot = models4togd.NewSpotEntry(r.Target.ID)
		err = tx.Get(ctx, result.Spot.Record)
	case models4togd.FollowLocation:
		err = errors.New("locations following is not supported yet")
	default:
		err = fmt.Errorf("unknown target kind: %s", r.Target.Kind)
	}
	return
}

func (f Facade) unfollowTxWorker(
	ctx context.Context,
	tx dal.ReadwriteTransaction,
	userID string,
	r UnfollowRequest,
) (result SetFollowResult, err error) {
	removeFromSubscription := func(subscription models4togd.SubscriptionEntry) (updates []update.Update) {
		if len(r.Activities) > 0 {
			updates = append(updates, subscription.Data.RemoveActivities(r.Activities)...)
		}
		return updates
	}
	return modifySubscriptionTxWorker(ctx, tx, userID, r, removeFromSubscription)
}
