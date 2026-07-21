package delayed4togd

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
)

// ProcessIntentCreated runs the notification decision pipeline for a created
// (or materially changed) intent: it loads the intent from its spot space,
// finds subscribers of the spot and of the intent's author, applies the
// likelihood gate and the weekday filter (SYS-NTF-020), and hands one request
// per recipient to the NotificationSender port.
//
// It is invoked by the host's delayed handler (queue mechanics are host-side).
func ProcessIntentCreated(ctx context.Context, db dal.DB, sender NotificationSender, spotID, intentID string) (err error) {
	logus.Infof(ctx, "ProcessIntentCreated(spotID=%s, intentID=%s) started", spotID, intentID)
	defer logus.Infof(ctx, "ProcessIntentCreated(spotID=%s, intentID=%s) complete", spotID, intentID)

	if intentID = strings.TrimSpace(intentID); intentID == "" {
		logus.Errorf(ctx, "required parameter 'intentID' is empty")
	}
	intent := models4togd.NewIntentEntry(spotID, intentID)
	if err = db.Get(ctx, intent.Record); err != nil {
		if dalrecord.IsNotFound(err) {
			logus.Infof(ctx, "intent record not found: %v", err)
			return nil // It's OK, the user might delete intent by the time delay runs
		}
		return err
	}
	var wg sync.WaitGroup

	var errs []error
	var mutex sync.Mutex

	if intent.Data.SpotID != "" {
		wg.Add(1)
		go func() {
			if err = getSubscriptionsForIntent(ctx, db, sender, intent); err != nil {
				mutex.Lock()
				errs = append(errs, fmt.Errorf("faield in getSubscriptionsForIntent(intent=%s): %v", intentID, err))
				mutex.Unlock()
			}
			wg.Done()
		}()
	}

	wg.Wait()

	switch errCount := len(errs); errCount {
	case 0:
		return nil
	case 1:
		err = errs[0]
	default:
		err = fmt.Errorf("got %d errors: %w", errCount, errors.Join(errs...))
	}
	logus.Errorf(ctx, "failed in ProcessIntentCreated(spotID=%s, intentID=%s): %v", spotID, intentID, err)
	return err
}

func getSubscriptionsForIntent(ctx context.Context, db dal.DB, sender NotificationSender, intent models4togd.IntentEntry) (err error) {
	logus.Debugf(ctx, "getSubscriptionsForIntent(intentID=%s) started", intent.ID)
	defer logus.Debugf(ctx, "getSubscriptionsForIntent(intentID=%s) compelete", intent.ID)

	// SYS-NTF-020 prerequisite: skip fan-out for low-confidence intents
	switch intent.Data.Likelihood {
	case models4togd.LikelihoodNo, models4togd.LikelihoodUnlikely:
		logus.Infof(ctx, "skipping notification fan-out for likelihood=%s", intent.Data.Likelihood)
		return nil
	}

	userTarget := models4togd.NewFollowTarget(models4togd.FollowUser, intent.Data.UserID)
	spotTarget := models4togd.NewFollowTarget(models4togd.FollowSpot, intent.Data.SpotID)

	// SYS-NTF-020: determine the weekday of the intent date for in-memory filtering
	intentDate, dateErr := time.Parse(time.DateOnly, intent.Data.Date)
	var intentWeekday string
	if dateErr == nil {
		intentWeekday = strings.ToLower(intentDate.Weekday().String()) // "monday", "tuesday", etc.
	}

	// Collect subscription records (not just userIDs) so we can weekday-filter in-memory.
	var subscriptionsByUserID = make(map[string]*models4togd.SubscriptionDbo)

	var mutex sync.Mutex
	var wg sync.WaitGroup

	// loadSubscriptions queries the target's own subscriptions collection:
	// spot subscriptions live in the spot's space, user-follow subscriptions
	// under the followed user's subtree (see models4togd/togd_key.go).
	var loadSubscriptions = func(target models4togd.FollowTarget, activities []string) {
		defer wg.Done()
		targetKey := target.String()
		logus.Debugf(ctx, "loadSubscriptions(targetKey=%s, activities=[%s])", targetKey, strings.Join(activities, ","))

		queryBuilder := dal.From(models4togd.NewSubscriptionsCollectionRef(target, "")).
			NewQuery().
			WhereField("target", dal.Equal, targetKey).
			WhereField("activities", dal.In, activities).
			//WhereField("weekdays", dal.In, []string{models4togd.All}). // The 'IN' filtering by 2 array fields does not work
			Limit(100)

		query := queryBuilder.SelectIntoRecord(func() dalrecord.Record {
			return dalrecord.NewRecordWithIncompleteKey(models4togd.SubscriptionsCollection, reflect.String, new(models4togd.SubscriptionDbo))
		})

		var records []dalrecord.Record
		if records, err = dal.ExecuteQueryAndReadAllToRecords(ctx, query, db); err != nil {
			return
		}

		if len(records) == 0 {
			logus.Infof(ctx, "No subscriptions to "+targetKey)
		} else {
			logus.Infof(ctx, "%d subscription(s) to %s", len(records), targetKey)
			defer mutex.Unlock()
			mutex.Lock()

			for _, record := range records {
				sub := record.Data().(*models4togd.SubscriptionDbo)
				if _, exists := subscriptionsByUserID[sub.UserID]; !exists {
					subscriptionsByUserID[sub.UserID] = sub
				}
			}
		}
	}

	{ // There is a limit on the number of items for IN condition of a Firestore query (max 10)
		const maxBatchSize = 10

		var activities []string
		if slices.Contains(activities, models4togd.All) {
			activities = intent.Data.Activities
		} else {
			activities = append(intent.Data.Activities, models4togd.All)
		}
		for {
			batchActivities := make([]string, min(maxBatchSize, len(activities)))
			copy(batchActivities, activities)
			wg.Add(2)
			go loadSubscriptions(spotTarget, batchActivities)
			go loadSubscriptions(userTarget, batchActivities)
			if len(batchActivities) <= len(activities) {
				break
			}
			activities = activities[len(batchActivities):]
		}
	}

	wg.Wait()

	if len(subscriptionsByUserID) == 0 {
		logus.Infof(ctx, "No subscribers for intent")
		return nil
	}

	// SYS-NTF-020: filter by weekday in-memory
	var subscribedUserIDs []string
	for userID, sub := range subscriptionsByUserID {
		if sub.AllWeekdays() {
			subscribedUserIDs = append(subscribedUserIDs, userID)
		} else if intentWeekday != "" && slices.Contains(sub.Weekdays, intentWeekday) {
			subscribedUserIDs = append(subscribedUserIDs, userID)
		} else {
			logus.Debugf(ctx, "skipping subscriber %s: weekday %q not in %v", userID, intentWeekday, sub.Weekdays)
		}
	}

	if len(subscribedUserIDs) == 0 {
		logus.Infof(ctx, "No subscribers for intent after weekday filter")
		return nil
	}

	notificatorErrors := make([]error, 0, len(subscribedUserIDs))

	wg.Add(len(subscribedUserIDs))
	now := time.Now()
	for _, subscribedUserID := range subscribedUserIDs {
		go func(userID string) {
			defer wg.Done()
			r := AddNotificationRequest{
				Extension:   const4togd.ExtensionID,
				UserID:      userID,
				SubjectKind: "intent",
				SubjectID:   intent.ID,
				SpotID:      intent.Data.SpotID,
				EventID:     "published",
				CreatedOn:   intent.Data.CreatedOn,
				CreateAt:    now,
				NotBefore:   now.Add(1 * time.Minute),
			}
			if err2 := sender.AddNotification(ctx, r); err2 != nil {
				mutex.Lock()
				notificatorErrors = append(notificatorErrors, err2)
				mutex.Unlock()
			}
		}(subscribedUserID)
	}
	wg.Wait()

	if len(notificatorErrors) > 0 {
		err = fmt.Errorf("%d notificator errors: %w", len(notificatorErrors), errors.Join(notificatorErrors...))
		return err
	}

	return err
}
