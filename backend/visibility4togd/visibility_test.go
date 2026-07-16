package visibility4togd

import "testing"

func TestResolve(t *testing.T) {
	noCtx := Context{}

	tests := []struct {
		name        string
		viewer      Viewer
		participant Participant
		ctx         Context
		wantLevel   IdentityLevel
	}{
		// Step 1: isSelf
		{
			name:        "self viewer sees full display name",
			viewer:      Viewer{UserID: "u1", IsSelf: true},
			participant: Participant{IntentVisibility: "circle"},
			ctx:         noCtx,
			wantLevel:   LevelFullDisplayName,
		},
		// Step 2: blocked
		{
			name:        "blocked viewer sees hidden",
			viewer:      Viewer{UserID: "u2", BlockedEither: true},
			participant: Participant{IntentVisibility: "public"},
			ctx:         noCtx,
			wantLevel:   LevelHidden,
		},
		{
			name:        "self+blocked: isSelf takes priority",
			viewer:      Viewer{UserID: "u1", IsSelf: true, BlockedEither: true},
			participant: Participant{},
			ctx:         noCtx,
			wantLevel:   LevelFullDisplayName,
		},
		// Step 3: anonymous
		{
			name:        "anonymous viewer sees aggregate only",
			viewer:      Viewer{UserID: ""},
			participant: Participant{IntentVisibility: "public"},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		// Unknown visibility values normalize to spot-followers (REQ: plan-visibility default)
		{
			name:        "unknown visibility: spot follower sees first name (spot-followers default)",
			viewer:      Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{IntentVisibility: "everyone-and-their-dog"},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		{
			name:        "unknown visibility: non-follower sees aggregate only",
			viewer:      Viewer{UserID: "u2"},
			participant: Participant{IntentVisibility: "everyone-and-their-dog"},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		{
			name:        "unknown visibility: follower with custom display level",
			viewer:      Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{IntentVisibility: "bogus", FollowerDisplayLevel: LevelNickname},
			ctx:         noCtx,
			wantLevel:   LevelNickname,
		},
		// Circle visibility
		{
			name:        "circle visibility: circle viewer gets default full display",
			viewer:      Viewer{UserID: "u2", IsCircle: true},
			participant: Participant{IntentVisibility: "circle"},
			ctx:         noCtx,
			wantLevel:   LevelFullDisplayName,
		},
		{
			name:        "circle visibility: circle viewer with custom level",
			viewer:      Viewer{UserID: "u2", IsCircle: true},
			participant: Participant{IntentVisibility: "circle", CircleDisplayLevel: LevelNickname},
			ctx:         noCtx,
			wantLevel:   LevelNickname,
		},
		{
			name:        "circle visibility: non-circle viewer sees aggregate only",
			viewer:      Viewer{UserID: "u3"},
			participant: Participant{IntentVisibility: "circle"},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		// Spot-followers visibility
		{
			name:        "spot-followers: follower sees first name (default)",
			viewer:      Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{IntentVisibility: "spot-followers"},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		{
			name:        "spot-followers: group member sees first name (default)",
			viewer:      Viewer{UserID: "u2", IsGroupMember: true},
			participant: Participant{IntentVisibility: "spot-followers"},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		{
			name:        "spot-followers: non-follower sees aggregate only",
			viewer:      Viewer{UserID: "u3"},
			participant: Participant{IntentVisibility: "spot-followers"},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		{
			name:        "empty visibility defaults to spot-followers (follower)",
			viewer:      Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{IntentVisibility: ""},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		{
			name:        "empty visibility defaults to spot-followers (non-follower)",
			viewer:      Viewer{UserID: "u3"},
			participant: Participant{IntentVisibility: ""},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		// Public visibility
		{
			name:        "public: sees first name (default)",
			viewer:      Viewer{UserID: "u2"},
			participant: Participant{IntentVisibility: "public"},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		{
			name:        "public: custom display level",
			viewer:      Viewer{UserID: "u2"},
			participant: Participant{IntentVisibility: "public", PublicDisplayLevel: LevelFullDisplayName},
			ctx:         noCtx,
			wantLevel:   LevelFullDisplayName,
		},
		// Step 5: Group-card context with group identity
		{
			name:   "group context narrows first-name to nickname",
			viewer: Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{
				IntentVisibility: "spot-followers",
				GroupIdentity:    "SpeedyRunner",
			},
			ctx:       Context{GroupBindingID: "grp1"},
			wantLevel: LevelNickname,
		},
		{
			name:   "group context does not widen aggregate-only",
			viewer: Viewer{UserID: "u3"},
			participant: Participant{
				IntentVisibility: "spot-followers",
				GroupIdentity:    "SpeedyRunner",
			},
			ctx:       Context{GroupBindingID: "grp1"},
			wantLevel: LevelAggregateOnly,
		},
		{
			name:   "group context with no group identity: no substitution",
			viewer: Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{
				IntentVisibility: "spot-followers",
				GroupIdentity:    "",
			},
			ctx:       Context{GroupBindingID: "grp1"},
			wantLevel: LevelFirstName,
		},
		{
			name:   "no group binding: no substitution even with group identity",
			viewer: Viewer{UserID: "u2", FollowsSpot: true},
			participant: Participant{
				IntentVisibility: "spot-followers",
				GroupIdentity:    "SpeedyRunner",
			},
			ctx:       Context{GroupBindingID: ""},
			wantLevel: LevelFirstName,
		},
		// Worked render scenarios from visibility-and-identity.md §2.5
		// Scenario A: public intent, signed-in non-follower
		{
			name:        "§2.5 scenario A: public intent, signed-in non-follower sees first name",
			viewer:      Viewer{UserID: "stranger"},
			participant: Participant{IntentVisibility: "public"},
			ctx:         noCtx,
			wantLevel:   LevelFirstName,
		},
		// Scenario B: circle intent, non-circle member sees aggregate
		{
			name:        "§2.5 scenario B: circle intent, non-circle viewer sees aggregate",
			viewer:      Viewer{UserID: "u99"},
			participant: Participant{IntentVisibility: "circle"},
			ctx:         noCtx,
			wantLevel:   LevelAggregateOnly,
		},
		// Scenario C: group card, spot-follower, group identity set → nickname
		{
			name:   "§2.5 scenario C: group card narrows to nickname",
			viewer: Viewer{UserID: "u2", FollowsSpot: true, IsGroupMember: true},
			participant: Participant{
				IntentVisibility: "spot-followers",
				GroupIdentity:    "Rider42",
			},
			ctx:       Context{GroupBindingID: "grp42", Surface: "group-card"},
			wantLevel: LevelNickname,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Resolve(tc.viewer, tc.participant, tc.ctx)
			if got != tc.wantLevel {
				t.Errorf("Resolve() = %v, want %v", got, tc.wantLevel)
			}
		})
	}
}

// TestResolve_WorkedRenders_Section25 pins the three worked renders of
// visibility-and-identity.md §2.5 as fixtures. Same backend state — Alice
// (visibility spot-followers, display pref first-name) and Bob (circle-only,
// default circle pref = full) — rendered for three viewers.
func TestResolve_WorkedRenders_Section25(t *testing.T) {
	spotDayCtx := Context{SpotID: "lahinch", SpotIsPublic: true, Surface: "spot-day"}

	alice := Participant{
		UserID:               "alice",
		IntentVisibility:     "spot-followers",
		FollowerDisplayLevel: LevelFirstName,
	}
	bob := Participant{
		UserID:           "bob",
		IntentVisibility: "circle",
		// CircleDisplayLevel unset → defaults to full.
	}

	t.Run("viewer 1: follows Lahinch, not in Bob's circle", func(t *testing.T) {
		// "7 going to Lahinch this Saturday — Alice from 14:00 and 6 others."
		viewer := Viewer{UserID: "v1", FollowsSpot: true}
		if got := Resolve(viewer, alice, spotDayCtx); got != LevelFirstName {
			t.Errorf("Alice for spot-follower = %v, want %v (named)", got, LevelFirstName)
		}
		if got := Resolve(viewer, bob, spotDayCtx); got != LevelAggregateOnly {
			t.Errorf("Bob for non-circle viewer = %v, want %v (folded into '6 others')", got, LevelAggregateOnly)
		}
	})

	t.Run("viewer 2: in Bob's circle, does not follow the spot", func(t *testing.T) {
		// "7 going — including 2 people you know" → list shows Bob (full), Alice aggregate.
		viewer := Viewer{UserID: "v2", IsCircle: true}
		if got := Resolve(viewer, bob, spotDayCtx); got != LevelFullDisplayName {
			t.Errorf("Bob for circle viewer = %v, want %v (full)", got, LevelFullDisplayName)
		}
		if got := Resolve(viewer, alice, spotDayCtx); got != LevelAggregateOnly {
			t.Errorf("Alice for non-follower = %v, want %v (aggregate)", got, LevelAggregateOnly)
		}
	})

	t.Run("viewer 3: signed-out web", func(t *testing.T) {
		// "7 going this Saturday. Earliest arrival around 14:00." — no names.
		viewer := Viewer{UserID: "", Platform: "web"}
		webCtx := Context{SpotID: "lahinch", SpotIsPublic: true, Surface: "web"}
		if got := Resolve(viewer, alice, webCtx); got != LevelAggregateOnly {
			t.Errorf("Alice for anonymous viewer = %v, want %v", got, LevelAggregateOnly)
		}
		if got := Resolve(viewer, bob, webCtx); got != LevelAggregateOnly {
			t.Errorf("Bob for anonymous viewer = %v, want %v", got, LevelAggregateOnly)
		}
	})
}
