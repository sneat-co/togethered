package models4togd

import (
	"testing"
)

// ---- OutingBounds.Validate ----

func TestOutingBounds_Validate_OK(t *testing.T) {
	min, max := 3, 5
	b := OutingBounds{Min: &min, Max: &max}
	if err := b.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestOutingBounds_Validate_NegativeMin(t *testing.T) {
	neg := -1
	b := OutingBounds{Min: &neg}
	if err := b.Validate(); err == nil {
		t.Error("expected error for negative min, got nil")
	}
}

func TestOutingBounds_Validate_NegativeMax(t *testing.T) {
	neg := -1
	b := OutingBounds{Max: &neg}
	if err := b.Validate(); err == nil {
		t.Error("expected error for negative max, got nil")
	}
}

func TestOutingBounds_Validate_MinGreaterThanMax(t *testing.T) {
	min, max := 5, 3
	b := OutingBounds{Min: &min, Max: &max}
	if err := b.Validate(); err == nil {
		t.Error("expected error when min > max, got nil")
	}
}

func TestOutingBounds_Validate_NilFields(t *testing.T) {
	b := OutingBounds{}
	if err := b.Validate(); err != nil {
		t.Errorf("expected nil for unset bounds, got %v", err)
	}
}

// ---- OutingOption.Validate ----

func TestOutingOption_Validate_SlotRef(t *testing.T) {
	o := &OutingOption{SlotRef: "slot:123"}
	if err := o.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestOutingOption_Validate_FreeText(t *testing.T) {
	o := &OutingOption{Label: "Any escape room downtown"}
	if err := o.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestOutingOption_Validate_Both(t *testing.T) {
	// Both is fine (slot with a label).
	o := &OutingOption{SlotRef: "slot:123", Label: "Escape room"}
	if err := o.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestOutingOption_Validate_Empty(t *testing.T) {
	o := &OutingOption{}
	if err := o.Validate(); err == nil {
		t.Error("expected error for empty option, got nil")
	}
}

func TestOutingOption_Validate_LabelWithSpaces(t *testing.T) {
	o := &OutingOption{Label: " leading space"}
	if err := o.Validate(); err == nil {
		t.Error("expected error for label with leading space, got nil")
	}
}

func TestOutingOption_IsFreeText(t *testing.T) {
	ft := &OutingOption{Label: "free text"}
	if !ft.IsFreeText() {
		t.Error("expected IsFreeText() == true")
	}
	slotOpt := &OutingOption{SlotRef: "slot:1"}
	if slotOpt.IsFreeText() {
		t.Error("expected IsFreeText() == false for slot option")
	}
}

// ---- OutingDbo.VoteCountForOption ----

func TestOutingDbo_VoteCountForOption(t *testing.T) {
	d := &OutingDbo{
		Votes: map[string]string{
			"p1": "opt-a",
			"p2": "opt-a",
			"p3": "opt-b",
		},
	}
	if got := d.VoteCountForOption("opt-a"); got != 2 {
		t.Errorf("VoteCountForOption(opt-a) = %d, want 2", got)
	}
	if got := d.VoteCountForOption("opt-b"); got != 1 {
		t.Errorf("VoteCountForOption(opt-b) = %d, want 1", got)
	}
	if got := d.VoteCountForOption("opt-c"); got != 0 {
		t.Errorf("VoteCountForOption(opt-c) = %d, want 0", got)
	}
}

// ---- OutingDbo.QuorumReached ----

func TestOutingDbo_QuorumReached_NoMin(t *testing.T) {
	d := &OutingDbo{Options: map[string]*OutingOption{"o1": {Label: "A"}}}
	if d.QuorumReached() {
		t.Error("expected QuorumReached() == false when no min set")
	}
}

func TestOutingDbo_QuorumReached_NoBounds(t *testing.T) {
	d := &OutingDbo{}
	if d.QuorumReached() {
		t.Error("expected QuorumReached() == false when no bounds set")
	}
}

func TestOutingDbo_QuorumReached_BelowMin(t *testing.T) {
	min := 3
	d := &OutingDbo{
		Bounds:  &OutingBounds{Min: &min},
		Options: map[string]*OutingOption{"o1": {Label: "A"}},
		Votes:   map[string]string{"p1": "o1", "p2": "o1"},
	}
	if d.QuorumReached() {
		t.Error("expected QuorumReached() == false when votes < min")
	}
}

func TestOutingDbo_QuorumReached_AtMin(t *testing.T) {
	min := 2
	d := &OutingDbo{
		Bounds:  &OutingBounds{Min: &min},
		Options: map[string]*OutingOption{"o1": {Label: "A"}},
		Votes:   map[string]string{"p1": "o1", "p2": "o1"},
	}
	if !d.QuorumReached() {
		t.Error("expected QuorumReached() == true when votes == min")
	}
}

// ---- OutingDbo.Validate ----

func TestOutingDbo_Validate_OK(t *testing.T) {
	min := 3
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseDraft,
		Bounds:          &OutingBounds{Min: &min},
		Options: map[string]*OutingOption{
			"o1": {Label: "Escape room A"},
			"o2": {SlotRef: "slot:123"},
		},
	}
	if err := d.Validate(); err != nil {
		t.Errorf("expected nil, got %v", err)
	}
}

func TestOutingDbo_Validate_MissingSpotID(t *testing.T) {
	d := &OutingDbo{OrganizerUserID: "u1", Phase: OutingPhaseDraft}
	if err := d.Validate(); err == nil {
		t.Error("expected error for missing spotID")
	}
}

func TestOutingDbo_Validate_MissingOrganizerUserID(t *testing.T) {
	d := &OutingDbo{SpotID: "sp1", Phase: OutingPhaseDraft}
	if err := d.Validate(); err == nil {
		t.Error("expected error for missing organizerUserID")
	}
}

func TestOutingDbo_Validate_MissingPhase(t *testing.T) {
	d := &OutingDbo{SpotID: "sp1", OrganizerUserID: "u1"}
	if err := d.Validate(); err == nil {
		t.Error("expected error for missing phase")
	}
}

func TestOutingDbo_Validate_BadPhase(t *testing.T) {
	d := &OutingDbo{SpotID: "sp1", OrganizerUserID: "u1", Phase: "limbo"}
	if err := d.Validate(); err == nil {
		t.Error("expected error for unknown phase")
	}
}

func TestOutingDbo_Validate_SelectedPhaseRequiresSelectedOptionID(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseSelected,
		Options:         map[string]*OutingOption{"o1": {Label: "A"}},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error: selected phase requires selectedOptionID")
	}
}

func TestOutingDbo_Validate_SelectedOptionIDOnNonSelectedPhase(t *testing.T) {
	d := &OutingDbo{
		SpotID:           "sp1",
		OrganizerUserID:  "u1",
		Phase:            OutingPhaseDraft,
		SelectedOptionID: "o1",
		Options:          map[string]*OutingOption{"o1": {Label: "A"}},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error: selectedOptionID must be empty when phase != selected")
	}
}

func TestOutingDbo_Validate_VoteReferencesUnknownOption(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseVoting,
		Options:         map[string]*OutingOption{"o1": {Label: "A"}},
		Votes:           map[string]string{"p1": "o-unknown"},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error: vote references unknown option")
	}
}

func TestOutingDbo_Validate_NegativeConfirmedCount(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseDraft,
		ConfirmedCount:  -1,
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for negative confirmedCount")
	}
}

// ---- OutingDbo.Validate: additional branches ----

func TestOutingDbo_Validate_InvalidBounds(t *testing.T) {
	min, max := 5, 2
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseDraft,
		Bounds:          &OutingBounds{Min: &min, Max: &max},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for invalid bounds (min > max)")
	}
}

func TestOutingDbo_Validate_OptionValidateError(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseDraft,
		Options:         map[string]*OutingOption{"o1": {}}, // empty option: no slotRef or label
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for option with no slotRef or label")
	}
}

func TestOutingDbo_Validate_OptionEmptyKey(t *testing.T) {
	// An option with an empty/whitespace key should be rejected.
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseDraft,
		Options:         map[string]*OutingOption{"  ": {Label: "A"}},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for option with empty/whitespace key")
	}
}

func TestOutingDbo_Validate_VoteEmptyParticipant(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseVoting,
		Options:         map[string]*OutingOption{"o1": {Label: "A"}},
		Votes:           map[string]string{"": "o1"},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for vote with empty participantID")
	}
}

func TestOutingDbo_Validate_VoteEmptyOptionID(t *testing.T) {
	d := &OutingDbo{
		SpotID:          "sp1",
		OrganizerUserID: "u1",
		Phase:           OutingPhaseVoting,
		Options:         map[string]*OutingOption{"o1": {Label: "A"}},
		Votes:           map[string]string{"p1": ""},
	}
	if err := d.Validate(); err == nil {
		t.Error("expected error for vote with empty optionID")
	}
}

// ---- Key construction ----

func TestNewOutingKey(t *testing.T) {
	key := NewOutingKey("sp1", "out1")
	want := "spaces/spot~sp1/ext/togethered/outings/out1"
	if got := key.String(); got != want {
		t.Errorf("NewOutingKey = %q, want %q", got, want)
	}
}

func TestNewOutingEntry(t *testing.T) {
	entry := NewOutingEntry("sp1", "out1")
	if entry.ID != "out1" {
		t.Errorf("entry.ID = %q, want 'out1'", entry.ID)
	}
	want := "spaces/spot~sp1/ext/togethered/outings/out1"
	if got := entry.Key.String(); got != want {
		t.Errorf("entry.Key = %q, want %q", got, want)
	}
	if entry.Data == nil {
		t.Error("expected non-nil entry.Data")
	}
}
