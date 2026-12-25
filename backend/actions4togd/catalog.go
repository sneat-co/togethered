// Package actions4togd defines the ToGethered conversational action catalog
// (spec layer only — no facade imports).
//
// This package ships ActionDef values and the deterministic interpretation
// rules only — the Defs plus Examples, arg schemas and ValidateArgs validation.
// The Resolve and Execute bindings are registered by the host: a bots host
// binds them to the real ToGethered application API, while sneat-cli binds
// stubs that need no backend.
package actions4togd

import (
	"github.com/sneat-co/sneat-go-core/convospec"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// ExtensionID is the Sneat extension identifier for ToGethered.
const ExtensionID coretypes.ExtID = "togethered"

// Likelihood enum values (§2.1 of the scenario catalogue).
const (
	LikelihoodNo       = "no"
	LikelihoodUnlikely = "unlikely"
	LikelihoodMaybe    = "maybe"
	LikelihoodLikely   = "likely"
	LikelihoodYes      = "yes"
)

var likelihoodEnum = []string{
	LikelihoodNo,
	LikelihoodUnlikely,
	LikelihoodMaybe,
	LikelihoodLikely,
	LikelihoodYes,
}

// Visibility enum values.
const (
	VisibilityCircle        = "circle"
	VisibilitySpotFollowers = "spot-followers"
	VisibilityPublic        = "public"
)

var visibilityEnum = []string{
	VisibilityCircle,
	VisibilitySpotFollowers,
	VisibilityPublic,
}

// FollowKind enum values.
const (
	FollowKindSpot = "spot"
	FollowKindUser = "user"
)

var followKindEnum = []string{FollowKindSpot, FollowKindUser}

// LiftKind enum values.
const (
	LiftNeed  = "need"
	LiftOffer = "offer"
)

var liftEnum = []string{LiftNeed, LiftOffer}

// RecordIntentDef is togethered.record_intent — record a user's intention
// to attend a spot on a given date with optional time window and activities.
//
// Likelihood mapping (§2.1):
//
//	"I'm going" / "count me in" / "I'll be there" → yes
//	"probably" / "should make it" / "most likely"  → likely
//	"I'll try" / "not sure" / "maybe"              → maybe
//	"unlikely" / "probably not"                    → unlikely
//	"can't make it" / "not this time" / "I'm out"  → no
var RecordIntentDef = convospec.ActionDef{
	ID:        "togethered.record_intent",
	Extension: string(ExtensionID),
	Summary:   "Record an intent to attend a spot on a date",
	Description: "Creates or upserts the user's intent to attend a spot (e.g. a beach, " +
		"court, park) on a specific date. One intent per user per spot-day. " +
		"Likelihood must be mapped from natural-language phrases by §2.1 of the " +
		"scenario catalogue before this action is called.",
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier, e.g. \"Lahinch\" or \"Park Court\"",
		},
		{
			Name:        "date",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Date in YYYY-MM-DD after resolution from relative references (today/tomorrow/weekday names)",
		},
		{
			Name:        "arrival",
			Type:        convospec.ArgTypeString,
			Description: "Arrival time HH:MM (24h). Omit when not known.",
		},
		{
			Name:        "departure",
			Type:        convospec.ArgTypeString,
			Description: "Departure time HH:MM (24h). Omit when vague (e.g. 'till sunset').",
		},
		{
			Name:        "activities",
			Type:        convospec.ArgTypeStringSlice,
			Description: "List of planned activities, e.g. [\"kitesurfing\", \"swimming\"]",
		},
		{
			Name:        "likelihood",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Enum:        likelihoodEnum,
			Description: "Commitment level: no | unlikely | maybe | likely | yes",
		},
		{
			Name:        "note",
			Type:        convospec.ArgTypeString,
			Description: "Free-text note attached to the intent",
		},
		{
			Name:        "visibility",
			Type:        convospec.ArgTypeString,
			Enum:        visibilityEnum,
			Description: "Who can see this intent: circle | spot-followers | public. Defaults to spot-followers when omitted.",
		},
	},
	Examples: []convospec.Example{
		{
			// "around 3" → arrival 15:00; "till sunset" is too vague to map to a
			// time, so departure is omitted; "Kitesurfing at Lahinch Sunday" is a
			// concrete plan with no hedging → likelihood yes per §2.1 ("I'll be there"
			// family; bare statement of fact with activity and place = full intent).
			UserText: "Kitesurfing at Lahinch Sunday around 3 till sunset",
			Args: map[string]any{
				"spot":       "Lahinch",
				"date":       "<next-sunday>",
				"arrival":    "15:00",
				"activities": []string{"kitesurfing"},
				"likelihood": LikelihoodYes,
			},
		},
		{
			// "Probably" → likely (§2.1); "after work" → ~18:00 arrival; no spot
			// given so spot stays as a token to be resolved later via NLU-030.
			UserText: "Probably basketball after work",
			Args: map[string]any{
				"spot":       "<ask>",
				"date":       "<ask>",
				"arrival":    "18:00",
				"activities": []string{"basketball"},
				"likelihood": LikelihoodLikely,
			},
		},
		{
			// Wide window, no specific time → omit arrival/departure; bare presence
			// statement with "most of Saturday" implies the user will be there — likely.
			UserText: "I'll be around the beach most of Saturday",
			Args: map[string]any{
				"spot":       "<ask>",
				"date":       "<next-saturday>",
				"likelihood": LikelihoodLikely,
			},
		},
		{
			// "Not sure yet" → maybe (§2.1); "after lunch" → arrival ~13:00.
			UserText: "Not sure yet, but likely after lunch",
			Args: map[string]any{
				"spot":       "<ask>",
				"date":       "<ask>",
				"arrival":    "13:00",
				"likelihood": LikelihoodMaybe,
			},
		},
	},
	Result: "intent ID and confirmation one-liner",
}

// ChangeIntentDef is togethered.change_intent — update one or more fields
// of an existing intent identified by spot + date.
var ChangeIntentDef = convospec.ActionDef{
	ID:        "togethered.change_intent",
	Extension: string(ExtensionID),
	Summary:   "Change an existing intent",
	Description: "Updates selected fields on the user's intent for a given spot-day. " +
		"Only the fields that are explicitly provided are changed; omitted args are left untouched.",
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier of the intent to change",
		},
		{
			Name:        "date",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Date (YYYY-MM-DD) of the intent to change",
		},
		{
			Name:        "arrival",
			Type:        convospec.ArgTypeString,
			Description: "New arrival time HH:MM",
		},
		{
			Name:        "departure",
			Type:        convospec.ArgTypeString,
			Description: "New departure time HH:MM",
		},
		{
			Name:        "activities",
			Type:        convospec.ArgTypeStringSlice,
			Description: "New activities list (replaces existing)",
		},
		{
			Name:        "likelihood",
			Type:        convospec.ArgTypeString,
			Enum:        likelihoodEnum,
			Description: "New likelihood level",
		},
		{
			Name:        "note",
			Type:        convospec.ArgTypeString,
			Description: "New note",
		},
		{
			Name:        "visibility",
			Type:        convospec.ArgTypeString,
			Enum:        visibilityEnum,
			Description: "New visibility setting",
		},
	},
	Examples: []convospec.Example{
		{
			// Changing time on an existing intent.
			UserText: "Actually I'll be at Lahinch Saturday from 4 not 3",
			Args: map[string]any{
				"spot":    "Lahinch",
				"date":    "<next-saturday>",
				"arrival": "16:00",
			},
		},
		{
			// "I can't make it this week" → drop likelihood to no, targeting the
			// nearest matching intent. Change (not cancel) because the intent record
			// stays visible to followers as "can't make it" (INT-050 soft cancel).
			UserText: "I can't make it this week",
			Args: map[string]any{
				"spot":       "<ask>",
				"date":       "<ask>",
				"likelihood": LikelihoodNo,
			},
		},
	},
	Result: "updated field summary",
}

// CancelIntentDef is togethered.cancel_intent — remove an intent entirely.
// Requires confirmation (destructive).
var CancelIntentDef = convospec.ActionDef{
	ID:        "togethered.cancel_intent",
	Extension: string(ExtensionID),
	Summary:   "Cancel (delete) an intent",
	Description: "Permanently removes the user's intent for the given spot-day. " +
		"Use togethered.change_intent with likelihood=no for a soft 'can't make it' that " +
		"stays visible; use this only when the user explicitly asks to remove/delete the plan.",
	Confirm: true,
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier",
		},
		{
			Name:        "date",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Date (YYYY-MM-DD) of the intent to cancel",
		},
	},
	Examples: []convospec.Example{
		{
			UserText: "Remove my plan at Lahinch this Saturday",
			Args: map[string]any{
				"spot": "Lahinch",
				"date": "<next-saturday>",
			},
		},
	},
	Result: "confirmation of cancellation",
}

// QuerySpotDayDef is togethered.query_spot_day — show who's at a spot on a date.
var QuerySpotDayDef = convospec.ActionDef{
	ID:        "togethered.query_spot_day",
	Extension: string(ExtensionID),
	Summary:   "Query who is at a spot on a day",
	Description: "Returns the aggregated attendance picture for a spot on a given date: " +
		"counts by likelihood, activities, time windows, lifts — rendered for the viewer's " +
		"identity level.",
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier",
		},
		{
			Name:        "date",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Date (YYYY-MM-DD)",
		},
	},
	Examples: []convospec.Example{
		{
			UserText: "Who's at Lahinch this Saturday?",
			Args: map[string]any{
				"spot": "Lahinch",
				"date": "<next-saturday>",
			},
		},
		{
			UserText: "What's happening at the beach today?",
			Args: map[string]any{
				"spot": "<ask>",
				"date": "<today>",
			},
		},
	},
	Result: "attendance summary: counts, activities, lifts",
}

// FollowDef is togethered.follow — subscribe to a spot or user's activity.
var FollowDef = convospec.ActionDef{
	ID:        "togethered.follow",
	Extension: string(ExtensionID),
	Summary:   "Follow a spot or user",
	Description: "Creates a subscription that delivers notifications when others post intents " +
		"matching the given activity and weekday filters. Weekdays and activities default to " +
		"wildcard (*) when omitted.",
	Args: []convospec.ArgDef{
		{
			Name:        "kind",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Enum:        followKindEnum,
			Description: "spot | user",
		},
		{
			Name:        "target",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name / user name or identifier to follow",
		},
		{
			Name:        "activities",
			Type:        convospec.ArgTypeStringSlice,
			Description: "Filter notifications to these activities (empty = all)",
		},
		{
			Name:        "weekdays",
			Type:        convospec.ArgTypeStringSlice,
			Description: "Filter notifications to these weekdays, e.g. [\"saturday\",\"sunday\"] (empty = all)",
		},
	},
	Examples: []convospec.Example{
		{
			UserText: "Follow Lahinch for kitesurfing on weekends",
			Args: map[string]any{
				"kind":       FollowKindSpot,
				"target":     "Lahinch",
				"activities": []string{"kitesurfing"},
				"weekdays":   []string{"saturday", "sunday"},
			},
		},
	},
	Result: "subscription confirmation with filter summary",
}

// UnfollowDef is togethered.unfollow — remove a subscription.
var UnfollowDef = convospec.ActionDef{
	ID:        "togethered.unfollow",
	Extension: string(ExtensionID),
	Summary:   "Unfollow a spot or user",
	Args: []convospec.ArgDef{
		{
			Name:        "kind",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Enum:        followKindEnum,
			Description: "spot | user",
		},
		{
			Name:        "target",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name / user name or identifier to unfollow",
		},
	},
	Examples: []convospec.Example{
		{
			UserText: "Stop following Lahinch",
			Args: map[string]any{
				"kind":   FollowKindSpot,
				"target": "Lahinch",
			},
		},
	},
	Result: "confirmation of unfollow",
}

// SetLiftDef is togethered.set_lift — signal a lift need or offer on an intent.
var SetLiftDef = convospec.ActionDef{
	ID:        "togethered.set_lift",
	Extension: string(ExtensionID),
	Summary:   "Signal a lift need or offer on a spot-day intent",
	Description: "Attaches a ride-sharing signal to the user's intent for a spot-day. " +
		"No routing, matching or payments — only the signal (LIFT-010). " +
		"Specify 'need' or 'offer'. For offers, seats indicates how many people can be taken.",
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier",
		},
		{
			Name:        "date",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Date (YYYY-MM-DD) of the intent",
		},
		{
			Name:        "lift",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Enum:        liftEnum,
			Description: "need | offer",
		},
		{
			Name:        "seats",
			Type:        convospec.ArgTypeInt,
			Description: "Number of seats available (for offers)",
		},
		{
			Name:        "area",
			Type:        convospec.ArgTypeString,
			Description: "Pickup/dropoff area, e.g. \"Ennis\"",
		},
		{
			Name:        "note",
			Type:        convospec.ArgTypeString,
			Description: "Free-text note, e.g. timing or contact detail",
		},
	},
	Examples: []convospec.Example{
		{
			UserText: "I can take 3 from Ennis to Lahinch Sunday",
			Args: map[string]any{
				"spot":  "Lahinch",
				"date":  "<next-sunday>",
				"lift":  LiftOffer,
				"seats": 3,
				"area":  "Ennis",
			},
		},
		{
			UserText: "Need a lift to Lahinch this Saturday",
			Args: map[string]any{
				"spot": "Lahinch",
				"date": "<next-saturday>",
				"lift": LiftNeed,
			},
		},
	},
	Result: "lift signal confirmation rendered on the spot-day card",
}

// JoinRegularDef is togethered.join_regular — become a regular at a spot's
// recurring activity so each occurrence auto-creates a provisional intent.
var JoinRegularDef = convospec.ActionDef{
	ID:        "togethered.join_regular",
	Extension: string(ExtensionID),
	Summary:   "Become a regular at a spot's recurring activity",
	Description: "Adds the user as a regular of a recurring activity at a spot, so every " +
		"occurrence auto-creates a provisional intent at their default likelihood. When the spot " +
		"has more than one recurring activity the user is asked which. Likelihood defaults to likely " +
		"and may not exceed likely (a pattern can promise 'most likely', never a firm 'yes').",
	Args: []convospec.ArgDef{
		{
			Name:        "spot",
			Type:        convospec.ArgTypeString,
			Required:    true,
			Description: "Spot name or identifier",
		},
		{
			Name:        "likelihood",
			Type:        convospec.ArgTypeString,
			Enum:        likelihoodEnum,
			Description: "Default likelihood for the auto-created intents (defaults to likely)",
		},
	},
	Examples: []convospec.Example{
		{UserText: "I'm a regular at Lahinch", Args: map[string]any{"spot": "Lahinch"}},
		{UserText: "Add me to the regulars for Lahinch", Args: map[string]any{"spot": "Lahinch"}},
		{UserText: "I usually make the sessions at Lahinch", Args: map[string]any{"spot": "Lahinch", "likelihood": "likely"}},
	},
	Result: "confirmation that the user joined the spot's regular activity",
}

// AllDefs is the ordered set of all ToGethered action definitions.
var AllDefs = []convospec.ActionDef{
	RecordIntentDef,
	ChangeIntentDef,
	CancelIntentDef,
	QuerySpotDayDef,
	FollowDef,
	UnfollowDef,
	SetLiftDef,
	JoinRegularDef,
}
