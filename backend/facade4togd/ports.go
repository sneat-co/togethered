// Package facade4togd holds ToGethered's application commands — the ONLY
// writers of ToGethered records (conversation-model architecture layer 2).
//
// The package follows standards/extension-backend-architecture.md: every
// platform capability it needs is expressed as a port. Concrete adapters live
// in this implementation repo's integration4togd package; sneat-go only binds
// the remaining executable-host callbacks.
package facade4togd

import (
	"context"
	"time"

	"github.com/sneat-co/togethered/backend/models4togd"
)

// UserBrief is the minimal user info ToGethered needs from the platform's
// user records: a display title for spot-day intents and the user's timezone
// as an arrival-time fallback.
type UserBrief struct {
	// FullName is the user's display name (used as SpotDayIntent.UserTitle).
	FullName string
	// IanaTimezone is the user's IANA timezone name; empty when unknown.
	IanaTimezone string
}

// UserBriefProvider resolves a user's brief. The real adapter (in integration4togd)
// reads dbo4userus; tests inject a fake. It returns an error when the user
// does not exist.
type UserBriefProvider interface {
	GetUserBrief(ctx context.Context, userID string) (UserBrief, error)
}

// CoAttendeeEdge describes one co-presence pair decided by
// Facade.EvaluateCoPresence: both intents are ≥ likely and their
// flex-adjusted time windows overlap on the same spot-day.
//
// The edge is SYMMETRIC by contract: one WriteCoAttendeeEdge call covers both
// directions (userID ↔ OtherUserID). The spot-day is referenced by
// (SpotID, Date); host-side the linkage ref is space-qualified as
// @spot~{SpotID} (the spot's own space).
type CoAttendeeEdge struct {
	SpotID string
	// Date is the spot-day date (yyyy-mm-dd).
	Date string
	// IntentID/UserID identify the triggering intent and its author.
	IntentID string
	UserID   string
	// OtherIntentID/OtherUserID identify the matched co-attendee.
	OtherIntentID string
	OtherUserID   string
}

// EdgeWriter records co-attendee relationship-graph edges. The DOMAIN RULE
// (both ≥ likely + flex-window overlap, symmetric co-attendee) lives in this
// package; only the write mechanics cross this port. The real adapter (in
// integration4togd) owns the dbo4linkage embedding on an integration projection; tests
// inject a fake.
//
// Both methods are idempotent: re-writing an existing edge and removing
// absent edges are no-ops.
type EdgeWriter interface {
	// WriteCoAttendeeEdge records one symmetric co-attendee edge.
	WriteCoAttendeeEdge(ctx context.Context, edge CoAttendeeEdge) error
	// RemoveCoAttendeeEdges removes ALL co-attendee edges of the given intent
	// (called when likelihood drops below likely, the window diverges, or the
	// intent is deleted).
	RemoveCoAttendeeEdges(ctx context.Context, spotID, intentID string) error
}

// SpotSpaceEnsurer creates (if absent) the SpaceTypeSpot space that
// spot-scoped ToGethered records live under, and returns its space ID.
// The extension derives the same ID per the documented convention
// (models4togd.SpotSpaceID: "spot~{spotID}") but treats the returned value as
// the authoritative, opaque ID. The call is idempotent.
type SpotSpaceEnsurer interface {
	EnsureSpotSpace(ctx context.Context, spotID string) (spaceID string, err error)
}

// IntentScheduler enqueues delayed intent processing. Queue mechanics
// (delayed-func registration, task queues) are host wiring; the decision
// logic that eventually runs lives in delayed4togd.ProcessIntentCreated.
type IntentScheduler interface {
	// ScheduleIntentCreated is called when a new intent is created.
	ScheduleIntentCreated(ctx context.Context, spotID, intentID string) error
	// ScheduleIntentChanged is called when an existing intent changed
	// MATERIALLY (delayed4togd.IsMaterialChange decides materiality).
	ScheduleIntentChanged(ctx context.Context, spotID, intentID string) error
}

// ---- Regular activities (REC family) ----
//
// A Regular Activity IS a Calendarius recurring happening (kind "activity") in
// the spot's own space, with a ToGethered overlay on the happening's
// Ext["togethered"] seam (recurring-activities.md §2). This module MUST NOT
// import calendarius/backend — everything Calendarius crosses these two ports.
// The port types are extension-owned primitives (models4togd.Regular*), never
// Calendarius DBOs; the integration adapter translates.

// RegularActivitySpec is the extension-owned request to create a recurring
// happening + overlay in the spot space. The integration adapter builds a Calendarius
// recurring HappeningDbo (HappeningType "recurring", HappeningKind "activity")
// from it: one weekly slot per Weekly entry (RepeatPeriodWeekly + the 2-char
// weekday code derived from RegularWeeklySlot.Weekday; Start/End as wall-clock
// slot times), the happening's timezone set to TzHint, and the marshalled
// Overlay stored on Ext["togethered"]. An empty Weekly slice creates a
// slot-less "when conditions suit" activity (REC-010 MVP-lite).
type RegularActivitySpec struct {
	// SpotID is the spot the activity belongs to; the happening is created in
	// that spot's space (host derives the SpaceID via SpotSpaceEnsurer).
	SpotID string
	// Title is the happening title (e.g. "Thursday basketball").
	Title string
	// Activities are the ToGethered activities the pattern covers.
	Activities []string
	// Weekly are the weekly slots (empty = "when conditions suit").
	Weekly []models4togd.RegularWeeklySlot
	// TzHint is the spot's IANA timezone; the happening adopts it (slot times
	// are wall-clock local to it). Empty → host defaults to UTC.
	TzHint string
	// Overlay is the initial ToGethered overlay (spotID, activities, members,
	// notifyHorizonHours) to marshal onto Ext["togethered"].
	Overlay models4togd.RegularOverlay
}

// RegularOccurrenceAdjustment is an extension-owned per-occurrence change
// (REC-060). Exactly one of CancelDate / Modify is meaningful:
//   - CancelDate set → the host records a Calendarius SlotAdjustment.Cancellation
//     for that date on the happening (occurrence suppressed).
//   - Modify set → the host records a Calendarius SlotAdjustment.Adjustment
//     moving that date's slot to the new wall-clock time.
type RegularOccurrenceAdjustment struct {
	// SpotID is the spot whose space holds the happening (adjustment recorded
	// under spaces/spot~{SpotID}/...).
	SpotID      string
	HappeningID string
	// Date is the occurrence date (yyyy-mm-dd) the adjustment targets.
	Date string
	// CancelDate, when true, cancels the occurrence on Date.
	CancelDate bool
	// Modify, when non-nil, moves the occurrence to a new wall-clock time.
	Modify *models4togd.RegularWeeklySlot
}

// RegularScheduleStore creates, reads, updates and cancels the recurring
// happening + ToGethered overlay in the spot space, and records per-occurrence
// adjustments. It is the ONLY seam between this module and Calendarius.
//
// INTEGRATION-ADAPTER OBLIGATIONS (sneat-go wave — build precisely to these):
//   - Create: build a recurring HappeningDbo (type "recurring", kind "activity")
//     in spaces/spot~{SpotID}/ext/calendarius/happenings/{id}; one weekly slot
//     per spec.Weekly entry (map weekday name → 2-char code, Start/End as slot
//     "HH:MM"); set the happening timezone to spec.TzHint; marshal spec.Overlay
//     to Ext["togethered"]; status "active". Return the new happeningID.
//   - Read: load the happening, unmarshal Ext["togethered"] into a
//     RegularOverlay, and project the slots back into []RegularWeeklySlot and
//     the tz into TzHint; Active = status == "active". Return record.ErrRecordNotFound
//     semantics via a not-found error when absent.
//   - UpdateOverlay: rewrite ONLY the Ext["togethered"] overlay (membership,
//     defaults, pauses) — never touch slots. Idempotent last-write-wins.
//   - EditPattern: replace the weekly slots (and tz) of the happening; leave the
//     overlay untouched. Slot IDs SHOULD be stable across edits so existing
//     adjustments keep matching where the weekday is unchanged.
//   - Adjust: record a SlotAdjustment (cancel or modify) for one date.
//   - Cancel: set the happening status to "canceled" (recurring-activities.md
//     §4). The happening record is kept (ESC-010 upgrade hook).
//
// All methods are idempotent (create is the exception: callers guard creation).
type RegularScheduleStore interface {
	// CreateRegular creates the recurring happening + overlay; returns its ID.
	CreateRegular(ctx context.Context, spec RegularActivitySpec) (happeningID string, err error)
	// ReadRegular reads the activity's current happening + overlay projection.
	ReadRegular(ctx context.Context, spotID, happeningID string) (models4togd.RegularActivity, error)
	// UpdateOverlay rewrites ONLY the overlay (members/defaults/pauses).
	UpdateOverlay(ctx context.Context, spotID, happeningID string, overlay models4togd.RegularOverlay) error
	// EditPattern replaces the weekly slots (and TzHint) of the happening.
	EditPattern(ctx context.Context, spotID, happeningID string, weekly []models4togd.RegularWeeklySlot, tzHint string) error
	// AdjustOccurrence records a per-date cancel/modify adjustment.
	AdjustOccurrence(ctx context.Context, spotID string, adj RegularOccurrenceAdjustment) error
	// CancelRegular sets the happening status to "canceled".
	CancelRegular(ctx context.Context, spotID, happeningID string) error
	// ListActiveRegulars returns every active recurring activity across all spot
	// spaces (the horizon sweep's input). The host implements the cross-space
	// query (collection-group on kind == "activity" && status == "active").
	ListActiveRegulars(ctx context.Context) ([]models4togd.RegularActivity, error)
}

// OccurrenceExpander expands a recurring activity's occurrences in a half-open
// window [from, to) using WALL-CLOCK times in the spot's IANA timezone. The host
// adapter wires calendarius.Occurrences(slots, adj, from, to, loc) — this module
// does NOT re-implement recurrence math (recurring-activities.md §4: "DST,
// weekday math, adjustments … written once, in the module whose job they are").
//
// INTEGRATION-ADAPTER OBLIGATIONS: load the happening's slots + adjustments, load the
// IANA location from the happening timezone (time.LoadLocation; UTC when empty),
// call calendarius.Occurrences, and map each calendarius.OccurrenceInfo into a
// models4togd.OccurrenceInfo (Date = Start.Format(time.DateOnly) in that loc;
// Start/End preserved as the resolved instants — DST gaps already normalised by
// Occurrences). Slot-less activities yield no occurrences.
type OccurrenceExpander interface {
	Occurrences(ctx context.Context, spotID, happeningID string, from, to time.Time) ([]models4togd.OccurrenceInfo, error)
}
