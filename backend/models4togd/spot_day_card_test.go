package models4togd

import (
	"testing"
	"time"
)

func TestSpotDayCardID(t *testing.T) {
	got := SpotDayCardID("telegram", "g1", "2026-07-18")
	want := "telegram:g1:2026-07-18"
	if got != want {
		t.Errorf("SpotDayCardID = %q, want %q", got, want)
	}
}

func TestNewSpotDayCardKey(t *testing.T) {
	key := NewSpotDayCardKey("s1", "telegram", "g1", "2026-07-18")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.ID != "telegram:g1:2026-07-18" {
		t.Errorf("key.ID = %q, want %q", key.ID, "telegram:g1:2026-07-18")
	}
}

func TestNewSpotDayCardEntry(t *testing.T) {
	entry := NewSpotDayCardEntry("s1", "telegram", "g1", "2026-07-18")
	if entry.ID != "telegram:g1:2026-07-18" {
		t.Errorf("entry.ID = %q, want %q", entry.ID, "telegram:g1:2026-07-18")
	}
	if entry.Data == nil {
		t.Fatal("expected non-nil Data")
	}
	if entry.Key == nil {
		t.Fatal("expected non-nil Key")
	}
}

func TestSpotDayCardDbo_Validate(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	valid := SpotDayCardDbo{
		Platform:    "telegram",
		GroupChatID: "g1",
		SpotID:      "s1",
		Date:        "2026-07-18",
		State:       CardStateLive,
		CreatedAt:   now,
	}

	tests := []struct {
		name    string
		mutate  func(*SpotDayCardDbo)
		wantErr bool
	}{
		{"valid", func(v *SpotDayCardDbo) {}, false},
		{"all states valid - dirty", func(v *SpotDayCardDbo) { v.State = CardStateDirty }, false},
		{"all states valid - stale", func(v *SpotDayCardDbo) { v.State = CardStateStale }, false},
		{"all states valid - archived", func(v *SpotDayCardDbo) { v.State = CardStateArchived }, false},
		{"empty platform", func(v *SpotDayCardDbo) { v.Platform = "" }, true},
		{"empty groupChatID", func(v *SpotDayCardDbo) { v.GroupChatID = "" }, true},
		{"empty spotID", func(v *SpotDayCardDbo) { v.SpotID = "" }, true},
		{"empty date", func(v *SpotDayCardDbo) { v.Date = "" }, true},
		{"invalid date format", func(v *SpotDayCardDbo) { v.Date = "18-07-2026" }, true},
		// State "" is CardStateNone, the pre-first-post state EnsureSpotDayCard
		// writes before ProcessCardUpdate ever runs (see card_state_machine.go's
		// TransitionToLive, which treats "" the same as DIRTY/STALE) — it is a
		// first-class state, not a missing value.
		{"all states valid - none", func(v *SpotDayCardDbo) { v.State = CardStateNone }, false},
		{"unknown state", func(v *SpotDayCardDbo) { v.State = SpotDayCardState("unknown") }, true},
		{"zero createdAt", func(v *SpotDayCardDbo) { v.CreatedAt = time.Time{} }, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			v := valid
			tc.mutate(&v)
			err := v.Validate()
			if tc.wantErr && err == nil {
				t.Errorf("expected error, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}
