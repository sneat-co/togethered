package models4togd

import (
	"testing"
	"time"

	"github.com/strongo/strongoapp/with"
)

func TestRegularOccurrenceProcessed_KeyAndID(t *testing.T) {
	if RegularOccurrenceProcessedID("h1", "2026-07-16") != "h1@2026-07-16" {
		t.Error("processed ID format")
	}
	entry := NewRegularOccurrenceProcessedEntry("spot1", "h1", "2026-07-16")
	if entry.ID != "h1@2026-07-16" {
		t.Errorf("entry ID = %q", entry.ID)
	}
	got := entry.Key.String()
	want := "spaces/spot~spot1/ext/togethered/regularOccurrences/h1@2026-07-16"
	if got != want {
		t.Errorf("key = %q, want %q", got, want)
	}
}

func TestRegularOccurrenceProcessed_Validate(t *testing.T) {
	valid := &RegularOccurrenceProcessedDbo{
		HappeningID:    "h1",
		SpotID:         "spot1",
		Date:           "2026-07-16",
		CreatedAtField: with.CreatedAtField{CreatedAt: time.Now()},
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid: %v", err)
	}
	cases := map[string]*RegularOccurrenceProcessedDbo{
		"missing happeningID": {SpotID: "s", Date: "2026-07-16"},
		"missing spotID":      {HappeningID: "h", Date: "2026-07-16"},
		"missing date":        {HappeningID: "h", SpotID: "s"},
		"bad date":            {HappeningID: "h", SpotID: "s", Date: "nope"},
	}
	for name, dbo := range cases {
		dbo.CreatedAt = time.Now()
		if err := dbo.Validate(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestRegularOccurrenceNotice_KeyAndID(t *testing.T) {
	if RegularOccurrenceNoticeID("h1", "2026-07-16", "u1") != "h1@2026-07-16#u1" {
		t.Error("notice ID format")
	}
	entry := NewRegularOccurrenceNoticeEntry("spot1", "h1", "2026-07-16", "u1")
	// The '#' is URL-escaped in the key's string form.
	want := "spaces/spot~spot1/ext/togethered/regularNotices/h1@2026-07-16%23u1"
	if entry.Key.String() != want {
		t.Errorf("key = %q, want %q", entry.Key.String(), want)
	}
	if entry.ID != "h1@2026-07-16#u1" {
		t.Errorf("entry ID = %q", entry.ID)
	}
}

func TestRegularOccurrenceNotice_Validate(t *testing.T) {
	valid := &RegularOccurrenceNoticeDbo{
		HappeningID:    "h1",
		Date:           "2026-07-16",
		UserID:         "u1",
		IntentID:       "i1",
		CreatedAtField: with.CreatedAtField{CreatedAt: time.Now()},
	}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid: %v", err)
	}
	cases := map[string]*RegularOccurrenceNoticeDbo{
		"missing happeningID": {Date: "2026-07-16", UserID: "u1", IntentID: "i1"},
		"missing date":        {HappeningID: "h", UserID: "u1", IntentID: "i1"},
		"missing userID":      {HappeningID: "h", Date: "2026-07-16", IntentID: "i1"},
		"missing intentID":    {HappeningID: "h", Date: "2026-07-16", UserID: "u1"},
	}
	for name, dbo := range cases {
		dbo.CreatedAt = time.Now()
		if err := dbo.Validate(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}
