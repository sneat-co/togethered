package models4togd

// card_content.go — neutral card content builder (pure function, no DB, no
// platform imports). Architecture §4-5: CardContent stays NEUTRAL DATA.
// The host maps it to a MessagePlan; the renderer maps that to a platform send.
//
// # Action token vocabulary
//
// Tokens follow the SYS-CB-010 grammar: "<verb>_<subject>_<args>" ≤ 64 bytes.
// They are PLAIN STRINGS defined here. The host/bot encoder serialises them
// into Telegram callback_data (or WhatsApp interactive id). This package must
// NOT import botstoken or any bot framework.
//
//	Token                              Meaning
//	going_sd_{spotID}_{date}           User taps "I'm going" on this spot-day card
//	maybe_sd_{spotID}_{date}           User taps "Maybe"
//	change_sd_{spotID}_{date}          Open "change my intent" flow (bounces to DM)
//	details_sd_{spotID}_{date}         View full spot-day detail (DAY-010)
//	invite_sd_{spotID}_{date}          Share/invite link (DAY-040)
//	mute_grp_{platform}_{chatID}       Mute card updates for this binding
//
// The {date} arg is in "2006-01-02" format (10 chars). The combined token fits
// within 64 bytes for any realistic spotID (≤ 16 chars) and chatID (≤ 20 chars).
//
// # Ordering
//
// Attendee list ordering follows §2.1 from scenario-catalogue.md:
//
//	1. LikelihoodYes ("going") — earliest arrival first
//	2. LikelihoodLikely ("likely") — earliest arrival first
//	3. LikelihoodMaybe — count only, no names
//	4. LikelihoodNo (cancelled) — "can't make it" entries
//
// Activities summary: sorted alphabetically by activity name for determinism.
//
// # RenderedVersion: content hash
//
// The caller should hash the serialised CardContent (e.g. JSON bytes,
// SHA-256 truncated to 16 hex chars) and store it as SpotDayCardDbo.RenderedVersion.
// BuildSpotDayCardContent is deterministic for the same inputs, so equal
// content produces equal hashes — the no-op guard (SYS-CARD-020) follows
// automatically without any monotonic counter.

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// CardAction represents one button or interactive element on the card.
// Label is the human-visible text; Token is the ≤64-byte action key the host
// will encode into a platform callback.
type CardAction struct {
	Label string
	Token string
}

// AttendeeEntry is one resolved attendee line for the card.
// DisplayName is the name after visibility resolution (may be empty when the
// participant should be counted but not named).
type AttendeeEntry struct {
	UserID      string
	DisplayName string // empty → aggregate-only (counted, not named)
	Likelihood  Likelihood
	TimeArrival string // "HH:MM" in spot's timezone
}

// ActivityCount summarises one activity for the activities line.
type ActivityCount struct {
	Activity string
	Count    int
}

// LiftSummary is the lift line on the card.
type LiftSummary struct {
	OffersCount int
	NeedsCount  int
}

// CardContent is the neutral, platform-agnostic content of a spot-day card.
// The host maps each field to a MessagePlan element; the renderer handles
// platform-specific formatting.
type CardContent struct {
	// Header is the first line, e.g. "🏖️ Lahinch Beach — Saturday, 18 July"
	Header string
	// GoingCount is the total number of ≥likely attendees.
	GoingCount int
	// LikelyCount is the subset of GoingCount with likelihood=likely.
	LikelyCount int
	// MaybeCount is the number of maybe attendees (not included in GoingCount).
	MaybeCount int
	// NamedAttendees are going/likely attendees whose identity is visible.
	// They are ordered by likelihood (going first) then earliest arrival.
	NamedAttendees []AttendeeEntry
	// CancelledAttendees are "can't make it" (likelihood=no) entries.
	CancelledAttendees []AttendeeEntry
	// Activities summarises activity counts across going+likely intents.
	Activities []ActivityCount
	// Lifts is the lift signal summary (zero values = no lift line).
	Lifts LiftSummary
	// Actions is the ordered list of interactive buttons.
	Actions []CardAction
}

// spotDayIntent is a minimal view of an intent for card building.
// We accept SpotDayIntent values directly from the spot-day record.

// BuildSpotDayCardContent builds a CardContent from domain state. It is a pure
// function: same inputs always produce the same output (deterministic ordering,
// no side effects).
//
// Parameters:
//   - spot: the spot record (for emoji, title, timezone).
//   - date: the spot-day date. Weekday is derived from this date in the spot's
//     IANA timezone at render time (never stored separately, §2.2).
//   - intents: all intents on this spot-day keyed by intentID.
//   - binding: the group binding (for action token construction).
//   - resolveDisplay: caller-provided identity resolver. Given a userID and
//     likelihood, it returns the displayName to use (empty = aggregate-only).
//     The card builder never calls visibility4togd.Resolve directly; the caller
//     (facade4togd) wires it, keeping the content builder free of all
//     resolver dependencies.
//   - now: current time (for timezone derivation).
func BuildSpotDayCardContent(
	spot *SpotDbo,
	date time.Time,
	intents map[string]*SpotDayIntent,
	binding *GroupBindingDbo,
	resolveDisplay func(userID string, likelihood Likelihood) string,
	now time.Time,
) CardContent {
	// Derive weekday in the spot's timezone (§2.2 — never store weekday).
	loc := spotLocation(spot)
	dateInZone := date.In(loc)
	weekdayStr := dateInZone.Weekday().String() // "Saturday"
	dateStr := dateInZone.Format("2 January")   // "18 July"
	headerDate := fmt.Sprintf("%s, %s", weekdayStr, dateStr)

	spotEmoji := spot.GetEmoji()
	header := fmt.Sprintf("%s %s — %s", spotEmoji, spot.Title, headerDate)

	// Classify intents by likelihood.
	type intentInfo struct {
		userID     string
		likelihood Likelihood
		arrival    string
		activities []string
		liftAvail  bool
		liftNeeded bool
	}

	var (
		going     []intentInfo
		maybe     []intentInfo
		cancelled []intentInfo
	)

	for _, intent := range intents {
		info := intentInfo{
			userID:     intent.UserID,
			likelihood: intent.Likelihood,
			arrival:    intent.TimeArrival,
			activities: intent.Activities,
			liftAvail:  intent.RideAvailable,
			liftNeeded: intent.RideNeeded,
		}
		switch intent.Likelihood {
		case LikelihoodYes, LikelihoodLikely:
			going = append(going, info)
		case LikelihoodMaybe:
			maybe = append(maybe, info)
		case LikelihoodNo, LikelihoodUnlikely:
			cancelled = append(cancelled, info)
		}
	}

	// Sort going/likely: yes before likely, then earliest arrival.
	sort.Slice(going, func(i, j int) bool {
		li, lj := going[i].likelihood, going[j].likelihood
		// yes > likely
		if li != lj {
			if li == LikelihoodYes {
				return true
			}
			if lj == LikelihoodYes {
				return false
			}
		}
		return going[i].arrival < going[j].arrival // lexicographic "HH:MM" sort
	})

	// Build named attendee list and counts.
	goingCount := len(going)
	likelyCount := 0
	for _, g := range going {
		if g.likelihood == LikelihoodLikely {
			likelyCount++
		}
	}
	maybeCount := len(maybe)

	var namedAttendees []AttendeeEntry
	for _, g := range going {
		displayName := ""
		if resolveDisplay != nil {
			displayName = resolveDisplay(g.userID, g.likelihood)
		}
		namedAttendees = append(namedAttendees, AttendeeEntry{
			UserID:      g.userID,
			DisplayName: displayName,
			Likelihood:  g.likelihood,
			TimeArrival: g.arrival,
		})
	}

	var cancelledAttendees []AttendeeEntry
	for _, c := range cancelled {
		displayName := ""
		if resolveDisplay != nil {
			displayName = resolveDisplay(c.userID, c.likelihood)
		}
		cancelledAttendees = append(cancelledAttendees, AttendeeEntry{
			UserID:      c.userID,
			DisplayName: displayName,
			Likelihood:  c.likelihood,
		})
	}

	// Activities summary across going+likely intents.
	activityCounts := map[string]int{}
	for _, g := range going {
		for _, a := range g.activities {
			if strings.TrimSpace(a) != "" {
				activityCounts[a]++
			}
		}
	}
	var activities []ActivityCount
	for a, n := range activityCounts {
		activities = append(activities, ActivityCount{Activity: a, Count: n})
	}
	// Stable sort: descending count, then alphabetical.
	sort.Slice(activities, func(i, j int) bool {
		if activities[i].Count != activities[j].Count {
			return activities[i].Count > activities[j].Count
		}
		return activities[i].Activity < activities[j].Activity
	})

	// Lift summary.
	lifts := LiftSummary{}
	for _, g := range going {
		if g.liftAvail {
			lifts.OffersCount++
		}
		if g.liftNeeded {
			lifts.NeedsCount++
		}
	}

	// Action tokens (see token vocabulary in package doc).
	spotID := ""
	chatID := ""
	platform := ""
	dateArg := date.Format(time.DateOnly)
	if binding != nil {
		spotID = binding.SpotID
		chatID = binding.GroupChatID
		platform = binding.Platform
	}

	actions := []CardAction{
		{
			Label: "I'm going",
			Token: fmt.Sprintf("going_sd_%s_%s", spotID, dateArg),
		},
		{
			Label: "Maybe",
			Token: fmt.Sprintf("maybe_sd_%s_%s", spotID, dateArg),
		},
		{
			Label: "Change",
			Token: fmt.Sprintf("change_sd_%s_%s", spotID, dateArg),
		},
		{
			Label: "Details",
			Token: fmt.Sprintf("details_sd_%s_%s", spotID, dateArg),
		},
		{
			Label: "Invite",
			Token: fmt.Sprintf("invite_sd_%s_%s", spotID, dateArg),
		},
	}
	if binding != nil && !binding.Muted {
		actions = append(actions, CardAction{
			Label: "Mute",
			Token: fmt.Sprintf("mute_grp_%s_%s", platform, chatID),
		})
	}

	return CardContent{
		Header:             header,
		GoingCount:         goingCount,
		LikelyCount:        likelyCount,
		MaybeCount:         maybeCount,
		NamedAttendees:     namedAttendees,
		CancelledAttendees: cancelledAttendees,
		Activities:         activities,
		Lifts:              lifts,
		Actions:            actions,
	}
}

// spotLocation returns the *time.Location for a spot's timezone, falling back
// to UTC when the spot has no timezone or an unrecognised timezone name.
func spotLocation(spot *SpotDbo) *time.Location {
	if spot != nil && spot.Timezone != nil && spot.Timezone.Iana != "" {
		if loc, err := time.LoadLocation(spot.Timezone.Iana); err == nil {
			return loc
		}
	}
	return time.UTC
}
