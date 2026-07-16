package visibility4togd

// IdentityLevel ordered enum (lower = less identity revealed).
type IdentityLevel int

const (
	LevelHidden               IdentityLevel = 0
	LevelAggregateOnly        IdentityLevel = 1
	LevelAnonymousParticipant IdentityLevel = 2
	LevelNickname             IdentityLevel = 3
	LevelFirstName            IdentityLevel = 4
	LevelFullDisplayName      IdentityLevel = 5
)

// Viewer describes who is requesting the view of a participant.
type Viewer struct {
	UserID      string // empty = anonymous/signed-out
	Platform    string
	GroupChatID string // empty if not in group context
	// Relations to participant:
	IsSelf        bool
	IsCircle      bool // linked contact/friend edge
	FollowsUser   bool
	BlockedEither bool // either party blocked the other
	FollowsSpot   bool
	IsGroupMember bool
}

// Participant describes the person whose identity level is being resolved.
type Participant struct {
	UserID           string
	IntentVisibility string // circle|spot-followers|public; empty = spot-followers
	// Display prefs (from IDY-040):
	CircleDisplayLevel   IdentityLevel // default LevelFullDisplayName
	FollowerDisplayLevel IdentityLevel // default LevelFirstName
	PublicDisplayLevel   IdentityLevel // default LevelFirstName
	Nickname             string
	GroupIdentity        string // group-context display name/handle
}

// Context describes the surface and group context in which the view occurs.
type Context struct {
	SpotID         string
	SpotIsPublic   bool
	Surface        string // notification|spot-day|group-card|dm-summary|web
	GroupBindingID string // empty if not group context
}

// Resolve returns the IdentityLevel at which the viewer sees the participant,
// following the decision order from visibility-and-identity.md §2.3.
func Resolve(viewer Viewer, participant Participant, ctx Context) IdentityLevel {
	// Step 1: isSelf → always full display
	if viewer.IsSelf {
		return LevelFullDisplayName
	}

	// Step 2: blockedEither → hidden
	if viewer.BlockedEither {
		return LevelHidden
	}

	// Step 3: anonymous viewer → floor at aggregate only
	if viewer.UserID == "" {
		return LevelAggregateOnly
	}

	// Step 4: Per intent visibility.
	// Empty and unknown values normalize to the default "spot-followers"
	// (the most private option that still makes the gathering work —
	// REQ: plan-visibility).
	vis := participant.IntentVisibility
	if vis != "circle" && vis != "public" {
		vis = "spot-followers"
	}

	var level IdentityLevel
	switch vis {
	case "circle":
		if viewer.IsCircle {
			level = participant.CircleDisplayLevel
			if level == LevelHidden {
				level = LevelFullDisplayName // default
			}
		} else {
			level = LevelAggregateOnly
		}
	case "public":
		level = participant.PublicDisplayLevel
		if level == LevelHidden {
			level = LevelFirstName // default
		}
	default: // "spot-followers"
		if viewer.FollowsSpot || viewer.IsGroupMember {
			level = participant.FollowerDisplayLevel
			if level == LevelHidden {
				level = LevelFirstName // default
			}
		} else {
			level = LevelAggregateOnly
		}
	}

	// Step 5: Group-card context with group identity set — substitute with LevelNickname
	// but never widen beyond step 4's level.
	if ctx.GroupBindingID != "" && participant.GroupIdentity != "" {
		if level >= LevelFirstName {
			// Step 4 gave at least FirstName — substitute with Nickname (may be narrower)
			if LevelNickname < level {
				level = LevelNickname
			}
		}
		// If step 4 gave AggregateOnly or lower, keep it (never widen)
	}

	return level
}
