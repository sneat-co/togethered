package facade4togd

import "context"

// outing_ports.go — ports for the outing-options & voting feature.
//
// Per extension-backend-architecture.md, every platform capability is expressed
// as a port satisfied by an adapter in integration4togd. Core ToGethered
// packages do not import paymentus/backend — instead they call PrepayOfferer,
// whose integration adapter translates to paymentus calls.

// PrepayParticipant is the minimal information ToGethered hands to the prepay
// port for each committed participant who should receive a prepay offer.
type PrepayParticipant struct {
	// UserID identifies the participant.
	UserID string
}

// PrepayOfferRequest carries the information needed to trigger prepay offers
// on selection. The integration adapter translates this into a Paymentus call; the
// payment terms, amount, and split logic are Paymentus's concern.
type PrepayOfferRequest struct {
	// OutingID is the ToGethered outing that was just confirmed.
	OutingID string
	// SpotID scopes the outing.
	SpotID string
	// SelectedOptionID is the option the organizer confirmed.
	SelectedOptionID string
	// SlotRef is the opaque bookable-slot reference on the selected option.
	// The adapter uses this to look up PaymentTerms on the Paymentus side.
	SlotRef string
	// Participants is the list of committed participants who should each receive
	// one PrepayCommitment in "offered".
	Participants []PrepayParticipant
}

// PrepayOfferer is called on selection when the selected option references a
// slot (non-empty SlotRef). The integration adapter resolves the
// PaymentTerms for the slot ref and, when terms exist, creates one
// PrepayCommitment per participant in the "offered" state via Paymentus.
//
// When the slot has no terms (or the slot ref is empty), the adapter is NOT
// called — the caller (OutingFacade.ConfirmSelection) guards this.
//
// ToGethered MUST NOT import paymentus/backend. The adapter is the boundary.
type PrepayOfferer interface {
	OfferPrepay(ctx context.Context, req PrepayOfferRequest) error
}

// AttentionRaiser surfaces a below-min participation attention item on the
// outing. This reuses the shared crossing-based/deduped pattern (same semantics
// as Paymentus and eventius attention). The integration adapter creates/resolves the
// attention item in the platform's attention system.
//
// RaiseAttention is called when confirmed count crosses below min (deduped via
// BelowMinAttentionRaised flag on the outing). ResolveAttention is called when
// confirmed count crosses back to ≥ min.
type AttentionRaiser interface {
	// RaiseAttention creates a below-min participation attention item on the
	// outing if one is not already active.
	RaiseAttention(ctx context.Context, spotID, outingID string) error
	// ResolveAttention marks the below-min attention item as resolved.
	ResolveAttention(ctx context.Context, spotID, outingID string) error
}
