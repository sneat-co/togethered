package models4togd

import (
	"fmt"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/strongo/validation"
)

type UserTogetheredDbo struct {
	WithActivities
	Spots map[string]*SpotBrief `json:"spots,omitempty" firestore:"spots,omitempty"`

	NumberOfFollowers int `json:"numberOfFollowers,omitempty" firestore:"numberOfFollowers,omitempty"`
}

func (v UserTogetheredDbo) Validate() error {
	for id, spotBrief := range v.Spots {
		if id == "" {
			return validation.NewErrBadRecordFieldValue("spots", "has empty id")
		}
		if spotBrief == nil {
			// A nil brief is tolerated, matching facade4togd.SearchSpotsByTitlePrefix,
			// which already skips nil entries rather than treating them as an error.
			continue
		}
		if err := spotBrief.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("spots[%s]", id), err.Error())
		}
	}

	if err := v.WithActivities.Validate(); err != nil {
		return err
	}

	return nil
}

type UserTogetheredEntry = dalrecord.DataWithID[string, *UserTogetheredDbo]

// NewUserTogetheredKey returns the ToGethered module doc under the user's ext
// subtree: /users/{userID}/ext/togethered.
func NewUserTogetheredKey(userID string) *dalrecord.Key {
	userKey := NewUserKey(userID)
	return dalrecord.NewKeyWithParentAndID(userKey, ExtCollection, const4togd.ExtensionID)
}

func NewUserTogetheredEntry(userID string) *UserTogetheredEntry {
	key := NewUserTogetheredKey(userID)
	entry := dalrecord.NewDataWithID(userID, key, new(UserTogetheredDbo))
	return &entry
}

func NewUserTogetheredWithoutData(userID string) *UserTogetheredEntry {
	key := NewUserTogetheredKey(userID)
	entry := dalrecord.DataWithID[string, *UserTogetheredDbo]{
		WithID: dalrecord.WithID[string]{
			ID:     userID,
			Record: dalrecord.NewRecordWithData(key, new(UserTogetheredDbo)),
		},
	}
	return &entry
}
