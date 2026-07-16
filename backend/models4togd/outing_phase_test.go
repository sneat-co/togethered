package models4togd

import (
	"testing"
)

// TestTransitionOutingPhase_LegalMatrix verifies AC: phases-follow-legal-matrix
// Each sub-test covers one entry in the legal-transition matrix:
//
//	Draft → Voting
//	Voting → Selected
//	Voting → Released
//	Selected → Released
//	Released → Voting
func TestTransitionOutingPhase_LegalMatrix(t *testing.T) {
	tests := []struct {
		name     string
		from     OutingPhase
		to       OutingPhase
		optionID string
		wantErr  bool
	}{
		// Legal transitions
		{name: "Draft→Voting", from: OutingPhaseDraft, to: OutingPhaseVoting},
		{name: "Voting→Selected", from: OutingPhaseVoting, to: OutingPhaseSelected, optionID: "o1"},
		{name: "Voting→Released", from: OutingPhaseVoting, to: OutingPhaseReleased},
		{name: "Selected→Released", from: OutingPhaseSelected, to: OutingPhaseReleased},
		{name: "Released→Voting", from: OutingPhaseReleased, to: OutingPhaseVoting},

		// Illegal transitions
		{name: "Draft→Selected illegal", from: OutingPhaseDraft, to: OutingPhaseSelected, optionID: "o1", wantErr: true},
		{name: "Draft→Released illegal", from: OutingPhaseDraft, to: OutingPhaseReleased, wantErr: true},
		{name: "Draft→Draft illegal", from: OutingPhaseDraft, to: OutingPhaseDraft, wantErr: true},
		{name: "Voting→Draft illegal", from: OutingPhaseVoting, to: OutingPhaseDraft, wantErr: true},
		{name: "Voting→Voting illegal", from: OutingPhaseVoting, to: OutingPhaseVoting, wantErr: true},
		{name: "Selected→Draft illegal", from: OutingPhaseSelected, to: OutingPhaseDraft, wantErr: true},
		{name: "Selected→Voting illegal", from: OutingPhaseSelected, to: OutingPhaseVoting, wantErr: true},
		{name: "Selected→Selected illegal", from: OutingPhaseSelected, to: OutingPhaseSelected, optionID: "o1", wantErr: true},
		{name: "Released→Draft illegal", from: OutingPhaseReleased, to: OutingPhaseDraft, wantErr: true},
		{name: "Released→Selected illegal", from: OutingPhaseReleased, to: OutingPhaseSelected, optionID: "o1", wantErr: true},
		{name: "Released→Released illegal", from: OutingPhaseReleased, to: OutingPhaseReleased, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := &OutingDbo{Phase: tc.from}
			if tc.from == OutingPhaseSelected {
				d.SelectedOptionID = "prev-opt"
			}
			err := TransitionOutingPhase(d, tc.to, tc.optionID)
			if tc.wantErr {
				if err == nil {
					t.Errorf("expected error for %q→%q, got nil", tc.from, tc.to)
				}
				if d.Phase != tc.from {
					t.Errorf("phase must not change on error: got %q, want %q", d.Phase, tc.from)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error for %q→%q: %v", tc.from, tc.to, err)
				return
			}
			if d.Phase != tc.to {
				t.Errorf("phase = %q, want %q", d.Phase, tc.to)
			}
		})
	}
}

func TestTransitionOutingPhase_SelectedSetsOptionID(t *testing.T) {
	d := &OutingDbo{Phase: OutingPhaseVoting}
	if err := TransitionOutingPhase(d, OutingPhaseSelected, "opt-a"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.SelectedOptionID != "opt-a" {
		t.Errorf("SelectedOptionID = %q, want 'opt-a'", d.SelectedOptionID)
	}
}

func TestTransitionOutingPhase_SelectedRequiresOptionID(t *testing.T) {
	d := &OutingDbo{Phase: OutingPhaseVoting}
	if err := TransitionOutingPhase(d, OutingPhaseSelected, ""); err == nil {
		t.Error("expected error when transitioning to Selected with empty optionID")
	}
}

func TestTransitionOutingPhase_ReleasedClearsSelection(t *testing.T) {
	// AC: phases-follow-legal-matrix — Released stands down the selection.
	d := &OutingDbo{Phase: OutingPhaseSelected, SelectedOptionID: "opt-a"}
	if err := TransitionOutingPhase(d, OutingPhaseReleased, ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.SelectedOptionID != "" {
		t.Errorf("expected SelectedOptionID cleared on Released, got %q", d.SelectedOptionID)
	}
	if d.Phase != OutingPhaseReleased {
		t.Errorf("phase = %q, want released", d.Phase)
	}
}

func TestTransitionOutingPhase_ReleasedToVoting(t *testing.T) {
	// Released allows re-opening to Voting.
	d := &OutingDbo{Phase: OutingPhaseReleased}
	if err := TransitionOutingPhase(d, OutingPhaseVoting, ""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.Phase != OutingPhaseVoting {
		t.Errorf("phase = %q, want voting", d.Phase)
	}
}

// TestTransitionOutingPhase_OutingPhaseTransitionError_Message checks the error
// message format of OutingPhaseTransitionError.
func TestTransitionOutingPhase_OutingPhaseTransitionError_Message(t *testing.T) {
	d := &OutingDbo{Phase: OutingPhaseDraft}
	err := TransitionOutingPhase(d, OutingPhaseSelected, "o1")
	if err == nil {
		t.Fatal("expected error")
	}
	e, ok := err.(*OutingPhaseTransitionError)
	if !ok {
		t.Fatalf("expected OutingPhaseTransitionError, got %T", err)
	}
	if e.From != OutingPhaseDraft || e.To != OutingPhaseSelected {
		t.Errorf("error fields: from=%q to=%q", e.From, e.To)
	}
	if e.Error() == "" {
		t.Error("expected non-empty error message")
	}
}

// TestTransitionOutingPhase_DefaultBranch covers the default case in the
// switch on `from` (unknown/empty phase).
func TestTransitionOutingPhase_DefaultBranch(t *testing.T) {
	d := &OutingDbo{Phase: "unknown-phase"}
	err := TransitionOutingPhase(d, OutingPhaseVoting, "")
	if err == nil {
		t.Fatal("expected error for unknown from phase")
	}
	if d.Phase != "unknown-phase" {
		t.Errorf("phase must not change on error, got %q", d.Phase)
	}
}

// TestTransitionOutingPhase_EmptyFromPhase covers the default case with an empty from.
func TestTransitionOutingPhase_EmptyFromPhase(t *testing.T) {
	d := &OutingDbo{Phase: ""}
	if err := TransitionOutingPhase(d, OutingPhaseVoting, ""); err == nil {
		t.Error("expected error for empty from phase")
	}
}
