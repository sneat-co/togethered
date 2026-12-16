package models4togd

import (
	"encoding/json"
	"errors"

	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/const4togd"
)

// ActivityState stores one versioned aggregate per group or dated occurrence.
// Explicit JSON keeps contact IDs out of Firestore field paths.
type ActivityState struct {
	Data string `firestore:"data" json:"data"`
}

func (s *ActivityState) Validate() error {
	if len(s.Data) > 900000 || !json.Valid([]byte(s.Data)) {
		return errors.New("invalid activity state")
	}
	return nil
}
func ActivityEntry(space, id string) record.DataWithID[string, *ActivityState] {
	parent := record.NewKeyWithParentAndID(record.NewKeyWithID(SpacesCollection, space), ExtCollection, const4togd.ExtensionID)
	return record.NewDataWithID(id, record.NewKeyWithParentAndID(parent, "activityState", id), new(ActivityState))
}
