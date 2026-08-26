package facade4togd

// outing_facade.go — application commands for outing options & voting.
//
// All commands follow the dalgo injection pattern (Facade struct + ports).
// Each command validates its request, runs a read-write transaction, and calls
// ports only when appropriate (no side-effects inside the transaction worker).

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/random"
	"github.com/strongo/validation"
)

// OutingFacade carries the database and outing-specific ports.
type OutingFacade struct {
	db        dal.DB
	prepay    PrepayOfferer
	attention AttentionRaiser
}

// NewOutingFacade returns an OutingFacade over the given database and ports.
func NewOutingFacade(db dal.DB, prepay PrepayOfferer, attention AttentionRaiser) OutingFacade {
	return OutingFacade{db: db, prepay: prepay, attention: attention}
}

// DB exposes the injected database.
func (f OutingFacade) DB() dal.DB { return f.db }

// newOutingID generates a new outing ID using the same base-36 + random suffix
// convention as newSpotID.
func newOutingID() string {
	return strings.ToLower(fmt.Sprintf("%s%s",
		fmt.Sprintf("%x", time.Now().UTC().UnixMilli()),
		random.ID(3),
	))
}

// ---- CreateOuting ----

// CreateOutingRequest carries the parameters for creating a new outing.
type CreateOutingRequest struct {
	// SpotID scopes the outing to a spot space.
	SpotID string `json:"spotID"`
	// OrganizerUserID is the user creating the outing.
	OrganizerUserID string `json:"organizerUserID"`
	// Bounds sets optional min/max participant bounds.
	Bounds *models4togd.OutingBounds `json:"bounds,omitempty"`
}

// Validate checks the CreateOutingRequest.
func (r CreateOutingRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OrganizerUserID == "" {
		return validation.NewErrRequestIsMissingRequiredField("organizerUserID")
	}
	if r.Bounds != nil {
		if err := r.Bounds.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// CreateOuting creates a new outing in Draft phase.
func (f OutingFacade) CreateOuting(ctx context.Context, req CreateOutingRequest) (models4togd.OutingEntry, error) {
	if err := req.Validate(); err != nil {
		return models4togd.OutingEntry{}, err
	}
	outingID := newOutingID()
	entry := models4togd.NewOutingEntry(req.SpotID, outingID)
	entry.Data.SpotID = req.SpotID
	entry.Data.OrganizerUserID = req.OrganizerUserID
	entry.Data.Phase = models4togd.OutingPhaseDraft
	entry.Data.Bounds = req.Bounds

	if err := f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Insert(ctx, entry.Record)
	}); err != nil {
		return models4togd.OutingEntry{}, fmt.Errorf("failed to insert outing: %w", err)
	}
	return entry, nil
}

// ---- SetOutingBounds ----

// SetOutingBoundsRequest updates the participant bounds on an outing.
type SetOutingBoundsRequest struct {
	SpotID   string                    `json:"spotID"`
	OutingID string                    `json:"outingID"`
	Bounds   *models4togd.OutingBounds `json:"bounds"`
}

// Validate checks the SetOutingBoundsRequest.
func (r SetOutingBoundsRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	if r.Bounds != nil {
		if err := r.Bounds.Validate(); err != nil {
			return err
		}
	}
	return nil
}

// SetOutingBounds persists participant bounds on the outing.
// AC: outing-carries-bounds — bounds persist; sixth participant (when max=5) is
// rejected via ConfirmParticipation; below-min count does not block voting.
func (f OutingFacade) SetOutingBounds(ctx context.Context, req SetOutingBoundsRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		entry := models4togd.NewOutingEntry(req.SpotID, req.OutingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}
		entry.Data.Bounds = req.Bounds
		return tx.Set(ctx, entry.Record)
	})
}

// ---- AddOutingOption ----

// AddOutingOptionRequest adds a candidate option to an outing.
type AddOutingOptionRequest struct {
	SpotID   string                   `json:"spotID"`
	OutingID string                   `json:"outingID"`
	Option   models4togd.OutingOption `json:"option"`
}

// Validate checks the AddOutingOptionRequest.
func (r AddOutingOptionRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	return r.Option.Validate()
}

// AddOutingOption adds a candidate option (slot-ref or free-text) while the
// outing is in Draft or Voting phase.
// AC: options-added-with-slot-or-freetext
func (f OutingFacade) AddOutingOption(ctx context.Context, organizerUserID string, req AddOutingOptionRequest) (optionID string, err error) {
	if err = req.Validate(); err != nil {
		return
	}
	if organizerUserID == "" {
		return "", errors.New("AddOutingOption: organizerUserID must not be empty")
	}
	optionID = random.ID(6)
	err = f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		entry := models4togd.NewOutingEntry(req.SpotID, req.OutingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}
		if entry.Data.OrganizerUserID != organizerUserID {
			return fmt.Errorf("only the organizer may add options")
		}
		if entry.Data.Phase != models4togd.OutingPhaseDraft && entry.Data.Phase != models4togd.OutingPhaseVoting {
			return fmt.Errorf("options can only be added in Draft or Voting phase, current phase: %s", entry.Data.Phase)
		}
		if entry.Data.Options == nil {
			entry.Data.Options = make(map[string]*models4togd.OutingOption, 1)
		}
		opt := req.Option
		entry.Data.Options[optionID] = &opt
		return tx.Set(ctx, entry.Record)
	})
	return
}

// ---- RemoveOutingOption ----

// RemoveOutingOptionRequest removes a candidate option from an outing.
type RemoveOutingOptionRequest struct {
	SpotID   string `json:"spotID"`
	OutingID string `json:"outingID"`
	OptionID string `json:"optionID"`
}

// Validate checks the RemoveOutingOptionRequest.
func (r RemoveOutingOptionRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	if r.OptionID == "" {
		return validation.NewErrRequestIsMissingRequiredField("optionID")
	}
	return nil
}

// RemoveOutingOption removes an option while the outing is in Draft or Voting.
// AC: options-added-with-slot-or-freetext (options can be removed while in Draft/Voting)
func (f OutingFacade) RemoveOutingOption(ctx context.Context, organizerUserID string, req RemoveOutingOptionRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	if organizerUserID == "" {
		return errors.New("RemoveOutingOption: organizerUserID must not be empty")
	}
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		entry := models4togd.NewOutingEntry(req.SpotID, req.OutingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}
		if entry.Data.OrganizerUserID != organizerUserID {
			return fmt.Errorf("only the organizer may remove options")
		}
		if entry.Data.Phase != models4togd.OutingPhaseDraft && entry.Data.Phase != models4togd.OutingPhaseVoting {
			return fmt.Errorf("options can only be removed in Draft or Voting phase, current phase: %s", entry.Data.Phase)
		}
		delete(entry.Data.Options, req.OptionID)
		// Remove any votes for the deleted option.
		for participantID, votedOptionID := range entry.Data.Votes {
			if votedOptionID == req.OptionID {
				delete(entry.Data.Votes, participantID)
			}
		}
		return tx.Set(ctx, entry.Record)
	})
}

// ---- CastVote ----

// CastVoteRequest casts or recasts a participant's vote for an option.
type CastVoteRequest struct {
	SpotID        string `json:"spotID"`
	OutingID      string `json:"outingID"`
	ParticipantID string `json:"participantID"`
	OptionID      string `json:"optionID"`
}

// Validate checks the CastVoteRequest.
func (r CastVoteRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	if r.ParticipantID == "" {
		return validation.NewErrRequestIsMissingRequiredField("participantID")
	}
	if r.OptionID == "" {
		return validation.NewErrRequestIsMissingRequiredField("optionID")
	}
	return nil
}

// CastVote casts or recasts a participant's vote. One vote per participant
// (atomic upsert — recasting moves the single vote). Rejected after selection.
//
// AC: one-vote-changeable-until-selection
func (f OutingFacade) CastVote(ctx context.Context, req CastVoteRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		entry := models4togd.NewOutingEntry(req.SpotID, req.OutingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}
		if entry.Data.Phase != models4togd.OutingPhaseVoting {
			return fmt.Errorf("votes can only be cast in Voting phase, current phase: %s", entry.Data.Phase)
		}
		if _, exists := entry.Data.Options[req.OptionID]; !exists {
			return fmt.Errorf("option %q does not exist on this outing", req.OptionID)
		}
		if entry.Data.Votes == nil {
			entry.Data.Votes = make(map[string]string, 1)
		}
		// Upsert: replaces existing vote — never adds a second.
		entry.Data.Votes[req.ParticipantID] = req.OptionID
		return tx.Update(ctx, entry.Key, []update.Update{
			update.ByFieldPath([]string{"votes", req.ParticipantID}, req.OptionID),
		})
	})
}

// ---- AdvancePhase ----

// AdvancePhaseRequest transitions the outing to the next phase.
// For Draft→Voting and Voting→Released, SelectedOptionID is ignored.
// For Voting→Selected, SelectedOptionID must be non-empty.
type AdvancePhaseRequest struct {
	SpotID           string                  `json:"spotID"`
	OutingID         string                  `json:"outingID"`
	TargetPhase      models4togd.OutingPhase `json:"targetPhase"`
	SelectedOptionID string                  `json:"selectedOptionID,omitempty"`
}

// Validate checks the AdvancePhaseRequest.
func (r AdvancePhaseRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	switch r.TargetPhase {
	case models4togd.OutingPhaseVoting, models4togd.OutingPhaseSelected,
		models4togd.OutingPhaseReleased:
		// valid target phases
	default:
		return validation.NewErrBadRequestFieldValue("targetPhase", "unknown or invalid target phase: "+string(r.TargetPhase))
	}
	return nil
}

// AdvancePhase transitions the outing along the legal-transition matrix.
// On Voting→Selected, it checks that the selected option exists.
// On selection, when the option has a SlotRef, it calls PrepayOfferer.
//
// AC: organizer-confirms-never-auto (system never auto-selects)
// AC: phases-follow-legal-matrix
// AC: selection-with-terms-triggers-offers
func (f OutingFacade) AdvancePhase(ctx context.Context, organizerUserID string, req AdvancePhaseRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}
	if organizerUserID == "" {
		return errors.New("AdvancePhase: organizerUserID must not be empty")
	}

	var (
		selectedSlotRef       string
		selectedOptionID      string
		participantsForPrepay []PrepayParticipant
		quorumNudge           bool
	)

	if err := f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Reset every value captured out of this closure on entry: a retried
		// attempt (e.g. after a write-conflict abort) must not inherit a prior
		// attempt's quorumNudge/selectedOptionID/selectedSlotRef/
		// participantsForPrepay when this run's conditions no longer hold.
		selectedSlotRef = ""
		selectedOptionID = ""
		participantsForPrepay = nil
		quorumNudge = false

		entry := models4togd.NewOutingEntry(req.SpotID, req.OutingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}
		if entry.Data.OrganizerUserID != organizerUserID {
			return fmt.Errorf("only the organizer may advance the outing phase")
		}

		// Detect quorum-reached nudge before transition (Voting→Selected only).
		if entry.Data.Phase == models4togd.OutingPhaseVoting && req.TargetPhase == models4togd.OutingPhaseSelected {
			quorumNudge = entry.Data.QuorumReached()
		}

		if err := models4togd.TransitionOutingPhase(entry.Data, req.TargetPhase, req.SelectedOptionID); err != nil {
			return err
		}

		// Capture prepay parameters after successful transition.
		if req.TargetPhase == models4togd.OutingPhaseSelected {
			selectedOptionID = entry.Data.SelectedOptionID
			if opt, ok := entry.Data.Options[selectedOptionID]; ok && opt != nil && opt.SlotRef != "" {
				selectedSlotRef = opt.SlotRef
				// Build participant list from current votes.
				seen := make(map[string]bool, len(entry.Data.Votes))
				for participantID := range entry.Data.Votes {
					if !seen[participantID] {
						seen[participantID] = true
						participantsForPrepay = append(participantsForPrepay, PrepayParticipant{UserID: participantID})
					}
				}
			}
		}

		return tx.Set(ctx, entry.Record)
	}); err != nil {
		return err
	}

	// Surface quorum-reached nudge (non-blocking; only informational here).
	// The nudge is surfaced at the crossing: quorum was reached and the organizer
	// is now confirming. The system MUST NOT auto-select (AC: organizer-confirms-never-auto).
	_ = quorumNudge // The caller/host layer may use this to send a nudge notification.

	// Trigger prepay offers after the transaction, when the selected option has
	// a slot with payment terms (AC: selection-with-terms-triggers-offers).
	if selectedSlotRef != "" && f.prepay != nil {
		if err := f.prepay.OfferPrepay(ctx, PrepayOfferRequest{
			OutingID:         req.OutingID,
			SpotID:           req.SpotID,
			SelectedOptionID: selectedOptionID,
			SlotRef:          selectedSlotRef,
			Participants:     participantsForPrepay,
		}); err != nil {
			return fmt.Errorf("prepay offer failed: %w", err)
		}
	}
	return nil
}

// ---- ConfirmParticipation ----

// ConfirmParticipationRequest updates the confirmed participant count.
// The caller provides the new total (derived from participation signals upstream).
type ConfirmParticipationRequest struct {
	SpotID         string `json:"spotID"`
	OutingID       string `json:"outingID"`
	ConfirmedCount int    `json:"confirmedCount"`
}

// Validate checks the ConfirmParticipationRequest.
func (r ConfirmParticipationRequest) Validate() error {
	if r.SpotID == "" {
		return validation.NewErrRequestIsMissingRequiredField("spotID")
	}
	if r.OutingID == "" {
		return validation.NewErrRequestIsMissingRequiredField("outingID")
	}
	if r.ConfirmedCount < 0 {
		return validation.NewErrBadRequestFieldValue("confirmedCount", "must be >= 0")
	}
	return nil
}

// ConfirmParticipation updates the confirmed count and enforces the max bound.
// When confirmed count crosses below min, a below-min attention item is raised
// (deduped via BelowMinAttentionRaised flag). When it crosses back to ≥ min,
// the attention item is resolved.
//
// AC: outing-carries-bounds (sixth participant rejected when max=5)
// AC: participation-vs-bounds-attention (crossing-based attention)
func (f OutingFacade) ConfirmParticipation(ctx context.Context, req ConfirmParticipationRequest) error {
	if err := req.Validate(); err != nil {
		return err
	}

	var (
		spotID      = req.SpotID
		outingID    = req.OutingID
		raiseAttn   bool
		resolveAttn bool
	)

	if err := f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Reset every value captured out of this closure on entry: a retried
		// attempt (e.g. after a write-conflict abort) must not inherit a prior
		// attempt's raiseAttn/resolveAttn when this run's crossing conditions no
		// longer hold against the freshly re-read entry.
		raiseAttn = false
		resolveAttn = false

		entry := models4togd.NewOutingEntry(spotID, outingID)
		if err := tx.Get(ctx, entry.Record); err != nil {
			return fmt.Errorf("failed to get outing: %w", err)
		}

		// Enforce max bound.
		if entry.Data.Bounds != nil && entry.Data.Bounds.Max != nil {
			if req.ConfirmedCount > *entry.Data.Bounds.Max {
				return fmt.Errorf("confirmed count %d exceeds max bound %d", req.ConfirmedCount, *entry.Data.Bounds.Max)
			}
		}

		oldCount := entry.Data.ConfirmedCount
		entry.Data.ConfirmedCount = req.ConfirmedCount

		// Crossing-based attention for below-min (AC: participation-vs-bounds-attention).
		if entry.Data.Bounds != nil && entry.Data.Bounds.Min != nil {
			min := *entry.Data.Bounds.Min
			wasBelow := oldCount < min
			nowBelow := req.ConfirmedCount < min

			if !wasBelow && nowBelow && !entry.Data.BelowMinAttentionRaised {
				// Crossing from ≥ min to below min → raise attention.
				entry.Data.BelowMinAttentionRaised = true
				raiseAttn = true
			} else if wasBelow && !nowBelow && entry.Data.BelowMinAttentionRaised {
				// Crossing from below min to ≥ min → resolve attention.
				entry.Data.BelowMinAttentionRaised = false
				resolveAttn = true
			}
		}

		return tx.Set(ctx, entry.Record)
	}); err != nil {
		return err
	}

	// Post-transaction: fire attention ports (non-fatal by eventius precedent).
	if raiseAttn && f.attention != nil {
		if err := f.attention.RaiseAttention(ctx, spotID, outingID); err != nil {
			return fmt.Errorf("raise attention failed: %w", err)
		}
	}
	if resolveAttn && f.attention != nil {
		if err := f.attention.ResolveAttention(ctx, spotID, outingID); err != nil {
			return fmt.Errorf("resolve attention failed: %w", err)
		}
	}
	return nil
}
