package delayed4togd

// card_update.go — card update scheduling and throttling logic (SYS-CARD-030).
//
// This file defines:
//   - DirtyReason: enumerated reasons a card needs re-rendering.
//   - ShouldEditNow: throttle predicate — ≤1 edit/30s, immediate for count changes.
//   - CardMessenger port: the delivery boundary (host implements, domain decides).
//   - ErrMessageGone / ErrEditRejected: typed errors for the STALE→repost path.

import (
	"context"
	"errors"
	"time"

	"github.com/sneat-co/togethered/backend/models4togd"
)

// DirtyReason is the reason a card was marked dirty.
type DirtyReason string

const (
	// ReasonIntentCreated covers a new intent being added to the spot-day.
	// Count-changing → immediate edit.
	ReasonIntentCreated DirtyReason = "intent_created"
	// ReasonIntentCancelled covers likelihood dropping to no/unlikely.
	// Count-changing → immediate edit.
	ReasonIntentCancelled DirtyReason = "intent_cancelled"
	// ReasonIntentChanged covers non-count changes (time, activities, note).
	ReasonIntentChanged DirtyReason = "intent_changed"
	// ReasonVisibilityChanged covers visibility setting changes (§3.1 of
	// scenario-catalogue.md: visibility change triggers card re-render even
	// though it is not "material" for re-notification per SYS-NTF-030).
	ReasonVisibilityChanged DirtyReason = "visibility_changed"
	// ReasonLiftChanged covers ride available/needed signal changes.
	// Count-changing → immediate edit.
	ReasonLiftChanged DirtyReason = "lift_changed"
	// ReasonMerge covers account merge (SYS-ID-030) re-renders.
	// Not count-changing; coalesced.
	ReasonMerge DirtyReason = "merge"
)

// isCountChanging reports whether the reason directly changes the attendance
// count visible on the card. Count-changing updates bypass the 30s throttle
// and are delivered immediately (SYS-CARD-030).
func isCountChanging(reason DirtyReason) bool {
	switch reason {
	case ReasonIntentCreated, ReasonIntentCancelled, ReasonLiftChanged:
		return true
	default:
		return false
	}
}

// ThrottleWindow is the minimum interval between consecutive card edits
// (SYS-CARD-030: ≤1 edit/30s/card).
const ThrottleWindow = 30 * time.Second

// ShouldEditNow returns true if the card should be updated immediately.
//
// Rules (SYS-CARD-030):
//   - If the reason is count-changing → always immediate.
//   - Otherwise, the card may be updated only if at least ThrottleWindow has
//     elapsed since the last edit (coalescing non-count updates).
//   - Archived cards are never edited.
func ShouldEditNow(card *models4togd.SpotDayCardDbo, now time.Time, reason DirtyReason) bool {
	if models4togd.IsArchived(card) {
		return false
	}
	if isCountChanging(reason) {
		return true
	}
	if card.LastEditAt.IsZero() {
		return true
	}
	return now.Sub(card.LastEditAt) >= ThrottleWindow
}

// ErrMessageGone is returned by CardMessenger.EditCard when the referenced
// message no longer exists (deleted by admins, migrated group, etc.).
// The state machine should transition to STALE and repost.
var ErrMessageGone = errors.New("card message is gone")

// ErrEditRejected is returned by CardMessenger.EditCard when the platform
// refuses the edit (message too old, no permission, etc.).
// The state machine should transition to STALE and repost.
var ErrEditRejected = errors.New("card edit rejected by platform")

// CardMessenger is the port through which the domain delivers card content to
// a messaging platform. The host provides the adapter; this package never
// imports bots-fw or bots-fw-telegram.
//
// Both methods are idempotent from the domain's perspective: the domain tracks
// state in SpotDayCardDbo and retries on transient failure.
type CardMessenger interface {
	// PostCard posts a new card message and returns an opaque messageRef
	// string (the host encodes the platform message ID). The host writes
	// the card into the bound group chat. Returns an error on failure.
	PostCard(ctx context.Context, binding *models4togd.GroupBindingDbo, content models4togd.CardContent) (messageRef string, err error)

	// EditCard edits the existing card identified by messageRef. Returns:
	//   - nil on success.
	//   - ErrMessageGone when the message has been deleted.
	//   - ErrEditRejected when the platform refuses the edit.
	//   - Any other error for transient failures (caller retries).
	EditCard(ctx context.Context, binding *models4togd.GroupBindingDbo, messageRef string, content models4togd.CardContent) error
}
