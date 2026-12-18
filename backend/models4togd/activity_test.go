package models4togd

import "testing"

func TestActivityKey(t *testing.T) {
	entry := ActivityEntry("club", "game")
	if entry.Record.Key().String() != "spaces/club/ext/togethered/activityState/game" || entry.Data.Validate() == nil {
		t.Fatal("invalid key or empty record")
	}
	entry.Data.Data = "{}"
	if err := entry.Data.Validate(); err != nil {
		t.Fatal(err)
	}
}
