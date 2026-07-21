package models4togd

import (
	dalrecord "github.com/dal-go/record"
	"github.com/strongo/validation"
	"strings"
)

const SpotCodesCollection = "spotCodes"

type SpotCodeDbo struct {
	SpotID string `json:"spotID" firestore:"spotID"`
}

func (v SpotCodeDbo) Validate() error {
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if s := strings.TrimSpace(v.SpotID); s != v.SpotID {
		return validation.NewErrBadRecordFieldValue("spotID", "has leading or trailing spaces")
	}
	return nil
}

type SpotCodeEntry = dalrecord.DataWithID[string, *SpotCodeDbo]

func NewSpotCodeEntry(id string) SpotCodeEntry {
	key := NewSpotCodeKey(id)
	return dalrecord.NewDataWithID(id, key, new(SpotCodeDbo))
}

func NewSpotCodeKey(id string) *dalrecord.Key {
	togetheredExtKey := NewTogetheredExtKey()
	return dalrecord.NewKeyWithParentAndID(togetheredExtKey, SpotCodesCollection, id)
}
