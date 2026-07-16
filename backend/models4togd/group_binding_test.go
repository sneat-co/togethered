package models4togd

import (
	"testing"
	"time"
)

func TestGroupBindingID(t *testing.T) {
	got := GroupBindingID("telegram", "chat42")
	want := "telegram:chat42"
	if got != want {
		t.Errorf("GroupBindingID = %q, want %q", got, want)
	}
}

func TestGroupBindingDbo_Validate(t *testing.T) {
	now := time.Now()
	valid := GroupBindingDbo{
		Platform:    "telegram",
		GroupChatID: "g1",
		SpotID:      "s1",
		CreatedBy:   "u1",
		CreatedAt:   now,
	}

	tests := []struct {
		name    string
		mutate  func(*GroupBindingDbo)
		wantErr bool
	}{
		{"valid", func(v *GroupBindingDbo) {}, false},
		{"empty platform", func(v *GroupBindingDbo) { v.Platform = "" }, true},
		{"empty groupChatID", func(v *GroupBindingDbo) { v.GroupChatID = "" }, true},
		{"empty spotID", func(v *GroupBindingDbo) { v.SpotID = "" }, true},
		{"empty createdBy", func(v *GroupBindingDbo) { v.CreatedBy = "" }, true},
		{"zero createdAt", func(v *GroupBindingDbo) { v.CreatedAt = time.Time{} }, true},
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

func TestNewGroupBindingKey(t *testing.T) {
	key := NewGroupBindingKey("s1", "telegram", "g1")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.ID != "telegram:g1" {
		t.Errorf("key.ID = %q, want %q", key.ID, "telegram:g1")
	}
}

func TestNewGroupBindingEntry(t *testing.T) {
	entry := NewGroupBindingEntry("s1", "telegram", "g1")
	if entry.ID != "telegram:g1" {
		t.Errorf("entry.ID = %q, want %q", entry.ID, "telegram:g1")
	}
	if entry.Data == nil {
		t.Fatal("expected non-nil Data")
	}
	if entry.Key == nil {
		t.Fatal("expected non-nil Key")
	}
}

func TestGroupChatBindingDbo_Validate(t *testing.T) {
	valid := GroupChatBindingDbo{
		SpotID:      "s1",
		Platform:    "telegram",
		GroupChatID: "g1",
	}

	tests := []struct {
		name    string
		mutate  func(*GroupChatBindingDbo)
		wantErr bool
	}{
		{"valid", func(v *GroupChatBindingDbo) {}, false},
		{"empty spotID", func(v *GroupChatBindingDbo) { v.SpotID = "" }, true},
		{"empty platform", func(v *GroupChatBindingDbo) { v.Platform = "" }, true},
		{"empty groupChatID", func(v *GroupChatBindingDbo) { v.GroupChatID = "" }, true},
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

func TestNewGroupChatBindingKey(t *testing.T) {
	key := NewGroupChatBindingKey("telegram", "g99")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.ID != "telegram:g99" {
		t.Errorf("key.ID = %q, want %q", key.ID, "telegram:g99")
	}
}

func TestNewGroupChatBindingEntry(t *testing.T) {
	entry := NewGroupChatBindingEntry("telegram", "g99")
	if entry.ID != "telegram:g99" {
		t.Errorf("entry.ID = %q, want %q", entry.ID, "telegram:g99")
	}
	if entry.Data == nil {
		t.Fatal("expected non-nil Data")
	}
}
