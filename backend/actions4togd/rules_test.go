package actions4togd

import (
	"testing"
	"time"
)

func TestArrivalFromTextVariants(t *testing.T) {
	// reArrivalAt with minutes: "at 3:45pm"
	if got := arrivalFromText("at 3:45pm"); got != "15:45" {
		t.Fatalf("expected 15:45, got %q", got)
	}
	// "at 12am" -> hour 0
	if got := arrivalFromText("at 12:00am"); got != "00:00" {
		t.Fatalf("expected 00:00, got %q", got)
	}
	// hour 1-9 without am/pm but with PM context (e.g. "sunset", "evening", "afternoon")
	if got := arrivalFromText("at 4 till sunset"); got != "16:00" {
		t.Fatalf("expected 16:00, got %q", got)
	}
	// named times
	if got := arrivalFromText("after work"); got != "18:00" {
		t.Fatalf("expected 18:00, got %q", got)
	}
	if got := arrivalFromText("after lunch"); got != "13:00" {
		t.Fatalf("expected 13:00, got %q", got)
	}
	if got := arrivalFromText("around noon"); got != "12:00" {
		t.Fatalf("expected 12:00, got %q", got)
	}
	if got := arrivalFromText("morning"); got != "09:00" {
		t.Fatalf("expected 09:00, got %q", got)
	}
	if got := arrivalFromText("afternoon"); got != "14:00" {
		t.Fatalf("expected 14:00, got %q", got)
	}
	if got := arrivalFromText("evening"); got != "18:00" {
		t.Fatalf("expected 18:00, got %q", got)
	}
	if got := arrivalFromText("no time mentioned"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestActivitiesFromText(t *testing.T) {
	acts := activitiesFromText("surf and swim and jogging and soccer")
	want := []string{"surfing", "swimming", "football", "running"}
	if len(acts) != len(want) {
		t.Fatalf("expected %v, got %v", want, acts)
	}
	for i, w := range want {
		if acts[i] != w {
			t.Fatalf("acts[%d] = %q, want %q", i, acts[i], w)
		}
	}
}

func TestSpotFromText_notFound(t *testing.T) {
	if got := spotFromText("hello world without spot"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestRuleTogdRecordIntent_MissingSpotOrDate(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Missing spot
	if calls, matched := ruleTogdRecordIntent("going tomorrow", now); matched || calls != nil {
		t.Fatalf("expected no match, got %v", calls)
	}
	// Missing date
	if calls, matched := ruleTogdRecordIntent("going to the beach", now); matched || calls != nil {
		t.Fatalf("expected no match, got %v", calls)
	}
}

func TestRuleTogdChangeIntent_Variants(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Change with new likelihood and arrival
	calls, matched := ruleTogdChangeIntent("change my plan to the beach tomorrow: probably at 3pm", now)
	if !matched || len(calls) != 1 {
		t.Fatalf("expected change intent match, got %v, %v", calls, matched)
	}
	// Change missing spot or date
	if calls, matched := ruleTogdChangeIntent("change my plan to 3pm", now); matched || calls != nil {
		t.Fatalf("expected no match without spot/date, got %v", calls)
	}
}

func TestRuleTogdCancelIntent_MissingFields(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Cancel without spot
	if calls, matched := ruleTogdCancelIntent("cancel my plan tomorrow", now); matched || calls != nil {
		t.Fatalf("expected no match without spot, got %v", calls)
	}
	// Cancel without date
	if calls, matched := ruleTogdCancelIntent("cancel my plan at the beach", now); matched || calls != nil {
		t.Fatalf("expected no match without date, got %v", calls)
	}
}

func TestRuleTogdQuerySpotDay_MissingFields(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Query without spot
	if calls, matched := ruleTogdQuerySpotDay("whos going tomorrow", now); matched || calls != nil {
		t.Fatalf("expected no match, got %v", calls)
	}
	// Query without date
	if calls, matched := ruleTogdQuerySpotDay("whos at the beach", now); matched || calls != nil {
		t.Fatalf("expected no match, got %v", calls)
	}
}

func TestRuleTogdFollowAndUnfollow(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Follow on weekdays (specific day)
	calls, matched := ruleTogdFollow("follow beach on fridays", now)
	if !matched || len(calls) != 1 {
		t.Fatalf("expected follow match, got %v", calls)
	}
	// Unfollow with empty target
	if calls, matched := ruleTogdUnfollow("unfollow ", now); matched || calls != nil {
		t.Fatalf("expected no match on empty target, got %v", calls)
	}
}

func TestRuleTogdSetLift_MissingFields(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Set lift without spot
	if calls, matched := ruleTogdSetLift("offering a lift tomorrow with 3 seats", now); matched || calls != nil {
		t.Fatalf("expected no match without spot, got %v", calls)
	}
	// Set lift without date
	if calls, matched := ruleTogdSetLift("offering a lift at lahinch", now); matched || calls != nil {
		t.Fatalf("expected no match without date, got %v", calls)
	}
}

func TestRuleTogdJoinRegular_Variants(t *testing.T) {
	now := time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC)
	// Join regular with likelihood
	calls, matched := ruleTogdJoinRegular("count me in, im a regular at lahinch", now)
	if !matched || len(calls) != 1 {
		t.Fatalf("expected join_regular match, got %v", calls)
	}
	if calls[0].Args["spot"] != "lahinch" || calls[0].Args["likelihood"] != "yes" {
		t.Fatalf("unexpected args: %#v", calls[0].Args)
	}
	// Not matching
	if calls, matched := ruleTogdJoinRegular("just talking about regulars", now); matched || calls != nil {
		t.Fatalf("expected no match, got %v", calls)
	}
}
