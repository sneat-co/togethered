package models4togd

import (
	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/strongo/strongoapp/with"
)

// SpotsCollection is retained as the logical collection name of spots for
// callers that need it (e.g. relationship-graph item refs); the spot DBO
// itself is stored AT the spot space's module doc (see togd_key.go).
const SpotsCollection = "spots"

type SpotEntry = record.DataWithID[string, *SpotDbo]

type SpotDbo struct {
	SpotBase
	with.CreatedFields
	WithTimezone
	NumberOfFollowers int               `firestore:"numberOfFollowers,omitempty"`
	NumberOfFavorites int               `firestore:"numberOfFavorites,omitempty"`
	MapLinks          map[string]string `json:"mapLinks,omitempty" firestore:"mapLinks,omitempty"` // Like {"google_shortUrl": "https://maps.app.goo.gl/1SHYgkzUPJXNoQmo7"}
}

func (v SpotDbo) Equal(other SpotDbo) bool {
	equal := v.SpotBase.Equal(other.SpotBase) && v.CreatedFields == other.CreatedFields && v.NumberOfFollowers == other.NumberOfFollowers && v.NumberOfFavorites == other.NumberOfFavorites
	if !equal {
		return false
	}
	for k, v := range v.MapLinks {
		if vb, ok := other.MapLinks[k]; !ok || vb != v {
			return false
		}
	}
	return true
}

func (v SpotDbo) Validate() error {
	if err := v.SpotBase.Validate(); err != nil {
		return err
	}
	if err := v.CreatedFields.Validate(); err != nil {
		return err
	}
	if err := v.WithTimezone.Validate(); err != nil {
		return err
	}
	return nil
}

func NewSpotEntry(id string) SpotEntry {
	key := NewSpotKey(id)
	return record.NewDataWithID(id, key, new(SpotDbo))
}

func NewSpotEntryFromBase(id string, spotBase SpotBase) SpotEntry {
	key := NewSpotKey(id)
	return record.NewDataWithID(id, key, &SpotDbo{SpotBase: spotBase})
}

// NewSpotKey returns the key the spot DBO is stored at: the ToGethered module
// doc inside the spot's own space (/spaces/spot~{spotID}/ext/togethered).
func NewSpotKey(spotID string) *dal.Key {
	return NewSpotExtKey(spotID)
}
