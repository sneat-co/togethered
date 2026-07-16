package models4togd

import (
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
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
		if err := spotBrief.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("spots[%s]", id), err.Error())
		}
	}

	if err := v.WithActivities.Validate(); err != nil {
		return err
	}

	return nil
}

type UserTogetheredEntry = record.DataWithID[string, *UserTogetheredDbo]

// NewUserTogetheredKey returns the ToGethered module doc under the user's ext
// subtree: /users/{userID}/ext/togethered.
func NewUserTogetheredKey(userID string) *dal.Key {
	userKey := NewUserKey(userID)
	return dal.NewKeyWithParentAndID(userKey, ExtCollection, const4togd.ExtensionID)
}

func NewUserTogetheredEntry(userID string) *UserTogetheredEntry {
	key := NewUserTogetheredKey(userID)
	entry := record.NewDataWithID(userID, key, new(UserTogetheredDbo))
	return &entry
}

func NewUserTogetheredWithoutData(userID string) *UserTogetheredEntry {
	key := NewUserTogetheredKey(userID)
	entry := record.DataWithID[string, *UserTogetheredDbo]{
		RecordWithID: record.WithID[string]{
			ID:     userID,
			Record: dal.NewRecordWithData(key, new(UserTogetheredDbo)),
		},
	}
	return &entry
}
