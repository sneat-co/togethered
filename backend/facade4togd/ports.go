// Package facade4togd holds ToGethered's application commands — the ONLY
// writers of ToGethered records (conversation-model architecture layer 2).
//
// The package follows standards/extension-backend-architecture.md: it is
// dalgo-only, and every platform capability it needs is expressed as a port
// (a small interface below) satisfied by an adapter in the host composition
// root (sneat-go/pkg/modules/togethered).
package facade4togd

import (
	"context"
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

// UserBriefProvider resolves a user's brief. The real adapter (in sneat-go)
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
// sneat-go) owns the dbo4linkage embedding on a host-side projection; tests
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

// NOTE(calendarius): regular activities and venue opening hours are
// Calendarius happenings inside the spot space
// (backstage/docs/design/togethered-conversation-model/recurring-activities.md).
// They are NOT part of this extraction; when the regular-activity facade
// lands it will talk to Calendarius through a future port here (a
// HappeningCreator-style interface, mirroring eventius), never by importing
// calendarius/backend.
