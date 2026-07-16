package models4togd

// card_state_machine.go — pure state-machine transitions for SpotDayCard.
//
// All functions are pure (no DB, no time.Now()) and are tested exhaustively in
// card_state_machine_test.go. The state machine mirrors §3.3 exactly:
//
//	NONE ──/date or first intent──▶ LIVE
//	LIVE ──domain change──▶ DIRTY ──throttle ok──▶ LIVE
//	DIRTY ──edit fails──▶ STALE ──repost──▶ LIVE
//	LIVE ──date passes──▶ ARCHIVED
//
// ARCHIVED is terminal: no further transitions are permitted.

import (
	"fmt"
	"time"
)

// CardTransitionError is returned when a state transition is not allowed.
type CardTransitionError struct {
	From SpotDayCardState
	To   SpotDayCardState
}

func (e *CardTransitionError) Error() string {
	return fmt.Sprintf("card state transition %q → %q is not allowed", e.From, e.To)
}

// TransitionToLive applies the LIVE transition: a card was successfully
// posted or re-posted. It sets the new message ref, rendered version,
// last-edit time, and state.
//
//	NONE → LIVE (first post)
//	DIRTY → LIVE (throttled edit succeeded)
//	STALE → LIVE (repost succeeded, new msgRef)
func TransitionToLive(card *SpotDayCardDbo, msgRef, renderedVersion string, now time.Time) error {
	switch card.State {
	case "", CardStateDirty, CardStateStale: // "" = NONE (not yet created)
		card.State = CardStateLive
		card.MessageRef = msgRef
		card.RenderedVersion = renderedVersion
		card.LastEditAt = now
		return nil
	case CardStateLive:
		// Re-render of a live card (e.g. forced refresh).
		card.MessageRef = msgRef
		card.RenderedVersion = renderedVersion
		card.LastEditAt = now
		return nil
	case CardStateArchived:
		return &CardTransitionError{From: CardStateArchived, To: CardStateLive}
	default:
		return &CardTransitionError{From: card.State, To: CardStateLive}
	}
}

// TransitionToDirty marks the card as needing a render update due to a domain
// change. Only LIVE cards become DIRTY; already-dirty and stale cards stay as
// they are (the pending update will cover the new change).
//
//	LIVE → DIRTY
//	DIRTY → DIRTY (already scheduled; no-op)
//	STALE → STALE (already needs repost; no-op)
//	ARCHIVED → error (must never be edited)
func TransitionToDirty(card *SpotDayCardDbo) error {
	switch card.State {
	case CardStateLive:
		card.State = CardStateDirty
		return nil
	case CardStateDirty, CardStateStale:
		return nil // already dirty/stale — the pending update will cover this change
	case CardStateArchived:
		return &CardTransitionError{From: CardStateArchived, To: CardStateDirty}
	default:
		return &CardTransitionError{From: card.State, To: CardStateDirty}
	}
}

// TransitionToStale marks the card as stale because an edit attempt failed
// (message deleted, too old, or no permission). The next update must repost.
//
//	DIRTY → STALE
//	LIVE → STALE (edit failed on a freshly dirty→live card, race)
//	STALE → STALE (already stale; idempotent)
//	ARCHIVED → error
func TransitionToStale(card *SpotDayCardDbo) error {
	switch card.State {
	case CardStateDirty, CardStateLive, CardStateStale:
		card.State = CardStateStale
		return nil
	case CardStateArchived:
		return &CardTransitionError{From: CardStateArchived, To: CardStateStale}
	default:
		return &CardTransitionError{From: card.State, To: CardStateStale}
	}
}

// TransitionToArchived marks the card as archived because the spot-day has
// passed. ARCHIVED is terminal; no edits are allowed after this.
//
//	LIVE → ARCHIVED
//	DIRTY → ARCHIVED
//	STALE → ARCHIVED
//	ARCHIVED → ARCHIVED (idempotent)
//	"" (NONE) → ARCHIVED (spot-day passed before a card was created)
func TransitionToArchived(card *SpotDayCardDbo) error {
	card.State = CardStateArchived
	return nil
}

// IsArchived reports whether the card has passed its active lifecycle.
func IsArchived(card *SpotDayCardDbo) bool {
	return card.State == CardStateArchived
}

// NeedsRepost reports whether the card is in a state that requires a full
// repost (rather than an edit).
func NeedsRepost(card *SpotDayCardDbo) bool {
	return card.State == CardStateStale || card.MessageRef == ""
}
