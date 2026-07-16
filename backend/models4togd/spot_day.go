package models4togd

import (
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/strongo/validation"
)

const DaysCollection = "days"

type SpotDayIntent struct {
	UserID string `json:"userID" firestore:"userId"`
	// User display name
	UserTitle string `json:"userTitle,omitempty" firestore:"userTitle,omitempty"`
	IntentBase
}

func (v *SpotDayIntent) Validate() error {
	if v.UserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if v.UserTitle == "" {
		return validation.NewErrRecordIsMissingRequiredField("userTitle")
	}
	return v.IntentBase.Validate()
}

type SpotDayDbo struct {
	Intents map[string]*SpotDayIntent `json:"intents,omitempty" firestore:"intents,omitempty"` // the key is userID
}

func (v *SpotDayDbo) GetIntentByUserID(uid string) (intentID string, dayIntent *SpotDayIntent) {
	if uid == "" {
		panic("uid is empty")
	}
	for intentID, dayIntent = range v.Intents {
		if dayIntent.UserID == uid {
			return intentID, dayIntent
		}
	}
	return "", nil
}

func (v *SpotDayDbo) Validate() error {
	if len(v.Intents) == 0 {
		return validation.NewErrRecordIsMissingRequiredField("intents")
	}
	for id, intent := range v.Intents {
		if strings.TrimSpace(id) == "" {
			return validation.NewErrBadRecordFieldValue("intents", "key must not be empty string")
		}
		if err := intent.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type SpotDayEntry = record.DataWithID[string, *SpotDayDbo]

// NewSpotDayKey returns the key of a spot-day record:
// /spaces/spot~{spotID}/ext/togethered/days/{yyyy-mm-dd}.
func NewSpotDayKey(spotID string, date time.Time) *dal.Key {
	return dal.NewKeyWithParentAndID(NewSpotExtKey(spotID), DaysCollection, date.Format(time.DateOnly))
}

func NewSpotDayEntry(spotID string, date time.Time) SpotDayEntry {
	id := date.Format(time.DateOnly)
	key := NewSpotDayKey(spotID, date)
	return record.NewDataWithID(id, key, new(SpotDayDbo))
}
