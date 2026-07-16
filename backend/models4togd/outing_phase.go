package models4togd

// outing_phase.go — pure phase-transition functions for outing voting state machine.
//
// Legal transitions:
//   Draft → Voting
//   Voting → Selected
//   Voting → Released  (organizer stands down without selection)
//   Selected → Released  (Paymentus deadline auto-release)
//   Released → Voting  (organizer re-opens)
//
// All other transitions are rejected with OutingPhaseTransitionError.

import "fmt"

// OutingPhaseTransitionError is returned when a phase transition is not allowed.
type OutingPhaseTransitionError struct {
	From OutingPhase
	To   OutingPhase
}

func (e *OutingPhaseTransitionError) Error() string {
	return fmt.Sprintf("outing phase transition %q → %q is not allowed", e.From, e.To)
}

// TransitionOutingPhase applies a phase transition to the outing, enforcing the
// legal-transition matrix. It returns OutingPhaseTransitionError for illegal
// moves. The function is pure: it mutates d.Phase only on success.
//
// On transition to Selected, selectedOptionID must be provided and non-empty.
// On other transitions, selectedOptionID is ignored and SelectedOptionID is
// cleared when moving away from Selected.
func TransitionOutingPhase(d *OutingDbo, to OutingPhase, selectedOptionID string) error {
	from := d.Phase
	switch from {
	case OutingPhaseDraft:
		if to != OutingPhaseVoting {
			return &OutingPhaseTransitionError{From: from, To: to}
		}
	case OutingPhaseVoting:
		if to != OutingPhaseSelected && to != OutingPhaseReleased {
			return &OutingPhaseTransitionError{From: from, To: to}
		}
	case OutingPhaseSelected:
		if to != OutingPhaseReleased {
			return &OutingPhaseTransitionError{From: from, To: to}
		}
	case OutingPhaseReleased:
		if to != OutingPhaseVoting {
			return &OutingPhaseTransitionError{From: from, To: to}
		}
	default:
		return &OutingPhaseTransitionError{From: from, To: to}
	}

	if to == OutingPhaseSelected {
		if selectedOptionID == "" {
			return fmt.Errorf("selectedOptionID must be provided when transitioning to %q", OutingPhaseSelected)
		}
		d.SelectedOptionID = selectedOptionID
	} else {
		// Leaving Selected clears the selection (Released stands it down).
		if from == OutingPhaseSelected {
			d.SelectedOptionID = ""
		}
	}
	d.Phase = to
	return nil
}
