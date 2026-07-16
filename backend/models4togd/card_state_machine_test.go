package models4togd

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestTransitionToLive(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		initial SpotDayCardState
		wantErr bool
	}{
		{"none→live", "", false},
		{"dirty→live", CardStateDirty, false},
		{"stale→live", CardStateStale, false},
		{"live→live (re-render)", CardStateLive, false},
		{"archived→live (blocked)", CardStateArchived, true},
		{"unknown→live (blocked)", SpotDayCardState("unknown-state"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			card := &SpotDayCardDbo{
				Platform:    "telegram",
				GroupChatID: "g1",
				SpotID:      "s1",
				Date:        "2026-07-18",
				State:       tc.initial,
				CreatedAt:   now,
			}
			err := TransitionToLive(card, "ref42", "abc123", now)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var tErr *CardTransitionError
				if !errors.As(err, &tErr) {
					t.Fatalf("expected CardTransitionError, got %T: %v", err, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if card.State != CardStateLive {
				t.Errorf("state = %q, want %q", card.State, CardStateLive)
			}
			if card.MessageRef != "ref42" {
				t.Errorf("messageRef = %q, want %q", card.MessageRef, "ref42")
			}
			if card.RenderedVersion != "abc123" {
				t.Errorf("renderedVersion = %q, want %q", card.RenderedVersion, "abc123")
			}
			if !card.LastEditAt.Equal(now) {
				t.Errorf("lastEditAt = %v, want %v", card.LastEditAt, now)
			}
		})
	}
}

func TestTransitionToDirty(t *testing.T) {
	tests := []struct {
		name      string
		initial   SpotDayCardState
		wantState SpotDayCardState
		wantErr   bool
	}{
		{"live→dirty", CardStateLive, CardStateDirty, false},
		{"dirty→dirty (idempotent)", CardStateDirty, CardStateDirty, false},
		{"stale→stale (idempotent)", CardStateStale, CardStateStale, false},
		{"archived→dirty (blocked)", CardStateArchived, CardStateArchived, true},
		{"unknown→dirty (blocked)", SpotDayCardState("unknown-state"), SpotDayCardState("unknown-state"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			card := &SpotDayCardDbo{State: tc.initial}
			err := TransitionToDirty(card)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var tErr *CardTransitionError
				if !errors.As(err, &tErr) {
					t.Fatalf("expected *CardTransitionError, got %T: %v", err, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if card.State != tc.wantState {
				t.Errorf("state = %q, want %q", card.State, tc.wantState)
			}
		})
	}
}

func TestTransitionToStale(t *testing.T) {
	tests := []struct {
		name    string
		initial SpotDayCardState
		wantErr bool
	}{
		{"dirty→stale", CardStateDirty, false},
		{"live→stale (race)", CardStateLive, false},
		{"stale→stale (idempotent)", CardStateStale, false},
		{"archived→stale (blocked)", CardStateArchived, true},
		{"unknown→stale (blocked)", SpotDayCardState("unknown-state"), true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			card := &SpotDayCardDbo{State: tc.initial}
			err := TransitionToStale(card)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				var tErr *CardTransitionError
				if !errors.As(err, &tErr) {
					t.Fatalf("expected *CardTransitionError, got %T: %v", err, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if card.State != CardStateStale {
				t.Errorf("state = %q, want %q", card.State, CardStateStale)
			}
		})
	}
}

func TestTransitionToArchived(t *testing.T) {
	for _, initial := range []SpotDayCardState{"", CardStateLive, CardStateDirty, CardStateStale, CardStateArchived} {
		card := &SpotDayCardDbo{State: initial}
		if err := TransitionToArchived(card); err != nil {
			t.Errorf("initial=%q: unexpected error: %v", initial, err)
		}
		if card.State != CardStateArchived {
			t.Errorf("initial=%q: state = %q, want %q", initial, card.State, CardStateArchived)
		}
	}
}

func TestCardTransitionError_Error(t *testing.T) {
	e := &CardTransitionError{From: CardStateArchived, To: CardStateLive}
	got := e.Error()
	if got == "" {
		t.Error("Error() must not return empty string")
	}
	if !strings.Contains(got, string(CardStateArchived)) {
		t.Errorf("Error() = %q, want it to contain %q", got, string(CardStateArchived))
	}
	if !strings.Contains(got, string(CardStateLive)) {
		t.Errorf("Error() = %q, want it to contain %q", got, string(CardStateLive))
	}
}

func TestIsArchivedAndNeedsRepost(t *testing.T) {
	archived := &SpotDayCardDbo{State: CardStateArchived}
	if !IsArchived(archived) {
		t.Error("expected IsArchived to return true for archived card")
	}
	live := &SpotDayCardDbo{State: CardStateLive, MessageRef: "r1"}
	if IsArchived(live) {
		t.Error("expected IsArchived to return false for live card")
	}

	stale := &SpotDayCardDbo{State: CardStateStale, MessageRef: "r2"}
	if !NeedsRepost(stale) {
		t.Error("stale card should NeedsRepost")
	}
	noRef := &SpotDayCardDbo{State: CardStateLive, MessageRef: ""}
	if !NeedsRepost(noRef) {
		t.Error("live card with empty msgRef should NeedsRepost")
	}
	liveRef := &SpotDayCardDbo{State: CardStateLive, MessageRef: "r1"}
	if NeedsRepost(liveRef) {
		t.Error("live card with msgRef should not NeedsRepost")
	}
}
