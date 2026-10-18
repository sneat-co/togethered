package models4togd

import (
	"testing"
	"time"
)

func TestBuildSpotDayCardContent_header(t *testing.T) {
	// Verify that the weekday is derived from the date in the spot's timezone,
	// not stored, and that the header line is correctly formatted (§2.2).
	spot := &SpotDbo{
		SpotBase:     SpotBase{Title: "Lahinch Beach", Emoji: "🏖️"},
		WithTimezone: WithTimezone{Timezone: &Timezone{Iana: "Europe/Dublin"}},
	}
	// 2026-07-18 is a Saturday in any tz that includes Ireland.
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	intents := map[string]*SpotDayIntent{}
	binding := &GroupBindingDbo{SpotID: "s1", GroupChatID: "g1", Platform: "telegram"}

	content := BuildSpotDayCardContent(spot, date, intents, binding, nil, time.Now())

	want := "🏖️ Lahinch Beach — Saturday, 18 July"
	if content.Header != want {
		t.Errorf("Header = %q, want %q", content.Header, want)
	}
}

func TestBuildSpotDayCardContent_counts(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Park Court"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "14:00", Activities: []string{"kitesurfing"}}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodLikely, TimeArrival: "15:00", Activities: []string{"kitesurfing"}}},
		"i3": {UserID: "u3", IntentBase: IntentBase{Likelihood: LikelihoodMaybe, TimeArrival: "16:00"}},
		"i4": {UserID: "u4", IntentBase: IntentBase{Likelihood: LikelihoodNo, TimeArrival: "17:00"}},
	}

	resolveDisplay := func(userID string, _ Likelihood) string {
		names := map[string]string{"u1": "Alice", "u2": "Bob"}
		return names[userID]
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, resolveDisplay, time.Now())

	if content.GoingCount != 2 {
		t.Errorf("GoingCount = %d, want 2", content.GoingCount)
	}
	if content.LikelyCount != 1 {
		t.Errorf("LikelyCount = %d, want 1", content.LikelyCount)
	}
	if content.MaybeCount != 1 {
		t.Errorf("MaybeCount = %d, want 1", content.MaybeCount)
	}
	if len(content.CancelledAttendees) != 1 {
		t.Errorf("CancelledAttendees count = %d, want 1", len(content.CancelledAttendees))
	}
}

func TestBuildSpotDayCardContent_ordering(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodLikely, TimeArrival: "13:00"}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "15:00"}},
		"i3": {UserID: "u3", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "14:00"}},
	}

	resolveDisplay := func(userID string, _ Likelihood) string { return userID }
	content := BuildSpotDayCardContent(spot, date, intents, nil, resolveDisplay, time.Now())

	// Expect: u3 (yes, 14:00), u2 (yes, 15:00), u1 (likely, 13:00)
	if len(content.NamedAttendees) != 3 {
		t.Fatalf("NamedAttendees count = %d, want 3", len(content.NamedAttendees))
	}
	if content.NamedAttendees[0].UserID != "u3" {
		t.Errorf("[0] UserID = %q, want u3", content.NamedAttendees[0].UserID)
	}
	if content.NamedAttendees[1].UserID != "u2" {
		t.Errorf("[1] UserID = %q, want u2", content.NamedAttendees[1].UserID)
	}
	if content.NamedAttendees[2].UserID != "u1" {
		t.Errorf("[2] UserID = %q, want u1", content.NamedAttendees[2].UserID)
	}
}

func TestBuildSpotDayCardContent_sortYesLikely(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "13:00"}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodLikely, TimeArrival: "12:00"}},
	}
	content := BuildSpotDayCardContent(spot, date, intents, nil, func(u string, _ Likelihood) string { return u }, time.Now())
	if len(content.NamedAttendees) != 2 || content.NamedAttendees[0].UserID != "u1" {
		t.Errorf("expected u1 first, got %+v", content.NamedAttendees)
	}
}

func TestBuildSpotDayCardContent_activities_sorted(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "10:00", Activities: []string{"kitesurfing", "swimming"}}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "11:00", Activities: []string{"kitesurfing"}}},
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, nil, time.Now())

	if len(content.Activities) != 2 {
		t.Fatalf("Activities count = %d, want 2", len(content.Activities))
	}
	// kitesurfing (2) > swimming (1)
	if content.Activities[0].Activity != "kitesurfing" || content.Activities[0].Count != 2 {
		t.Errorf("Activities[0] = %+v, want {kitesurfing 2}", content.Activities[0])
	}
	if content.Activities[1].Activity != "swimming" || content.Activities[1].Count != 1 {
		t.Errorf("Activities[1] = %+v, want {swimming 1}", content.Activities[1])
	}
}

func TestBuildSpotDayCardContent_lift_summary(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "10:00", RideAvailable: true}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "11:00", RideNeeded: true}},
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, nil, time.Now())

	if content.Lifts.OffersCount != 1 {
		t.Errorf("Lifts.OffersCount = %d, want 1", content.Lifts.OffersCount)
	}
	if content.Lifts.NeedsCount != 1 {
		t.Errorf("Lifts.NeedsCount = %d, want 1", content.Lifts.NeedsCount)
	}
}

func TestBuildSpotDayCardContent_action_tokens(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	binding := &GroupBindingDbo{SpotID: "s1", GroupChatID: "g42", Platform: "telegram"}

	content := BuildSpotDayCardContent(spot, date, map[string]*SpotDayIntent{}, binding, nil, time.Now())

	if len(content.Actions) == 0 {
		t.Fatal("expected at least one action")
	}
	// All tokens must be ≤ 64 bytes (SYS-CB-010).
	for _, a := range content.Actions {
		if len(a.Token) > 64 {
			t.Errorf("action %q token %q exceeds 64 bytes (%d)", a.Label, a.Token, len(a.Token))
		}
	}

	// Validate known tokens exist.
	tokenMap := map[string]string{}
	for _, a := range content.Actions {
		tokenMap[a.Label] = a.Token
	}
	if token, ok := tokenMap["I'm going"]; !ok || token != "going_sd_s1_2026-07-18" {
		t.Errorf("going token = %q, want going_sd_s1_2026-07-18", token)
	}
	if token, ok := tokenMap["Maybe"]; !ok || token != "maybe_sd_s1_2026-07-18" {
		t.Errorf("maybe token = %q, want maybe_sd_s1_2026-07-18", token)
	}
	if token, ok := tokenMap["Mute"]; !ok || token != "mute_grp_telegram_g42" {
		t.Errorf("mute token = %q, want mute_grp_telegram_g42", token)
	}
}

func TestBuildSpotDayCardContent_activities_tiebreak(t *testing.T) {
	// When two activities have the same count, they must be sorted alphabetically.
	// This exercises the `return activities[i].Activity < activities[j].Activity`
	// tiebreaker branch (line 248).
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "10:00", Activities: []string{"surfing", "swimming"}}},
		"i2": {UserID: "u2", IntentBase: IntentBase{Likelihood: LikelihoodYes, TimeArrival: "11:00", Activities: []string{"surfing", "swimming"}}},
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, nil, time.Now())

	if len(content.Activities) != 2 {
		t.Fatalf("Activities count = %d, want 2", len(content.Activities))
	}
	// Both have count 2; alphabetical: surfing < swimming
	if content.Activities[0].Activity != "surfing" {
		t.Errorf("Activities[0].Activity = %q, want %q", content.Activities[0].Activity, "surfing")
	}
	if content.Activities[1].Activity != "swimming" {
		t.Errorf("Activities[1].Activity = %q, want %q", content.Activities[1].Activity, "swimming")
	}
}

func TestBuildSpotDayCardContent_likelihood_unlikely_cancelled(t *testing.T) {
	// LikelihoodUnlikely should appear in cancelled list (same bucket as LikelihoodNo).
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodUnlikely}},
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, nil, time.Now())

	if content.GoingCount != 0 {
		t.Errorf("GoingCount = %d, want 0", content.GoingCount)
	}
	if content.MaybeCount != 0 {
		t.Errorf("MaybeCount = %d, want 0", content.MaybeCount)
	}
	if len(content.CancelledAttendees) != 1 {
		t.Errorf("CancelledAttendees = %d, want 1", len(content.CancelledAttendees))
	}
	if content.CancelledAttendees[0].UserID != "u1" {
		t.Errorf("CancelledAttendees[0].UserID = %q, want u1", content.CancelledAttendees[0].UserID)
	}
}

func TestBuildSpotDayCardContent_nil_binding_actions(t *testing.T) {
	// With nil binding, action tokens use empty spotID/chatID/platform.
	// This exercises the `if binding != nil` path in the action-token block.
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	content := BuildSpotDayCardContent(spot, date, map[string]*SpotDayIntent{}, nil, nil, time.Now())

	// 5 standard actions (no Mute when binding is nil because the mute block is guarded by `binding != nil`).
	if len(content.Actions) != 5 {
		t.Errorf("Actions count = %d, want 5 (no Mute with nil binding)", len(content.Actions))
	}
	for _, a := range content.Actions {
		if a.Label == "Mute" {
			t.Errorf("nil binding must not produce a Mute action")
		}
	}
}

func TestBuildSpotDayCardContent_muted_no_mute_action(t *testing.T) {
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	binding := &GroupBindingDbo{SpotID: "s1", GroupChatID: "g1", Platform: "telegram", Muted: true}

	content := BuildSpotDayCardContent(spot, date, map[string]*SpotDayIntent{}, binding, nil, time.Now())

	for _, a := range content.Actions {
		if a.Label == "Mute" {
			t.Errorf("muted binding should not show Mute action")
		}
	}
}

func TestBuildSpotDayCardContent_unlikelyInCancelled(t *testing.T) {
	// LikelihoodUnlikely should appear in the CancelledAttendees list (same branch as LikelihoodNo).
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	intents := map[string]*SpotDayIntent{
		"i1": {UserID: "u1", IntentBase: IntentBase{Likelihood: LikelihoodUnlikely, TimeArrival: "10:00"}},
	}

	content := BuildSpotDayCardContent(spot, date, intents, nil, nil, time.Now())

	if len(content.CancelledAttendees) != 1 {
		t.Errorf("CancelledAttendees count = %d, want 1 for LikelihoodUnlikely", len(content.CancelledAttendees))
	}
	if content.GoingCount != 0 {
		t.Errorf("GoingCount = %d, want 0 for LikelihoodUnlikely", content.GoingCount)
	}
}

func TestBuildSpotDayCardContent_nilBinding(t *testing.T) {
	// nil binding should still produce valid content with 5 actions (no Mute).
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Beach"}}
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	content := BuildSpotDayCardContent(spot, date, map[string]*SpotDayIntent{}, nil, nil, time.Now())

	if len(content.Actions) < 4 {
		t.Errorf("expected at least 4 actions with nil binding, got %d", len(content.Actions))
	}
	for _, a := range content.Actions {
		if a.Label == "Mute" {
			t.Error("nil binding should not produce Mute action")
		}
	}
}

func TestBuildSpotDayCardContent_empty_day(t *testing.T) {
	// Empty spot-day produces zero counts and a valid header.
	spot := &SpotDbo{SpotBase: SpotBase{Title: "Park"}}
	date := time.Date(2026, 7, 20, 0, 0, 0, 0, time.UTC) // Monday
	content := BuildSpotDayCardContent(spot, date, map[string]*SpotDayIntent{}, nil, nil, time.Now())

	if content.GoingCount != 0 || content.MaybeCount != 0 {
		t.Errorf("expected zero counts for empty day")
	}
	if content.Header == "" {
		t.Error("header must not be empty even for empty day")
	}
}
