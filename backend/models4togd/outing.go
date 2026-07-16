package models4togd

// outing.go — model types for outing options & voting.
//
// An "outing" is a ToGethered plan anchored in the spot space under
//
//	spaces/spot~{spotID}/ext/togethered/outings/{outingID}
//
// Design decisions (documented per the spec's Architecture §):
//   - Anchor: spot space + organizer userID. The outing lives alongside intents.
//   - Options: stored as a map[string]*OutingOption on the outing DBO; the key
//     is the option ID generated at add-time.
//   - Votes: stored as a map[participantID]string (optionID) inline on the
//     outing DBO. One entry per participant; a recast is an upsert. This avoids
//     child records and keeps the atomic claim-write inside one document.
//   - Bounds: both min and max are outing-level, stored as *int (nil = unset).

import (
	"fmt"
	"strings"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/strongo/validation"
)

// OutingsCollection is the Firestore collection name for outing records.
const OutingsCollection = "outings"

// OutingPhase is the lifecycle phase of an outing's voting state machine.
//
// Legal transitions: Draft → Voting → Selected → Released.
// Released allows re-opening: Released → Voting.
// Any other transition is rejected.
type OutingPhase string

const (
	// OutingPhaseDraft: options being assembled; no voting yet.
	OutingPhaseDraft OutingPhase = "draft"
	// OutingPhaseVoting: participants vote; votes are changeable.
	OutingPhaseVoting OutingPhase = "voting"
	// OutingPhaseSelected: organizer has confirmed an option; votes frozen.
	OutingPhaseSelected OutingPhase = "selected"
	// OutingPhaseReleased: selection and any prepay offers stood down; outing
	// may be re-opened to Voting by the organizer.
	OutingPhaseReleased OutingPhase = "released"
)

// OutingBounds carries the min/max participant bounds for an outing.
// Both fields are optional (nil = unset).
type OutingBounds struct {
	// Min is the minimum confirmed participants required for quorum.
	Min *int `json:"min,omitempty" firestore:"min,omitempty"`
	// Max is the maximum confirmed participants allowed.
	Max *int `json:"max,omitempty" firestore:"max,omitempty"`
}

// Validate checks that min and max are non-negative and min ≤ max when both set.
func (b OutingBounds) Validate() error {
	if b.Min != nil && *b.Min < 0 {
		return validation.NewErrBadRecordFieldValue("bounds.min", "must be >= 0")
	}
	if b.Max != nil && *b.Max < 0 {
		return validation.NewErrBadRecordFieldValue("bounds.max", "must be >= 0")
	}
	if b.Min != nil && b.Max != nil && *b.Min > *b.Max {
		return validation.NewErrBadRecordFieldValue("bounds", fmt.Sprintf("min (%d) must be <= max (%d)", *b.Min, *b.Max))
	}
	return nil
}

// OutingOption is one candidate option on an outing.
// An option references either a vendor bookable slot (SlotRef, opaque string)
// or carries a free-text label — never both.
type OutingOption struct {
	// SlotRef is an opaque cross-space reference to a vendor bookable slot
	// (assetus format). Empty when this is a free-text option.
	SlotRef string `json:"slotRef,omitempty" firestore:"slotRef,omitempty"`
	// Label is the human-readable name. Required when SlotRef is empty (free-text);
	// optional when SlotRef is set (may be populated from the slot).
	Label string `json:"label,omitempty" firestore:"label,omitempty"`
}

// IsFreeText reports whether this option is a free-text (no slot reference).
func (o *OutingOption) IsFreeText() bool { return o.SlotRef == "" }

// Validate checks that at least one of SlotRef or Label is non-empty.
func (o *OutingOption) Validate() error {
	if strings.TrimSpace(o.SlotRef) == "" && strings.TrimSpace(o.Label) == "" {
		return validation.NewErrRecordIsMissingRequiredField("slotRef or label")
	}
	if s := strings.TrimSpace(o.Label); s != o.Label {
		return validation.NewErrBadRecordFieldValue("label", "has leading or trailing spaces")
	}
	return nil
}

// OutingDbo is the persisted outing record.
// Stored at spaces/spot~{spotID}/ext/togethered/outings/{outingID}.
type OutingDbo struct {
	// SpotID scopes the outing to a spot space.
	SpotID string `json:"spotID" firestore:"spotID"`
	// OrganizerUserID is the user who created and manages the outing.
	OrganizerUserID string `json:"organizerUserID" firestore:"organizerUserID"`

	// Phase is the current voting phase.
	Phase OutingPhase `json:"phase" firestore:"phase"`

	// Bounds is the optional min/max participant window.
	Bounds *OutingBounds `json:"bounds,omitempty" firestore:"bounds,omitempty"`

	// Options is the set of candidate options, keyed by option ID.
	Options map[string]*OutingOption `json:"options,omitempty" firestore:"options,omitempty"`

	// SelectedOptionID is the option ID confirmed by the organizer.
	// Non-empty only in OutingPhaseSelected.
	SelectedOptionID string `json:"selectedOptionID,omitempty" firestore:"selectedOptionID,omitempty"`

	// Votes maps participantUserID → optionID (one vote per participant).
	// Recasting is an upsert: the old entry is replaced atomically.
	Votes map[string]string `json:"votes,omitempty" firestore:"votes,omitempty"`

	// ConfirmedCount is the current count of confirmed participants.
	// The facade updates this on each participation change.
	ConfirmedCount int `json:"confirmedCount" firestore:"confirmedCount"`

	// BelowMinAttentionRaised tracks whether the below-min attention item is
	// currently active (crossing-based, deduped, auto-resolving).
	BelowMinAttentionRaised bool `json:"belowMinAttentionRaised,omitempty" firestore:"belowMinAttentionRaised,omitempty"`
}

// VoteCountForOption returns the number of votes cast for the given option ID.
func (d *OutingDbo) VoteCountForOption(optionID string) int {
	count := 0
	for _, v := range d.Votes {
		if v == optionID {
			count++
		}
	}
	return count
}

// QuorumReached reports whether any option has reached or exceeded the min
// threshold. Returns false if no bounds or no min is set.
func (d *OutingDbo) QuorumReached() bool {
	if d.Bounds == nil || d.Bounds.Min == nil {
		return false
	}
	min := *d.Bounds.Min
	for optID := range d.Options {
		if d.VoteCountForOption(optID) >= min {
			return true
		}
	}
	return false
}

// Validate checks the consistency of the OutingDbo.
func (d *OutingDbo) Validate() error {
	if d.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if d.OrganizerUserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("organizerUserID")
	}
	switch d.Phase {
	case OutingPhaseDraft, OutingPhaseVoting, OutingPhaseSelected, OutingPhaseReleased:
		// valid
	case "":
		return validation.NewErrRecordIsMissingRequiredField("phase")
	default:
		return validation.NewErrBadRecordFieldValue("phase", "unknown phase: "+string(d.Phase))
	}
	if d.Bounds != nil {
		if err := d.Bounds.Validate(); err != nil {
			return err
		}
	}
	for id, opt := range d.Options {
		if strings.TrimSpace(id) == "" {
			return validation.NewErrBadRecordFieldValue("options", "contains empty key")
		}
		if err := opt.Validate(); err != nil {
			return fmt.Errorf("options[%s]: %w", id, err)
		}
	}
	if d.Phase == OutingPhaseSelected && d.SelectedOptionID == "" {
		return validation.NewErrRecordIsMissingRequiredField("selectedOptionID")
	}
	if d.Phase != OutingPhaseSelected && d.SelectedOptionID != "" {
		return validation.NewErrBadRecordFieldValue("selectedOptionID", "must be empty when phase is not selected")
	}
	for participantID, optID := range d.Votes {
		if participantID == "" {
			return validation.NewErrBadRecordFieldValue("votes", "contains empty participant key")
		}
		if optID == "" {
			return validation.NewErrBadRecordFieldValue("votes["+participantID+"]", "option ID must not be empty")
		}
		if _, exists := d.Options[optID]; !exists {
			return validation.NewErrBadRecordFieldValue("votes["+participantID+"]", "references unknown option "+optID)
		}
	}
	if d.ConfirmedCount < 0 {
		return validation.NewErrBadRecordFieldValue("confirmedCount", "must be >= 0")
	}
	return nil
}

// OutingEntry is the typed record wrapper for outing documents.
type OutingEntry = record.DataWithID[string, *OutingDbo]

// NewOutingKey returns the dal.Key for an outing record.
func NewOutingKey(spotID, outingID string) *dal.Key {
	return dal.NewKeyWithParentAndID(NewSpotExtKey(spotID), OutingsCollection, outingID)
}

// NewOutingEntry returns a new OutingEntry for the given spot and outing IDs.
func NewOutingEntry(spotID, outingID string) OutingEntry {
	key := NewOutingKey(spotID, outingID)
	return record.NewDataWithID(outingID, key, new(OutingDbo))
}
