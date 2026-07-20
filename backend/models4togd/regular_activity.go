package models4togd

import (
	"fmt"
	"time"

	"github.com/strongo/validation"
)

// Regular Activities (REC family) — the domain read-model and membership rules.
//
// A Regular Activity IS a Calendarius recurring happening (kind "activity") that
// lives in the spot's own space, with a ToGethered overlay carried on the
// happening's Ext["togethered"] seam (recurring-activities.md §2). This module
// MUST NOT import calendarius/backend: the happening + overlay are created,
// read, updated and cancelled through the facade4togd.RegularScheduleStore port,
// and occurrences are expanded through the facade4togd.OccurrenceExpander port.
// The types here are the extension-owned, primitive shapes those ports move —
// they are NOT the Calendarius DBOs.

// NotifyHorizonHoursDefault is the default T-48h notify horizon for occurrence
// materialisation (recurring-activities.md overlay: notifyHorizonHours: 48).
const NotifyHorizonHoursDefault = 48

// RegularMember is one member's overlay state on a Regular Activity.
//
// A member has a default likelihood (used to seed provisional intents on each
// occurrence) and an optional pause. §2.1: DefaultLikelihood may not exceed
// likely — a pattern can promise, at most, "most likely", never a firm "yes".
type RegularMember struct {
	// DefaultLikelihood seeds each occurrence's provisional intent for this
	// member. Clamped to at most likely (never yes) by ClampDefaultLikelihood.
	DefaultLikelihood Likelihood `json:"defaultLikelihood" firestore:"defaultLikelihood"`
	// PausedUntil, when non-empty (yyyy-mm-dd), suppresses provisional-intent
	// generation for this member for occurrences strictly before that date
	// (REC-050). Empty means active.
	PausedUntil string `json:"pausedUntil,omitempty" firestore:"pausedUntil,omitempty"`
	// VisibilityDefault optionally sets the visibility for this member's
	// provisional intents (circle|spot-followers|public; empty = default).
	VisibilityDefault string `json:"visibilityDefault,omitempty" firestore:"visibilityDefault,omitempty"`
}

// ClampDefaultLikelihood returns lk unless it exceeds likely, in which case it
// returns likely. Empty maps to likely (the REC-010 default "creator becomes
// first member at likely"). §2.1: defaultLikelihood may not exceed likely.
func ClampDefaultLikelihood(lk Likelihood) Likelihood {
	switch lk {
	case "", LikelihoodYes:
		return LikelihoodLikely
	case LikelihoodNo, LikelihoodUnlikely, LikelihoodMaybe, LikelihoodLikely:
		return lk
	default:
		// Unknown value: fall back to the safe default rather than propagate.
		return LikelihoodLikely
	}
}

// IsActiveOn reports whether the member is active (not paused) for an occurrence
// on the given date (yyyy-mm-dd in the spot's timezone). A paused member is
// active again on or after PausedUntil.
func (v RegularMember) IsActiveOn(date string) bool {
	if v.PausedUntil == "" {
		return true
	}
	return date >= v.PausedUntil // lexicographic == chronological for yyyy-mm-dd
}

// Validate validates one member's overlay state.
func (v RegularMember) Validate() error {
	switch v.DefaultLikelihood {
	case LikelihoodNo, LikelihoodUnlikely, LikelihoodMaybe, LikelihoodLikely:
		// OK — note: LikelihoodYes is deliberately rejected (§2.1 ceiling).
	case LikelihoodYes:
		return validation.NewErrBadRecordFieldValue("defaultLikelihood", "may not exceed likely")
	case "":
		return validation.NewErrRecordIsMissingRequiredField("defaultLikelihood")
	default:
		return validation.NewErrBadRecordFieldValue("defaultLikelihood", v.DefaultLikelihood)
	}
	if v.PausedUntil != "" {
		if _, err := time.Parse(time.DateOnly, v.PausedUntil); err != nil {
			return validation.NewErrBadRecordFieldValue("pausedUntil", err.Error())
		}
	}
	switch v.VisibilityDefault {
	case "", "circle", "spot-followers", "public":
		// OK
	default:
		return validation.NewErrBadRecordFieldValue("visibilityDefault", "must be one of: circle, spot-followers, public")
	}
	return nil
}

// RegularOverlay is the ToGethered overlay carried on the recurring happening's
// Ext["togethered"] seam (recurring-activities.md §2):
//
//	Ext["togethered"] = { spotID, activities[],
//	  members: { userID: { defaultLikelihood, pausedUntil?, visibilityDefault? } },
//	  notifyHorizonHours: 48 }
//
// The integration adapter (RegularScheduleStore) marshals this to/from the happening's
// Ext raw-JSON overlay; this module never touches Calendarius DBOs directly.
type RegularOverlay struct {
	SpotID     string                   `json:"spotID" firestore:"spotID"`
	Activities []string                 `json:"activities,omitempty" firestore:"activities,omitempty"`
	Members    map[string]RegularMember `json:"members,omitempty" firestore:"members,omitempty"`
	// NotifyHorizonHours is the occurrence-materialisation horizon; 0 means the
	// default (NotifyHorizonHoursDefault).
	NotifyHorizonHours int `json:"notifyHorizonHours,omitempty" firestore:"notifyHorizonHours,omitempty"`

	// RegularsInSubcollection is the storage-mode flag. While false, regulars
	// live inline in Members above (the common small-activity case). When an
	// activity grows past RegularMembersEmbeddedMax, the integration adapter spills them
	// to the happening's regularMembers subcollection, sets this flag, and leaves
	// Members empty inline. Readers hydrate Members from the subcollection when
	// this is true, so the engine always sees a populated map either way.
	RegularsInSubcollection bool `json:"regularsInSubcollection,omitempty" firestore:"regularsInSubcollection,omitempty"`

	// MembersCount is the cached number of regulars across both storage modes —
	// used for the embedded/subcollection threshold decision and to show a count
	// without loading every member.
	MembersCount int `json:"membersCount,omitempty" firestore:"membersCount,omitempty"`
}

// RegularMembersEmbeddedMax is the maximum number of regulars stored inline in a
// happening's overlay Members map before they overflow to the regularMembers
// subcollection (RegularsInSubcollection). Kept well under the Firestore 1MB
// document limit; regular activities are expected to stay far below it, so the
// overflow is a rarely-triggered safety valve.
const RegularMembersEmbeddedMax = 500

// EffectiveNotifyHorizonHours returns NotifyHorizonHours or the default when 0.
func (v RegularOverlay) EffectiveNotifyHorizonHours() int {
	if v.NotifyHorizonHours <= 0 {
		return NotifyHorizonHoursDefault
	}
	return v.NotifyHorizonHours
}

// Validate validates the overlay.
func (v RegularOverlay) Validate() error {
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	for i, a := range v.Activities {
		if a == "" {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("activities[%d]", i), "is empty")
		}
	}
	for userID, m := range v.Members {
		if userID == "" {
			return validation.NewErrBadRecordFieldValue("members", "has empty userID key")
		}
		if err := m.Validate(); err != nil {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("members[%s]", userID), err.Error())
		}
	}
	if v.NotifyHorizonHours < 0 {
		return validation.NewErrBadRecordFieldValue("notifyHorizonHours", "must be >= 0")
	}
	return nil
}

// WithMember returns a copy of the overlay with the given member added or
// replaced (join, REC-020). The default likelihood is clamped (§2.1).
func (v RegularOverlay) WithMember(userID string, m RegularMember) RegularOverlay {
	m.DefaultLikelihood = ClampDefaultLikelihood(m.DefaultLikelihood)
	members := make(map[string]RegularMember, len(v.Members)+1)
	for k, existing := range v.Members {
		members[k] = existing
	}
	members[userID] = m
	v.Members = members
	return v
}

// WithoutMember returns a copy of the overlay with the given member removed
// (leave, REC-020). Removing an absent member is a no-op.
func (v RegularOverlay) WithoutMember(userID string) RegularOverlay {
	if _, ok := v.Members[userID]; !ok {
		return v
	}
	members := make(map[string]RegularMember, len(v.Members))
	for k, existing := range v.Members {
		if k != userID {
			members[k] = existing
		}
	}
	v.Members = members
	return v
}

// ActiveMembersOn returns the userIDs of members active (not paused) for an
// occurrence on the given date, in no particular order.
func (v RegularOverlay) ActiveMembersOn(date string) []string {
	var out []string
	for userID, m := range v.Members {
		if m.IsActiveOn(date) {
			out = append(out, userID)
		}
	}
	return out
}

// RegularWeeklySlot is one extension-owned weekly slot: a weekday + wall-clock
// arrival (and optional departure) local to the spot's IANA timezone. It is the
// primitive the RegularScheduleStore translates into a Calendarius weekly slot
// (RepeatPeriodWeekly + 2-char weekday codes). "When conditions suit" activities
// have NO slots — occurrences exist only when a member posts (REC-010 MVP-lite).
type RegularWeeklySlot struct {
	// Weekday is a lowercase English weekday: monday..sunday. The integration adapter
	// maps it to the Calendarius 2-char code (mo/tu/we/th/fr/sa/su).
	Weekday string `json:"weekday" firestore:"weekday"`
	// Start is a "HH:MM" wall-clock arrival time in the spot's IANA timezone.
	Start string `json:"start" firestore:"start"`
	// End is an optional "HH:MM" wall-clock departure time; empty = open-ended.
	End string `json:"end,omitempty" firestore:"end,omitempty"`
}

// weekdayNames is the set of lowercase weekday names accepted in a slot.
var weekdayNames = map[string]bool{
	"monday": true, "tuesday": true, "wednesday": true, "thursday": true,
	"friday": true, "saturday": true, "sunday": true,
}

// Validate validates one weekly slot.
func (v RegularWeeklySlot) Validate() error {
	if !weekdayNames[v.Weekday] {
		return validation.NewErrBadRecordFieldValue("weekday", "must be a lowercase english weekday name")
	}
	if v.Start == "" {
		return validation.NewErrRecordIsMissingRequiredField("start")
	}
	if _, err := time.Parse("15:04", v.Start); err != nil {
		return validation.NewErrBadRecordFieldValue("start", err.Error())
	}
	if v.End != "" {
		if _, err := time.Parse("15:04", v.End); err != nil {
			return validation.NewErrBadRecordFieldValue("end", err.Error())
		}
	}
	return nil
}

// RegularActivity is the extension's read-model view of a regular activity: the
// happening reference (id + spot space), whether it is active, its slots (empty
// = "when conditions suit"), and the ToGethered overlay. The facade builds this
// from the RegularScheduleStore's returned primitives; it is never persisted as
// a record by this module (the happening + overlay ARE the storage).
type RegularActivity struct {
	// HappeningID is the recurring happening's ID inside the spot space.
	HappeningID string `json:"happeningID"`
	// SpotID is the spot the activity belongs to (== Overlay.SpotID).
	SpotID string `json:"spotID"`
	// Active reports whether the happening status is "active" (not canceled).
	Active bool `json:"active"`
	// TzHint is the spot's IANA timezone the slots are wall-clock local to.
	TzHint string `json:"tzHint,omitempty"`
	// Slots are the weekly slots (empty = "when conditions suit").
	Slots   []RegularWeeklySlot `json:"slots,omitempty"`
	Overlay RegularOverlay      `json:"overlay"`
}

// OccurrenceRef builds the "{happeningID}@{date}" ref stamped on a provisional
// intent (IntentBase.OccurrenceRef) and used as the idempotency subject.
func OccurrenceRef(happeningID, date string) string {
	return happeningID + "@" + date
}

// OccurrenceInfo is the extension-owned view of one materialised occurrence,
// returned by the facade4togd.OccurrenceExpander port. It mirrors the small
// calendarius.OccurrenceInfo shape while this core package remains independent: the integration adapter maps the
// Calendarius type into this one.
//
// Date is the occurrence date (yyyy-mm-dd) in the spot's timezone — the spot-day
// materialisation key. Start/End are the resolved wall-clock instants (DST gaps
// already normalised by the recurrence engine).
type OccurrenceInfo struct {
	HappeningID string    `json:"happeningID"`
	Date        string    `json:"date"`
	Start       time.Time `json:"start"`
	End         time.Time `json:"end,omitempty"`
}

// Member returns the member overlay for a user and whether they are a member.
func (v RegularActivity) Member(userID string) (RegularMember, bool) {
	m, ok := v.Overlay.Members[userID]
	return m, ok
}
