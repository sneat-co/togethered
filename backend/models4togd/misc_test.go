package models4togd

import (
	"testing"

	"github.com/sneat-co/togethered/backend/const4togd"
)

func TestIsAll(t *testing.T) {
	for _, tc := range []struct {
		name       string
		activities []string
		expected   bool
	}{
		{"all", []string{All}, true},
		{"empty", nil, false},
		{"single non-all", []string{"hiking"}, false},
		{"multiple", []string{All, "hiking"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := IsAll(tc.activities); actual != tc.expected {
				t.Errorf("IsAll(%v) = %v, want %v", tc.activities, actual, tc.expected)
			}
		})
	}
}

func TestNewTogetheredExtKey(t *testing.T) {
	key := NewTogetheredExtKey()
	if key.Collection() != "ext" {
		t.Errorf("collection = %q, want 'ext'", key.Collection())
	}
	if key.ID != const4togd.ExtensionID {
		t.Errorf("id = %v, want %q", key.ID, const4togd.ExtensionID)
	}
}

func TestGetScopeEmoji(t *testing.T) {
	for _, tc := range []struct {
		scope    Scope
		expected string
	}{
		{ScopePublic, "🌍"},
		{ScopePrivate, "🔒"},
		{ScopeProtected, "🛡️"},
		{Scope("unknown"), ""},
	} {
		t.Run(string(tc.scope), func(t *testing.T) {
			if actual := GetScopeEmoji(tc.scope); actual != tc.expected {
				t.Errorf("GetScopeEmoji(%q) = %q, want %q", tc.scope, actual, tc.expected)
			}
		})
	}
}

func TestValidateScopeField(t *testing.T) {
	if err := validateScopeField("visibility", ScopePublic); err != nil {
		t.Errorf("expected nil error for valid scope, got %v", err)
	}
	if err := validateScopeField("visibility", ""); err == nil {
		t.Error("expected error for empty scope")
	}
	if err := validateScopeField("visibility", Scope("bad")); err == nil {
		t.Error("expected error for unknown scope")
	}
}
