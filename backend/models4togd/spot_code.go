package models4togd

import (
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/strongo/validation"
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

type SpotCodeEntry = record.DataWithID[string, *SpotCodeDbo]

func NewSpotCodeEntry(id string) SpotCodeEntry {
	key := NewSpotCodeKey(id)
	return record.NewDataWithID(id, key, new(SpotCodeDbo))
}

func NewSpotCodeKey(id string) *dal.Key {
	togetheredExtKey := NewTogetheredExtKey()
	return dal.NewKeyWithParentAndID(togetheredExtKey, SpotCodesCollection, id)
}
