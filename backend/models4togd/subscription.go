package models4togd

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/strongo/slice"
	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
)

func SubscriptionID(target FollowTarget, userID string) string {
	return fmt.Sprintf("%s=%s&uid=%s", target.Kind, url.QueryEscape(target.ID), url.QueryEscape(userID))
}

type SubscriptionDbo struct {
	with.CreatedAtField
	UserID     string    `json:"userID" firestore:"userID"`
	Target     string    `json:"target" firestore:"target"`
	Activities []string  `json:"activities" firestore:"activities"` // Must have at least 1 item
	Weekdays   []string  `json:"weekdays" firestore:"weekdays"`     // Must have at least 1 item
	UpdatedAt  time.Time `json:"updatedAt"  firestore:"updatedAt"`
}

func (v *SubscriptionDbo) RemoveActivities(activities []string) (updates []update.Update) {
	if IsAll(activities) {
		if len(v.Activities) == 0 {
			return
		}
		v.Activities = []string{}
		return // No updates as the record must be removed
	}
	changed := false
	for _, activity := range activities {
		activity = normalizeActivity(activity)
		if slices.Contains(v.Activities, activity) {
			v.Activities = slice.RemoveInPlaceByValue(v.Activities, activity)
			changed = true
		}
	}
	if changed {
		updates = append(updates, update.ByFieldName("activities", v.Activities))
	}
	return
}

func (v *SubscriptionDbo) AddActivities(activities []string) (updates []update.Update) {
	var changed bool
	for _, activity := range activities {
		activity = normalizeActivity(activity)
		if activity == All {
			if v.AllActivities() {
				return
			}
			v.Activities = []string{All}
			changed = true
			break
		}
		if !slices.Contains(v.Activities, activity) {
			v.Activities = append(v.Activities, activity)
			changed = true
		}
	}
	if len(v.Activities) > 1 && v.Activities[0] == All {
		v.Activities = v.Activities[1:]
		changed = true
	}
	if changed {
		updates = append(updates, update.ByFieldName("activities", v.Activities))
	}
	return
}

func (v *SubscriptionDbo) AddWeekdays(weekdays []string) (updates []update.Update) {
	var changed bool
	for _, weekday := range weekdays {
		if weekday == All {
			if v.AllWeekdays() {
				return
			}
			v.Weekdays = []string{All}
			changed = true
			break
		}
		if !slices.Contains(v.Weekdays, weekday) {
			v.Activities = append(v.Weekdays, weekday)
			changed = true
		}
	}
	if len(v.Weekdays) > 1 && v.Weekdays[0] == All {
		v.Weekdays = v.Weekdays[1:]
		changed = true
	}
	if changed {
		updates = append(updates, update.ByFieldName("weekdays", v.Weekdays))
	}
	return
}

func (v *SubscriptionDbo) AllActivities() bool {
	return IsAll(v.Activities)
}

func (v *SubscriptionDbo) AllWeekdays() bool {
	return IsAll(v.Weekdays)
}

func (v *SubscriptionDbo) Validate() error {
	if v.UserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if v.Target == "" {
		return validation.NewErrRecordIsMissingRequiredField("target")
	}
	validateValue := func(i int, value, field string) error {
		if value == All && i != 0 {
			return validation.NewErrBadRecordFieldValue(field, "the '*' should be at index 0")
		}
		if s := strings.TrimSpace(value); s == "" {
			return validation.NewErrRecordIsMissingRequiredField(field)
		} else if s != value {
			return validation.NewErrBadRecordFieldValue(field,
				fmt.Sprintf("leading or trainling spaces: '%s'", value))
		}
		return nil
	}
	if count := len(v.Activities); count == 0 {
		return validation.NewErrRequestIsMissingRequiredField("activities")
	} else if v.Activities[0] == All && count > 1 {
		return validation.NewErrBadRecordFieldValue("activities", "'*' should be the only value")
	} else {
		for i, activity := range v.Activities {
			if err := validateValue(i, activity, "activities"); err != nil {
				return err
			}
		}
	}
	if count := len(v.Weekdays); count == 0 {
		return validation.NewErrRequestIsMissingRequiredField("weekdays")
	} else if v.Weekdays[0] == All && count > 1 {
		return validation.NewErrBadRecordFieldValue("weekdays", "'*' should be the only value")
	} else {
		for i, wd := range v.Weekdays {
			if err := validateValue(i, wd, "weekdays"); err != nil {
				return err
			}
		}
	}
	if v.UpdatedAt.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("updatedAt")
	}
	return v.CreatedAtField.Validate()
}

type SubscriptionEntry = dalrecord.DataWithID[string, *SubscriptionDbo]

// newSubscriptionsParentKey returns the parent doc the target's subscriptions
// collection hangs off:
//   - spot targets:  /spaces/spot~{spotID}/ext/togethered (the spot's space)
//   - user targets:  /users/{followedUserID}/ext/togethered (the FOLLOWED user's subtree)
func newSubscriptionsParentKey(target FollowTarget) *dalrecord.Key {
	switch target.Kind {
	case FollowSpot:
		return NewSpotExtKey(target.ID)
	case FollowUser:
		return NewUserTogetheredKey(target.ID)
	default:
		panic(fmt.Sprintf("subscriptions are not supported for follow target kind: %s", target.Kind))
	}
}

// NewSubscriptionKey returns the key of a subscription of the given user to
// the given target, parented per newSubscriptionsParentKey.
func NewSubscriptionKey(target FollowTarget, userID string) *dalrecord.Key {
	subscriptionID := SubscriptionID(target, userID)
	return dalrecord.NewKeyWithParentAndID(newSubscriptionsParentKey(target), SubscriptionsCollection, subscriptionID)
}

func NewSubscriptionEntry(target FollowTarget, userID string) SubscriptionEntry {
	subscriptionID := SubscriptionID(target, userID)
	key := NewSubscriptionKey(target, userID)
	dbo := new(SubscriptionDbo)
	dbo.UserID = userID
	dbo.Target = target.String()
	return dalrecord.NewDataWithID(subscriptionID, key, dbo)
}

// NewSubscriptionsCollectionRef returns the dalgo collection ref holding all
// subscriptions to the given target (used by the notification fan-out).
func NewSubscriptionsCollectionRef(target FollowTarget, alias string) dal.CollectionRef {
	return dal.NewCollectionRef(SubscriptionsCollection, alias, newSubscriptionsParentKey(target))
}
