package delayed4togd

import (
	"testing"
	"time"

	"github.com/sneat-co/togethered/backend/models4togd"
)

func TestShouldEditNow_countChangingAlwaysImmediate(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	// Card edited just 1 second ago.
	card := &models4togd.SpotDayCardDbo{
		State:      models4togd.CardStateLive,
		LastEditAt: now.Add(-1 * time.Second),
	}
	for _, reason := range []DirtyReason{ReasonIntentCreated, ReasonIntentCancelled, ReasonLiftChanged} {
		if !ShouldEditNow(card, now, reason) {
			t.Errorf("count-changing reason %q should always be immediate", reason)
		}
	}
}

func TestShouldEditNow_throttle(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	// Non-count reason, edited 10s ago → throttled (10s < 30s).
	card := &models4togd.SpotDayCardDbo{
		State:      models4togd.CardStateLive,
		LastEditAt: now.Add(-10 * time.Second),
	}
	if ShouldEditNow(card, now, ReasonIntentChanged) {
		t.Error("non-count reason within 30s should be throttled")
	}

	// Non-count reason, edited 30s ago → allowed.
	card.LastEditAt = now.Add(-30 * time.Second)
	if !ShouldEditNow(card, now, ReasonIntentChanged) {
		t.Error("non-count reason after 30s should be allowed")
	}

	// Non-count reason, never edited (zero LastEditAt) → allowed.
	card.LastEditAt = time.Time{}
	if !ShouldEditNow(card, now, ReasonIntentChanged) {
		t.Error("non-count reason with no previous edit should be allowed")
	}
}

func TestShouldEditNow_archived(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	card := &models4togd.SpotDayCardDbo{State: models4togd.CardStateArchived}
	// Archived cards must never be edited regardless of reason.
	for _, reason := range []DirtyReason{ReasonIntentCreated, ReasonIntentChanged, ReasonVisibilityChanged} {
		if ShouldEditNow(card, now, reason) {
			t.Errorf("archived card should not be edited for reason %q", reason)
		}
	}
}

func TestShouldEditNow_visibilityChanged_coalesced(t *testing.T) {
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	// Visibility change is NOT count-changing and must respect the throttle.
	card := &models4togd.SpotDayCardDbo{
		State:      models4togd.CardStateLive,
		LastEditAt: now.Add(-5 * time.Second),
	}
	if ShouldEditNow(card, now, ReasonVisibilityChanged) {
		t.Error("visibility change within 30s should be coalesced (throttled)")
	}
}
