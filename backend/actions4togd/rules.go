package actions4togd

// Deterministic interpretation rules for the mock LLM
// (sneat-go-core/convo/convollm/llmmock), migrated from that package's
// package-private grammar so ToGethered is the only place that knows its own
// conversational vocabulary. They live in this spec-only package (no facade
// imports, mirroring the ActionDefs above) rather than in convo4togd (which
// binds the facade handlers); convo4togd.Catalog attaches them via
// Catalog().MustWithRules.
//
// Likelihood phrase mapping (§2.1 of the scenario catalogue — one table, used
// everywhere):
//
//	yes     : "i'?m going" / "i'?ll be there" / "count me in"
//	likely  : "probably" / "most likely" / "should make it"
//	maybe   : "maybe" / "ill try" / "not sure" (yet)
//	unlikely: "unlikely" / "probably not"
//	no      : "cant make it" / "not this time" / "im out"

import (
	"regexp"
	"strings"
	"time"

	"github.com/sneat-co/sneat-go-core/convo/convodates"
	"github.com/sneat-co/sneat-go-core/convospec"
)

// Rules has no declarative entries: every one of this catalog's eight rules
// needs the imperative form — see RuleFuncs.
var Rules []convospec.Rule

// RuleFuncs are, every one of them, imperative, and every one of them stays
// in the EXACT order the old central `rules` slice tried them in
// (RecordIntent, ChangeIntent, CancelIntent, QuerySpotDay, Follow, Unfollow,
// SetLift, JoinRegular). That order is load-bearing: RecordIntent explicitly
// excludes text the other verbs' regexes claim (reChangeVerbs, reCancelVerbs,
// reQueryVerbs, reFollowSpot, reUnfollowSpot, reLiftOffer, reLiftNeed), so it
// must never run after one of those already had a chance to misfire, and
// Follow/Unfollow are pattern-adjacent enough ("follow X" / "stop following
// X") that reordering them is not obviously safe either. Rather than argue
// pattern-disjointness rule by rule, all eight stay RuleFuncs in their
// original relative order — the new engine runs a catalog's RuleFuncs in
// slice order before any of its declarative Rules, so this exactly
// reproduces the old engine's ordering.
//
// Beyond ordering, most of these also need relative-date arithmetic against a
// clock (convodates.ExtractDateTime), several independently-optional derived
// args (spot, date, arrival, activities, likelihood, seats, area — not all
// captured by one pattern), and/or a target action that depends on a
// condition (RecordIntent vs. the negative-certainty redirect to
// ChangeIntent) — all reasons a declarative Rule cannot express them anyway.
var RuleFuncs = []convospec.RuleFunc{
	ruleTogdRecordIntent,
	ruleTogdChangeIntent,
	ruleTogdCancelIntent,
	ruleTogdQuerySpotDay,
	ruleTogdFollow,
	ruleTogdUnfollow,
	ruleTogdSetLift,
	ruleTogdJoinRegular,
}

// ─── likelihood phrase tables (§2.1) ──────────────────────────────────────

// likelihoodPhrases maps normalized phrase substrings to a likelihood level.
// Phrases are checked in declaration order; put more specific patterns first.
var likelihoodPhrases = []struct {
	phrase     string
	likelihood string
}{
	// yes
	{"im going", "yes"},
	{"i am going", "yes"},
	{"ill be there", "yes"},
	{"count me in", "yes"},
	// likely
	{"most likely", "likely"},
	{"should make it", "likely"},
	{"probably", "likely"},
	// unlikely
	{"probably not", "unlikely"},
	{"unlikely", "unlikely"},
	// no
	{"cant make it", "no"},
	{"cannot make it", "no"},
	{"not this time", "no"},
	{"im out", "no"},
	{"i am out", "no"},
	// maybe (after "probably not" so the negative is caught first)
	{"not sure", "maybe"},
	{"ill try", "maybe"},
	{"maybe", "maybe"},
}

// Phrases are matched against convospec.NormalizeText output, which ELIDES an
// apostrophe inside a word ("i'll" -> "ill"), so these entries are written in
// that elided form. They are plain substrings, not patterns.

// classifyLikelihood returns the likelihood level for a normalized text, and
// the matched phrase (so callers can strip it). Returns ("", "") when no phrase
// is recognized.
func classifyLikelihood(text string) (likelihood, matched string) {
	for _, entry := range likelihoodPhrases {
		if strings.Contains(text, entry.phrase) {
			return entry.likelihood, entry.phrase
		}
	}
	return "", ""
}

// ─── shared regexes ──────────────────────────────────────────────────────────

var (
	// arrival time: "around 3", "from 3pm", "at 15:00", "from noon" etc.
	reArrivalAt = regexp.MustCompile(`\b(?:from|around|at) (\d{1,2})(?::(\d{2}))?\s*(am|pm)?\b`)
	// pm-context keywords: when present and no explicit am/pm, single-digit hours (1–9) become PM.
	rePMContext  = regexp.MustCompile(`\b(?:sunset|dusk|afternoon|evening|pm)\b`)
	reAfterLunch = regexp.MustCompile(`\bafter lunch\b`)
	reAfterWork  = regexp.MustCompile(`\bafter work\b`)
	reMorning    = regexp.MustCompile(`\b(?:this |in the )?morning\b`)
	reAfternoon  = regexp.MustCompile(`\b(?:this |in the )?afternoon\b`)
	reEvening    = regexp.MustCompile(`\b(?:this |in the )?evening\b`)
	reNoon       = regexp.MustCompile(`\baround noon\b`)

	// intent-record verbs and presence indicators (normalized = lowercase input)
	// Includes both activity words and likelihood-positive phrases that imply presence.
	// Longer alternatives come first so the regex engine matches them before shorter prefixes.
	reRecordVerbs = regexp.MustCompile(`\b(?:i'?ll be|i will be|going|kitesurfing|kitesurf|kite|surfing|surf|basketball|swimming|swim|running|cycling|hiking|football|volleyball|padel|tennis|count me in|should make it|i'?ll try|not sure)\b`)

	// change verbs
	reChangeVerbs = regexp.MustCompile(`\b(?:actually|change|update|move|shift|reschedule|from \d)\b`)

	// cancel verbs
	reCancelVerbs = regexp.MustCompile(`\b(?:remove|cancel|delete) (?:my )?(?:plan|intent|attendance)\b`)

	// query verbs
	reQueryVerbs = regexp.MustCompile(`\b(?:who'?s|what'?s (?:on|happening)|how many|any (?:plans|intents)|show me)\b`)

	// follow / unfollow — normalized text is lowercase; spot names are one or two words.
	reFollowSpot   = regexp.MustCompile(`\bfollow ([a-z][a-z ]+?)(?:\s+for|\s*$)`)
	reUnfollowSpot = regexp.MustCompile(`\b(?:unfollow|stop following) ([a-z][a-z ]+?)(?:\s|$)`)
	reForActivity  = regexp.MustCompile(`\bfor ([a-zA-Z]+(?:\s+[a-zA-Z]+)?)\b`)
	reOnWeekdays   = regexp.MustCompile(`\bon (?:the )?weekends?\b|\bon (monday|tuesday|wednesday|thursday|friday|saturday|sunday)s?\b`)

	// lift
	reLiftOffer = regexp.MustCompile(`\b(?:i can|i could|offering a?) (?:take|give|drive|lift|give a lift|offer a? lift)\b`)
	reLiftNeed  = regexp.MustCompile(`\b(?:need|looking for|can i get) a? ?(?:lift|ride|drive)\b`)
	reSeats     = regexp.MustCompile(`\b(\d+) (?:people|seats?|spaces?|passengers?)\b`)
	reFromArea  = regexp.MustCompile(`\bfrom ([a-z][a-z ]+?)(?:\s+to|\s*$)`)
)

// ─── arrival time extraction ─────────────────────────────────────────────────

// arrivalFromText derives an HH:MM arrival string from common English phrases.
// Returns "" when no recognizable time is found.
func arrivalFromText(text string) string {
	if m := reArrivalAt.FindStringSubmatch(text); m != nil {
		hour := 0
		minute := 0
		for _, ch := range m[1] {
			hour = hour*10 + int(ch-'0')
		}
		if m[2] != "" {
			for _, ch := range m[2] {
				minute = minute*10 + int(ch-'0')
			}
		}
		if m[3] == "pm" && hour < 12 {
			hour += 12
		}
		if m[3] == "am" && hour == 12 {
			hour = 0
		}
		// When no explicit am/pm is given and the hour is 1–9, infer PM if
		// afternoon/evening context words appear (e.g. "till sunset").
		if m[3] == "" && hour >= 1 && hour <= 9 && rePMContext.MatchString(text) {
			hour += 12
		}
		if hour <= 23 && minute <= 59 {
			return toHHMM(hour, minute)
		}
	}
	if reAfterWork.MatchString(text) {
		return "18:00"
	}
	if reAfterLunch.MatchString(text) {
		return "13:00"
	}
	if reNoon.MatchString(text) {
		return "12:00"
	}
	if reMorning.MatchString(text) {
		return "09:00"
	}
	if reAfternoon.MatchString(text) {
		return "14:00"
	}
	if reEvening.MatchString(text) {
		return "18:00"
	}
	return ""
}

func toHHMM(h, m int) string {
	return string([]byte{
		byte('0' + h/10),
		byte('0' + h%10),
		':',
		byte('0' + m/10),
		byte('0' + m%10),
	})
}

// ─── spot extraction ──────────────────────────────────────────────────────────

// reSpotLower matches a spot name (one or more lowercase words) after "at" or
// "to" in normalized (lower-cased) input. The trailing look-ahead stops before
// date/time words and common sentence-terminal positions.
var reSpotLower = regexp.MustCompile(`\b(?:at|to) ([a-z][a-z ]+?)(?:\s+(?:on|this|next|today|tomorrow|monday|tuesday|wednesday|thursday|friday|saturday|sunday|\d{4}-\d{2}-\d{2})|\s*$)`)

// spotFromText finds a place name following "at" or "to" in normalized text.
func spotFromText(text string) string {
	if m := reSpotLower.FindStringSubmatch(text); m != nil {
		return strings.TrimSpace(m[1])
	}
	return ""
}

// ─── shared helpers ───────────────────────────────────────────────────────────

func togdArgs(pairs ...any) map[string]any {
	m := make(map[string]any, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		m[pairs[i].(string)] = pairs[i+1]
	}
	return m
}

// ─── rule implementations ─────────────────────────────────────────────────────

// ruleTogdRecordIntent fires on phrases that express intent to attend a spot.
// It covers the five task example sentences:
//
//  1. "Kitesurfing at Lahinch Sunday around 3 till sunset" → yes, arrival 15:00
//  2. "Probably basketball after work"                      → likely, arrival 18:00
//  3. "I'll be around the beach most of Saturday"           → likely (wide window)
//  4. "Not sure yet, but likely after lunch"                → maybe, arrival 13:00
//     (note: "likely after lunch" — "not sure yet" wins the phrase match per §2.1)
//  5. "I cant make it this week"                           → handled by ruleTogdChangeIntent
func ruleTogdRecordIntent(text string, now time.Time) ([]convospec.ActionCall, bool) {
	// Avoid matching change/cancel/query/follow/lift phrases handled elsewhere.
	if reChangeVerbs.MatchString(text) || reCancelVerbs.MatchString(text) ||
		reQueryVerbs.MatchString(text) || reFollowSpot.MatchString(text) ||
		reUnfollowSpot.MatchString(text) || reLiftOffer.MatchString(text) ||
		reLiftNeed.MatchString(text) {
		return nil, false
	}
	likelihood, _ := classifyLikelihood(text)
	if likelihood == "no" || likelihood == "unlikely" {
		// Negative certainty for an intent statement → redirect to change_intent.
		return nil, false
	}

	// Must look like a presence/activity statement: either a known likelihood
	// phrase (count me in, should make it, …) or a known activity/presence verb.
	hasLikelihoodPhrase := likelihood != ""
	if !hasLikelihoodPhrase && !reRecordVerbs.MatchString(text) {
		return nil, false
	}

	if likelihood == "" {
		// Bare activity statement ("kitesurfing at Lahinch Sunday") → yes.
		likelihood = "yes"
	}

	args := map[string]any{
		"likelihood": likelihood,
	}

	// Extract spot.
	if spot := spotFromText(text); spot != "" {
		args["spot"] = spot
	}

	// Extract date using the shared date extractor.
	_, date, _ := convodates.ExtractDateTime(text, now)
	if date != "" {
		args["date"] = date
	}

	// Extract arrival time.
	if arrival := arrivalFromText(text); arrival != "" {
		args["arrival"] = arrival
	}

	// Extract activities: look for known sport/activity words in the text.
	if activities := activitiesFromText(text); len(activities) > 0 {
		args["activities"] = activities
	}

	// We need at least a date or spot to be actionable.
	if _, hasSpot := args["spot"]; !hasSpot {
		return nil, false
	}
	if _, hasDate := args["date"]; !hasDate {
		return nil, false
	}

	return []convospec.ActionCall{{ActionID: "togethered.record_intent", Args: args}}, true
}

// knownActivities maps lowercase activity keywords found in user text.
var knownActivities = []string{
	"kitesurfing", "kitesurf", "surfing", "surf",
	"swimming", "swim",
	"basketball",
	"football", "soccer",
	"volleyball",
	"tennis", "padel",
	"running", "jogging",
	"cycling",
	"hiking",
}

func activitiesFromText(text string) []string {
	var found []string
	for _, act := range knownActivities {
		if strings.Contains(text, act) {
			// Normalize variants.
			canonical := act
			switch act {
			case "kitesurf":
				canonical = "kitesurfing"
			case "surf":
				if strings.Contains(text, "kitesurfing") || strings.Contains(text, "kitesurf") {
					continue // already captured as kitesurfing
				}
				canonical = "surfing"
			case "swim":
				canonical = "swimming"
			case "jogging":
				canonical = "running"
			case "soccer":
				canonical = "football"
			}
			// Dedup.
			duplicate := false
			for _, f := range found {
				if f == canonical {
					duplicate = true
					break
				}
			}
			if !duplicate {
				found = append(found, canonical)
			}
		}
	}
	return found
}

// ruleTogdChangeIntent fires on change/update/correction phrases.
func ruleTogdChangeIntent(text string, now time.Time) ([]convospec.ActionCall, bool) {
	// "I cant make it" family (apostrophes are elided by normalization) → soft cancel (likelihood=no).
	cantMakeIt := strings.Contains(text, "cant make it") ||
		strings.Contains(text, "cannot make it") ||
		strings.Contains(text, "not this time") ||
		strings.Contains(text, "im out") ||
		strings.Contains(text, "i am out")
	isChange := reChangeVerbs.MatchString(text)

	if !cantMakeIt && !isChange {
		return nil, false
	}

	args := map[string]any{}

	if cantMakeIt {
		args["likelihood"] = "no"
	} else {
		// Pick up new likelihood if present.
		if lh, _ := classifyLikelihood(text); lh != "" {
			args["likelihood"] = lh
		}
		// Pick up new arrival time.
		if arrival := arrivalFromText(text); arrival != "" {
			args["arrival"] = arrival
		}
	}

	// Extract spot and date.
	if spot := spotFromText(text); spot != "" {
		args["spot"] = spot
	}
	_, date, _ := convodates.ExtractDateTime(text, now)
	if date != "" {
		args["date"] = date
	}

	// Need at least one field to change and a locator.
	_, hasSpot := args["spot"]
	_, hasDate := args["date"]
	hasField := len(args) > 2 || (len(args) == 1 && (hasSpot || hasDate))
	if !hasSpot || !hasDate || !hasField {
		return nil, false
	}

	return []convospec.ActionCall{{ActionID: "togethered.change_intent", Args: args}}, true
}

// ruleTogdCancelIntent fires on explicit remove/cancel/delete-plan phrases.
func ruleTogdCancelIntent(text string, now time.Time) ([]convospec.ActionCall, bool) {
	if !reCancelVerbs.MatchString(text) {
		return nil, false
	}
	args := map[string]any{}
	if spot := spotFromText(text); spot != "" {
		args["spot"] = spot
	}
	_, date, _ := convodates.ExtractDateTime(text, now)
	if date != "" {
		args["date"] = date
	}
	if _, ok := args["spot"]; !ok {
		return nil, false
	}
	if _, ok := args["date"]; !ok {
		return nil, false
	}
	return []convospec.ActionCall{{ActionID: "togethered.cancel_intent", Args: args}}, true
}

// ruleTogdQuerySpotDay fires on "who's at / what's on / how many" queries.
func ruleTogdQuerySpotDay(text string, now time.Time) ([]convospec.ActionCall, bool) {
	if !reQueryVerbs.MatchString(text) {
		return nil, false
	}
	args := map[string]any{}
	if spot := spotFromText(text); spot != "" {
		args["spot"] = spot
	}
	_, date, _ := convodates.ExtractDateTime(text, now)
	if date != "" {
		args["date"] = date
	}
	if _, ok := args["spot"]; !ok {
		return nil, false
	}
	if _, ok := args["date"]; !ok {
		return nil, false
	}
	return []convospec.ActionCall{{ActionID: "togethered.query_spot_day", Args: args}}, true
}

// ruleTogdFollow fires on "follow <spot> [for <activity>] [on weekends]".
func ruleTogdFollow(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	if reUnfollowSpot.MatchString(text) {
		return nil, false // handled by ruleTogdUnfollow
	}
	m := reFollowSpot.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	target := strings.TrimSpace(m[1])
	args := togdArgs("kind", "spot", "target", target)

	if a := reForActivity.FindStringSubmatch(text); a != nil {
		args["activities"] = []string{strings.TrimSpace(a[1])}
	}
	if reOnWeekdays.MatchString(text) {
		if strings.Contains(text, "weekend") {
			args["weekdays"] = []string{"saturday", "sunday"}
		} else if wd := reOnWeekdays.FindStringSubmatch(text); wd != nil && wd[1] != "" {
			args["weekdays"] = []string{wd[1]}
		}
	}
	return []convospec.ActionCall{{ActionID: "togethered.follow", Args: args}}, true
}

// ruleTogdUnfollow fires on "unfollow / stop following <spot>".
func ruleTogdUnfollow(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	m := reUnfollowSpot.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	target := strings.TrimSpace(m[1])
	return []convospec.ActionCall{{ActionID: "togethered.unfollow", Args: togdArgs("kind", "spot", "target", target)}}, true
}

// ruleTogdSetLift fires on lift-offer and lift-need phrases.
func ruleTogdSetLift(text string, now time.Time) ([]convospec.ActionCall, bool) {
	var liftKind string
	if reLiftOffer.MatchString(text) {
		liftKind = "offer"
	} else if reLiftNeed.MatchString(text) {
		liftKind = "need"
	} else {
		return nil, false
	}

	args := map[string]any{"lift": liftKind}

	if spot := spotFromText(text); spot != "" {
		args["spot"] = spot
	}
	_, date, _ := convodates.ExtractDateTime(text, now)
	if date != "" {
		args["date"] = date
	}

	if m := reSeats.FindStringSubmatch(text); m != nil {
		n := 0
		for _, ch := range m[1] {
			n = n*10 + int(ch-'0')
		}
		args["seats"] = n
	}
	if m := reFromArea.FindStringSubmatch(text); m != nil {
		args["area"] = strings.TrimSpace(m[1])
	}

	if _, ok := args["spot"]; !ok {
		return nil, false
	}
	if _, ok := args["date"]; !ok {
		return nil, false
	}

	return []convospec.ActionCall{{ActionID: "togethered.set_lift", Args: args}}, true
}

// reJoinRegular fires on "i'?m a regular at <spot>" and similar join phrases.
var reJoinRegular = regexp.MustCompile(`\b(?:i'?m a regular (?:at|of)|add me to the regulars (?:for|at)|make me a regular (?:at|of)) ([a-z][a-z ]+?)(?:\s|$)`)

// ruleTogdJoinRegular fires on "i'?m a regular at <spot>" / "add me to the regulars for <spot>".
func ruleTogdJoinRegular(text string, _ time.Time) ([]convospec.ActionCall, bool) {
	m := reJoinRegular.FindStringSubmatch(text)
	if m == nil {
		return nil, false
	}
	spot := strings.TrimSpace(m[1])
	args := togdArgs("spot", spot)
	if lk, matched := classifyLikelihood(text); matched != "" && lk != "" && lk != "no" {
		args["likelihood"] = lk
	}
	return []convospec.ActionCall{{ActionID: "togethered.join_regular", Args: args}}, true
}
