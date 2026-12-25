package actions4togd_test

import (
	"context"
	"testing"
	"time"

	"github.com/sneat-co/sneat-ext-contracts/listus/convo4listus"
	"github.com/sneat-co/sneat-go-core/convo/convollm"
	"github.com/sneat-co/sneat-go-core/convo/convollm/llmmock"
	"github.com/sneat-co/sneat-go-core/convospec"
	"github.com/sneat-co/togethered/backend/actions4togd"
)

// ─── ValidateArgs tests ───────────────────────────────────────────────────────

// TestAllDefsValidateArgs verifies that all AllDefs entries pass ValidateArgs
// for valid inputs and reject invalid ones.

func TestRecordIntentValidateArgs(t *testing.T) {
	def := actions4togd.RecordIntentDef
	t.Run("valid required", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":       "Lahinch",
			"date":       "2026-07-19",
			"likelihood": "yes",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("valid full", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":       "Lahinch",
			"date":       "2026-07-19",
			"arrival":    "15:00",
			"departure":  "19:00",
			"activities": []string{"kitesurfing"},
			"likelihood": "likely",
			"note":       "bringing wetsuits",
			"visibility": "spot-followers",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("missing spot", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"date":       "2026-07-19",
			"likelihood": "yes",
		})
		if err == nil {
			t.Fatal("expected error for missing required arg 'spot'")
		}
	})
	t.Run("invalid likelihood enum", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":       "Lahinch",
			"date":       "2026-07-19",
			"likelihood": "definite",
		})
		if err == nil {
			t.Fatal("expected error for invalid likelihood enum value")
		}
	})
	t.Run("invalid visibility enum", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":       "Lahinch",
			"date":       "2026-07-19",
			"likelihood": "yes",
			"visibility": "private",
		})
		if err == nil {
			t.Fatal("expected error for invalid visibility enum value")
		}
	})
	t.Run("unknown arg rejected", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":         "Lahinch",
			"date":         "2026-07-19",
			"likelihood":   "yes",
			"hallucinated": "value",
		})
		if err == nil {
			t.Fatal("expected error for unknown arg")
		}
	})
}

func TestChangeIntentValidateArgs(t *testing.T) {
	def := actions4togd.ChangeIntentDef
	t.Run("valid minimal", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot": "Lahinch",
			"date": "2026-07-19",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("valid with new likelihood", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":       "Lahinch",
			"date":       "2026-07-19",
			"likelihood": "no",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestCancelIntentValidateArgs(t *testing.T) {
	def := actions4togd.CancelIntentDef
	t.Run("valid", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot": "Lahinch",
			"date": "2026-07-19",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("missing date", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{"spot": "Lahinch"})
		if err == nil {
			t.Fatal("expected error for missing required arg 'date'")
		}
	})
}

func TestQuerySpotDayValidateArgs(t *testing.T) {
	def := actions4togd.QuerySpotDayDef
	t.Run("valid", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot": "Lahinch",
			"date": "2026-07-19",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestFollowValidateArgs(t *testing.T) {
	def := actions4togd.FollowDef
	t.Run("valid spot follow", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"kind":   "spot",
			"target": "Lahinch",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("valid with filters", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"kind":       "spot",
			"target":     "Lahinch",
			"activities": []string{"kitesurfing"},
			"weekdays":   []string{"saturday", "sunday"},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("invalid kind", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"kind":   "group",
			"target": "Lahinch",
		})
		if err == nil {
			t.Fatal("expected error for invalid kind enum value")
		}
	})
}

func TestUnfollowValidateArgs(t *testing.T) {
	def := actions4togd.UnfollowDef
	t.Run("valid", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"kind":   "spot",
			"target": "Lahinch",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
}

func TestSetLiftValidateArgs(t *testing.T) {
	def := actions4togd.SetLiftDef
	t.Run("valid offer with seats", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot":  "Lahinch",
			"date":  "2026-07-19",
			"lift":  "offer",
			"seats": 3,
			"area":  "Ennis",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("valid need", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot": "Lahinch",
			"date": "2026-07-19",
			"lift": "need",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
	})
	t.Run("invalid lift kind", func(t *testing.T) {
		_, err := def.ValidateArgs(map[string]any{
			"spot": "Lahinch",
			"date": "2026-07-19",
			"lift": "maybe",
		})
		if err == nil {
			t.Fatal("expected error for invalid lift enum value")
		}
	})
}

// ─── likelihood phrase table tests ───────────────────────────────────────────

// TestLikelihoodPhraseTable verifies every canonical phrase from §2.1 maps to
// the correct likelihood via the mock LLM rule grammar.
func TestLikelihoodPhraseTable(t *testing.T) {
	// We drive the rules directly via the llmmock client with only the
	// togethered.record_intent and togethered.change_intent actions in scope,
	// so the rule fires and carries the likelihood in the args.
	now := time.Date(2026, 7, 19, 10, 0, 0, 0, time.UTC) // a Sunday
	client := llmmock.NewClient(llmmock.WithNow(func() time.Time { return now }), llmmock.WithCatalogRules(actions4togd.Rules, actions4togd.RuleFuncs))

	togdActions := func(ids ...string) []convospec.ActionDef {
		defs := make([]convospec.ActionDef, 0, len(ids)+1)
		for _, id := range ids {
			defs = append(defs, convospec.ActionDef{ID: id})
		}
		return append(defs, convospec.ActionDef{ID: "clarify"})
	}

	complete := func(t *testing.T, text string, actions []convospec.ActionDef) convollm.Response {
		t.Helper()
		resp, err := client.Complete(context.Background(), convollm.Request{
			Messages: []convollm.Message{{Role: convollm.RoleUser, Text: text}},
			Actions:  actions,
		})
		if err != nil {
			t.Fatalf("Complete(%q): %v", text, err)
		}
		return resp
	}

	cases := []struct {
		phrase    string
		wantLevel string
		userText  string // full sentence for the rule to parse
		actionID  string
	}{
		// yes family
		{phrase: "I'm going", wantLevel: "yes", userText: "I'm going kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		{phrase: "count me in", wantLevel: "yes", userText: "count me in for kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		// likely family
		{phrase: "probably", wantLevel: "likely", userText: "probably basketball at Park Court today", actionID: "togethered.record_intent"},
		{phrase: "most likely", wantLevel: "likely", userText: "most likely kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		{phrase: "should make it", wantLevel: "likely", userText: "should make it to kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		// maybe family
		{phrase: "maybe", wantLevel: "maybe", userText: "maybe kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		{phrase: "I'll try", wantLevel: "maybe", userText: "i'll try to make it for kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		{phrase: "not sure", wantLevel: "maybe", userText: "not sure yet but kitesurfing at Lahinch sunday", actionID: "togethered.record_intent"},
		// unlikely — these result in no record_intent (negative certainty redirects to change_intent with likelihood=unlikely)
		// no family — these map to change_intent with likelihood=no
		{phrase: "can't make it", wantLevel: "no", userText: "can't make it to Lahinch this sunday", actionID: "togethered.change_intent"},
		{phrase: "not this time", wantLevel: "no", userText: "not this time at Lahinch sunday", actionID: "togethered.change_intent"},
	}

	for _, tc := range cases {
		t.Run(tc.phrase, func(t *testing.T) {
			actions := togdActions(tc.actionID)
			resp := complete(t, tc.userText, actions)
			if len(resp.Calls) != 1 {
				t.Fatalf("want 1 call for %q, got %d: %+v", tc.userText, len(resp.Calls), resp.Calls)
			}
			call := resp.Calls[0]
			if call.ActionID != tc.actionID {
				t.Fatalf("want action %s, got %s", tc.actionID, call.ActionID)
			}
			got, ok := call.Args["likelihood"].(string)
			if !ok {
				t.Fatalf("likelihood arg missing or wrong type in args %v", call.Args)
			}
			if got != tc.wantLevel {
				t.Errorf("phrase %q: want likelihood %q, got %q", tc.phrase, tc.wantLevel, got)
			}
		})
	}
}

// ─── rule output validates against Def ───────────────────────────────────────

// TestRuleOutputPassesValidation verifies that for every togethered rule that
// fires, the output args pass the corresponding Def's ValidateArgs.
func TestRuleOutputPassesValidation(t *testing.T) {
	now := time.Date(2026, 7, 19, 10, 0, 0, 0, time.UTC)
	client := llmmock.NewClient(llmmock.WithNow(func() time.Time { return now }), llmmock.WithCatalogRules(actions4togd.Rules, actions4togd.RuleFuncs))

	defByID := make(map[string]convospec.ActionDef, len(actions4togd.AllDefs))
	for _, d := range actions4togd.AllDefs {
		defByID[d.ID] = d
	}

	allTogdActions := func() []convospec.ActionDef {
		defs := make([]convospec.ActionDef, 0, len(actions4togd.AllDefs)+1)
		defs = append(defs, actions4togd.AllDefs...)
		return append(defs, convospec.ActionDef{ID: "clarify"})
	}()

	sentences := []struct {
		text string
	}{
		{"kitesurfing at lahinch sunday around 3"},
		{"probably basketball at park court today"},
		{"i'm going kitesurfing at lahinch sunday"},
		{"follow lahinch for kitesurfing on weekends"},
		{"unfollow Lahinch"},
		{"stop following lahinch"},
		{"i can take 3 people from ennis to lahinch sunday"},
		{"need a lift to lahinch sunday"},
		{"remove my plan at lahinch this sunday"},
		{"who's at lahinch today"},
	}

	for _, tc := range sentences {
		t.Run(tc.text, func(t *testing.T) {
			resp, err := client.Complete(context.Background(), convollm.Request{
				Messages: []convollm.Message{{Role: convollm.RoleUser, Text: tc.text}},
				Actions:  allTogdActions,
			})
			if err != nil {
				t.Fatalf("Complete: %v", err)
			}
			for _, toolCall := range resp.Calls {
				if toolCall.ActionID == "clarify" {
					continue
				}
				def, ok := defByID[toolCall.ActionID]
				if !ok {
					continue // not a togd action
				}
				if _, err := def.ValidateArgs(toolCall.Args); err != nil {
					t.Errorf("action %s args %v failed ValidateArgs: %v", toolCall.ActionID, toolCall.Args, err)
				}
			}
		})
	}
}

// ─── scope filtering tests ────────────────────────────────────────────────────

// TestScopeFiltering verifies togethered rules fire only when togethered
// actions are in scope, and do not interfere with other-scope contexts.
func TestScopeFiltering(t *testing.T) {
	now := time.Date(2026, 7, 19, 10, 0, 0, 0, time.UTC)
	// This test exercises "combined scope" (togethered + listus actions offered
	// together), so — unlike the other tests in this file — it needs listus's
	// own grammar wired in too, the same way a host composing both catalogs
	// would via a registry.
	client := llmmock.NewClient(
		llmmock.WithNow(func() time.Time { return now }),
		llmmock.WithCatalogRules(actions4togd.Rules, actions4togd.RuleFuncs),
		llmmock.WithCatalogRules(convo4listus.Rules(), convo4listus.RuleFuncs()),
		llmmock.WithScopedCatalogRules(convo4listus.ScopedRuleFuncs()),
	)

	togdOnly := []convospec.ActionDef{
		{ID: "togethered.record_intent"},
		{ID: "togethered.change_intent"},
		{ID: "togethered.cancel_intent"},
		{ID: "togethered.query_spot_day"},
		{ID: "togethered.follow"},
		{ID: "togethered.unfollow"},
		{ID: "togethered.set_lift"},
		{ID: "clarify"},
	}

	listusOnly := []convospec.ActionDef{
		{ID: "lists.add_items"},
		{ID: "lists.set_done"},
		{ID: "lists.remove_items"},
		{ID: "lists.view"},
		{ID: "clarify"},
	}

	complete := func(t *testing.T, text string, actions []convospec.ActionDef) convollm.Response {
		t.Helper()
		resp, err := client.Complete(context.Background(), convollm.Request{
			Messages: []convollm.Message{{Role: convollm.RoleUser, Text: text}},
			Actions:  actions,
		})
		if err != nil {
			t.Fatalf("Complete(%q): %v", text, err)
		}
		return resp
	}

	t.Run("togd rule fires in togd scope", func(t *testing.T) {
		resp := complete(t, "follow lahinch for kitesurfing", togdOnly)
		if len(resp.Calls) != 1 || resp.Calls[0].ActionID != "togethered.follow" {
			t.Errorf("want togethered.follow, got %+v", resp.Calls)
		}
	})

	t.Run("togd rule does not fire in listus scope", func(t *testing.T) {
		resp := complete(t, "follow lahinch for kitesurfing", listusOnly)
		for _, c := range resp.Calls {
			if c.ActionID == "togethered.follow" {
				t.Error("togethered.follow fired in listus-only scope")
			}
		}
	})

	t.Run("listus rule fires with togd+listus combined scope", func(t *testing.T) {
		combined := append(togdOnly[:len(togdOnly)-1], listusOnly...) // drop clarify from togdOnly before appending
		resp := complete(t, "buy milk", combined)
		if len(resp.Calls) != 1 || resp.Calls[0].ActionID != "lists.add_items" {
			t.Errorf("want lists.add_items, got %+v", resp.Calls)
		}
	})
}
