package facade4togd

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ---- port fakes for outing ----

// fakePrepay records OfferPrepay calls; optionally failing.
type fakePrepay struct {
	mu    sync.Mutex
	calls []PrepayOfferRequest
	err   error
}

func (f *fakePrepay) OfferPrepay(_ context.Context, req PrepayOfferRequest) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, req)
	return nil
}

// fakeAttention records RaiseAttention / ResolveAttention calls; optionally failing.
type fakeAttention struct {
	mu         sync.Mutex
	raised     [][2]string // (spotID, outingID)
	resolved   [][2]string
	raiseErr   error
	resolveErr error
}

func (f *fakeAttention) RaiseAttention(_ context.Context, spotID, outingID string) error {
	if f.raiseErr != nil {
		return f.raiseErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.raised = append(f.raised, [2]string{spotID, outingID})
	return nil
}

func (f *fakeAttention) ResolveAttention(_ context.Context, spotID, outingID string) error {
	if f.resolveErr != nil {
		return f.resolveErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.resolved = append(f.resolved, [2]string{spotID, outingID})
	return nil
}

// testOutingFacade bundles an OutingFacade with its fakes.
type testOutingFacade struct {
	OutingFacade
	db        dal.DB
	prepay    *fakePrepay
	attention *fakeAttention
}

// newTestOutingFacade builds an OutingFacade over a fresh in-memory DB with fakes.
func newTestOutingFacade() *testOutingFacade {
	db := sneatcoretesting.NewMemoryDB()
	prepay := &fakePrepay{}
	attention := &fakeAttention{}
	return &testOutingFacade{
		OutingFacade: NewOutingFacade(db, prepay, attention),
		db:           db,
		prepay:       prepay,
		attention:    attention,
	}
}

// ---- test helpers ----

func createTestOuting(t *testing.T, f *testOutingFacade, spotID, organizerID string, bounds *models4togd.OutingBounds) models4togd.OutingEntry {
	t.Helper()
	entry, err := f.CreateOuting(context.Background(), CreateOutingRequest{
		SpotID:          spotID,
		OrganizerUserID: organizerID,
		Bounds:          bounds,
	})
	if err != nil {
		t.Fatalf("CreateOuting: %v", err)
	}
	return entry
}

func addOption(t *testing.T, f *testOutingFacade, spotID, outingID, organizerID string, opt models4togd.OutingOption) string {
	t.Helper()
	optID, err := f.AddOutingOption(context.Background(), organizerID, AddOutingOptionRequest{
		SpotID:   spotID,
		OutingID: outingID,
		Option:   opt,
	})
	if err != nil {
		t.Fatalf("AddOutingOption: %v", err)
	}
	return optID
}

func advanceToVoting(t *testing.T, f *testOutingFacade, spotID, outingID, organizerID string) {
	t.Helper()
	if err := f.AdvancePhase(context.Background(), organizerID, AdvancePhaseRequest{
		SpotID:      spotID,
		OutingID:    outingID,
		TargetPhase: models4togd.OutingPhaseVoting,
	}); err != nil {
		t.Fatalf("AdvancePhase(Voting): %v", err)
	}
}

func getOuting(t *testing.T, f *testOutingFacade, spotID, outingID string) *models4togd.OutingDbo {
	t.Helper()
	entry := models4togd.NewOutingEntry(spotID, outingID)
	if err := f.DB().Get(context.Background(), entry.Record); err != nil {
		t.Fatalf("get outing: %v", err)
	}
	return entry.Data
}

// ================================================================
// AC tests — each named exactly after its AC
// ================================================================

// TestAC_OutingCarriesBounds verifies AC: outing-carries-bounds.
// Bounds persist on the outing; sixth participant is rejected against max=5;
// count of 2 does not block voting.
func TestAC_OutingCarriesBounds(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()
	min, max := 3, 5
	bounds := &models4togd.OutingBounds{Min: &min, Max: &max}

	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID

	// Set bounds.
	if err := f.SetOutingBounds(ctx, SetOutingBoundsRequest{
		SpotID: "sp1", OutingID: outingID, Bounds: bounds,
	}); err != nil {
		t.Fatalf("SetOutingBounds: %v", err)
	}

	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.Bounds == nil || *dbo.Bounds.Min != 3 || *dbo.Bounds.Max != 5 {
		t.Fatalf("bounds not persisted correctly: %+v", dbo.Bounds)
	}

	// Advance to Voting — count of 2 does not block voting.
	advanceToVoting(t, f, "sp1", outingID, "org1")

	// Confirm 5 participants — OK.
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 5,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(5) should be OK: %v", err)
	}

	// Confirm 6 participants — rejected (exceeds max=5).
	err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 6,
	})
	if err == nil {
		t.Error("expected error when confirming 6 participants with max=5")
	}

	// Count of 2 does not block voting (no error on ConfirmParticipation).
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 2,
	}); err != nil {
		t.Fatalf("count of 2 should not block voting: %v", err)
	}
}

// TestAC_OptionsAddedWithSlotOrFreetext verifies AC: options-added-with-slot-or-freetext.
func TestAC_OptionsAddedWithSlotOrFreetext(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID

	// Add a slot-ref option.
	slotOptID := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{SlotRef: "slot:escape-room-a"})
	// Add a free-text option.
	freeOptID := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "Any escape room downtown"})

	dbo := getOuting(t, f, "sp1", outingID)
	if _, ok := dbo.Options[slotOptID]; !ok {
		t.Errorf("slot option %q not found", slotOptID)
	}
	if opt, ok := dbo.Options[slotOptID]; !ok || opt.SlotRef == "" {
		t.Errorf("slot option missing slotRef: %+v", opt)
	}
	if _, ok := dbo.Options[freeOptID]; !ok {
		t.Errorf("free-text option %q not found", freeOptID)
	}
	if opt, ok := dbo.Options[freeOptID]; !ok || opt.Label != "Any escape room downtown" {
		t.Errorf("free-text option label wrong: %+v", opt)
	}

	// Options can be removed while in Draft.
	if err := f.RemoveOutingOption(ctx, "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: outingID, OptionID: freeOptID,
	}); err != nil {
		t.Fatalf("RemoveOutingOption in Draft: %v", err)
	}

	dbo = getOuting(t, f, "sp1", outingID)
	if _, ok := dbo.Options[freeOptID]; ok {
		t.Error("free-text option should have been removed")
	}

	// Advance to Voting; removal still works there.
	advanceToVoting(t, f, "sp1", outingID, "org1")
	// Re-add free-text for removal test.
	freeOptID2 := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "Other option"})
	if err := f.RemoveOutingOption(ctx, "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: outingID, OptionID: freeOptID2,
	}); err != nil {
		t.Fatalf("RemoveOutingOption in Voting: %v", err)
	}
}

// TestAC_OneVoteChangeableUntilSelection verifies AC: one-vote-changeable-until-selection.
func TestAC_OneVoteChangeableUntilSelection(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID

	optA := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "Option A"})
	optB := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "Option B"})

	advanceToVoting(t, f, "sp1", outingID, "org1")

	// Vote for A.
	if err := f.CastVote(ctx, CastVoteRequest{
		SpotID: "sp1", OutingID: outingID, ParticipantID: "p1", OptionID: optA,
	}); err != nil {
		t.Fatalf("first vote for A: %v", err)
	}

	// Recast to B — participant holds exactly ONE vote.
	if err := f.CastVote(ctx, CastVoteRequest{
		SpotID: "sp1", OutingID: outingID, ParticipantID: "p1", OptionID: optB,
	}); err != nil {
		t.Fatalf("recast to B: %v", err)
	}

	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.Votes["p1"] != optB {
		t.Errorf("vote = %q, want %q (optB)", dbo.Votes["p1"], optB)
	}
	voteCount := 0
	for range dbo.Votes {
		voteCount++
	}
	if voteCount != 1 {
		t.Errorf("participant holds %d votes, want exactly 1", voteCount)
	}

	// Advance to Selected.
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optA,
	}); err != nil {
		t.Fatalf("AdvancePhase(Selected): %v", err)
	}

	// Attempt recast after selection — must be rejected.
	err := f.CastVote(ctx, CastVoteRequest{
		SpotID: "sp1", OutingID: outingID, ParticipantID: "p1", OptionID: optA,
	})
	if err == nil {
		t.Error("expected error: recast after selection must be rejected")
	}
}

// TestAC_OrganizerConfirmsNeverAuto verifies AC: organizer-confirms-never-auto.
// When quorum is reached, no auto-selection happens; selection is an explicit
// organizer action only.
func TestAC_OrganizerConfirmsNeverAuto(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	min := 1
	entry := createTestOuting(t, f, "sp1", "org1", &models4togd.OutingBounds{Min: &min})
	outingID := entry.ID
	optA := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "Option A"})
	advanceToVoting(t, f, "sp1", outingID, "org1")

	// One vote casts quorum (min=1).
	if err := f.CastVote(ctx, CastVoteRequest{
		SpotID: "sp1", OutingID: outingID, ParticipantID: "p1", OptionID: optA,
	}); err != nil {
		t.Fatalf("CastVote: %v", err)
	}

	// After the vote, the system must NOT have auto-selected.
	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.Phase != models4togd.OutingPhaseVoting {
		t.Errorf("expected phase=voting after quorum, got %q (system must not auto-select)", dbo.Phase)
	}
	if dbo.SelectedOptionID != "" {
		t.Errorf("SelectedOptionID must be empty after quorum (system must not auto-select), got %q", dbo.SelectedOptionID)
	}

	// Now the organizer explicitly confirms — only this moves to Selected.
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optA,
	}); err != nil {
		t.Fatalf("organizer confirm: %v", err)
	}
	dbo = getOuting(t, f, "sp1", outingID)
	if dbo.Phase != models4togd.OutingPhaseSelected {
		t.Errorf("expected phase=selected after organizer action, got %q", dbo.Phase)
	}
}

// TestAC_SelectionWithTermsTriggersOffers verifies AC: selection-with-terms-triggers-offers.
func TestAC_SelectionWithTermsTriggersOffers(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	// Outing with a slot-ref option (SlotRef non-empty → adapter checks PaymentTerms).
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID
	slotOptID := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{SlotRef: "slot:escape-room-a"})

	advanceToVoting(t, f, "sp1", outingID, "org1")
	// Two participants vote for the slot option.
	_ = f.CastVote(ctx, CastVoteRequest{SpotID: "sp1", OutingID: outingID, ParticipantID: "p1", OptionID: slotOptID})
	_ = f.CastVote(ctx, CastVoteRequest{SpotID: "sp1", OutingID: outingID, ParticipantID: "p2", OptionID: slotOptID})

	// Confirm the slot option → PrepayOfferer must be called.
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: slotOptID,
	}); err != nil {
		t.Fatalf("AdvancePhase(Selected) with slot option: %v", err)
	}
	if len(f.prepay.calls) != 1 {
		t.Errorf("expected 1 PrepayOfferer call, got %d", len(f.prepay.calls))
	} else {
		call := f.prepay.calls[0]
		if call.SlotRef != "slot:escape-room-a" {
			t.Errorf("SlotRef = %q, want 'slot:escape-room-a'", call.SlotRef)
		}
		if len(call.Participants) != 2 {
			t.Errorf("participants = %d, want 2", len(call.Participants))
		}
	}

	// Second outing with a free-text option → NO PrepayOfferer call.
	f2 := newTestOutingFacade()
	entry2 := createTestOuting(t, f2, "sp2", "org2", nil)
	outingID2 := entry2.ID
	freeOptID2 := addOption(t, f2, "sp2", outingID2, "org2", models4togd.OutingOption{Label: "Free text only"})
	advanceToVoting(t, f2, "sp2", outingID2, "org2")
	if err := f2.AdvancePhase(ctx, "org2", AdvancePhaseRequest{
		SpotID: "sp2", OutingID: outingID2,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: freeOptID2,
	}); err != nil {
		t.Fatalf("AdvancePhase(Selected) with free-text option: %v", err)
	}
	if len(f2.prepay.calls) != 0 {
		t.Errorf("expected 0 PrepayOfferer calls for free-text option, got %d", len(f2.prepay.calls))
	}
}

// TestAC_PhasesFollowLegalMatrix verifies AC: phases-follow-legal-matrix.
func TestAC_PhasesFollowLegalMatrix(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID
	optA := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "A"})

	// Draft → Voting (legal).
	advanceToVoting(t, f, "sp1", outingID, "org1")

	// Voting → Selected (legal, organizer confirms).
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optA,
	}); err != nil {
		t.Fatalf("Voting→Selected: %v", err)
	}

	// Selected → Released (Paymentus deadline auto-release path).
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID, TargetPhase: models4togd.OutingPhaseReleased,
	}); err != nil {
		t.Fatalf("Selected→Released: %v", err)
	}

	// Released stands down selection.
	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.SelectedOptionID != "" {
		t.Errorf("SelectedOptionID must be cleared on Released, got %q", dbo.SelectedOptionID)
	}

	// Illegal: Draft → Selected (jump).
	f2 := newTestOutingFacade()
	entry2 := createTestOuting(t, f2, "sp2", "org2", nil)
	outingID2 := entry2.ID
	optB := addOption(t, f2, "sp2", outingID2, "org2", models4togd.OutingOption{Label: "B"})
	err := f2.AdvancePhase(ctx, "org2", AdvancePhaseRequest{
		SpotID: "sp2", OutingID: outingID2,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optB,
	})
	if err == nil {
		t.Error("expected error for illegal Draft→Selected transition")
	}
}

// TestAC_ParticipationVsBoundsAttention verifies AC: participation-vs-bounds-attention.
// Below-min crossing raises attention; crossing back resolves it (deduped).
func TestAC_ParticipationVsBoundsAttention(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	min := 3
	entry := createTestOuting(t, f, "sp1", "org1", &models4togd.OutingBounds{Min: &min})
	outingID := entry.ID

	// Start at 3 (≥ min, no attention).
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 3,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(3): %v", err)
	}
	if len(f.attention.raised) != 0 {
		t.Errorf("expected no attention raised at 3 (≥ min), got %d", len(f.attention.raised))
	}

	// Drop to 2 (< min) → raise attention.
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 2,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(2): %v", err)
	}
	if len(f.attention.raised) != 1 {
		t.Errorf("expected 1 attention raised at 2 (< min), got %d", len(f.attention.raised))
	}

	// Drop again to 1 (still < min) → deduped, no second raise.
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 1,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(1): %v", err)
	}
	if len(f.attention.raised) != 1 {
		t.Errorf("expected still 1 attention (deduped), got %d", len(f.attention.raised))
	}

	// Recover to 4 (≥ min) → resolve attention.
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 4,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(4): %v", err)
	}
	if len(f.attention.resolved) != 1 {
		t.Errorf("expected 1 attention resolved at 4 (≥ min), got %d", len(f.attention.resolved))
	}

	// Drop below again → raise again (crossing-based).
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: outingID, ConfirmedCount: 2,
	}); err != nil {
		t.Fatalf("ConfirmParticipation(2) second crossing: %v", err)
	}
	if len(f.attention.raised) != 2 {
		t.Errorf("expected 2 attention raises (two crossings), got %d", len(f.attention.raised))
	}

	// Verify the outing surfaces the count.
	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.ConfirmedCount != 2 {
		t.Errorf("ConfirmedCount = %d, want 2", dbo.ConfirmedCount)
	}
}

// ---- validation / error path tests ----

func TestCreateOuting_ValidationError(t *testing.T) {
	f := newTestOutingFacade()
	if _, err := f.CreateOuting(context.Background(), CreateOutingRequest{}); err == nil {
		t.Error("expected validation error")
	}
}

func TestSetOutingBounds_ValidationError(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.SetOutingBounds(context.Background(), SetOutingBoundsRequest{}); err == nil {
		t.Error("expected validation error")
	}
}

func TestAddOutingOption_EmptyOrganizer(t *testing.T) {
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	if _, err := f.AddOutingOption(context.Background(), "", AddOutingOptionRequest{
		SpotID: "sp1", OutingID: entry.ID, Option: models4togd.OutingOption{Label: "A"},
	}); err == nil {
		t.Error("expected error for empty organizerID")
	}
}

func TestAddOutingOption_NonOrganizerRejected(t *testing.T) {
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	if _, err := f.AddOutingOption(context.Background(), "other-user", AddOutingOptionRequest{
		SpotID: "sp1", OutingID: entry.ID, Option: models4togd.OutingOption{Label: "A"},
	}); err == nil {
		t.Error("expected error when non-organizer adds option")
	}
}

func TestAddOutingOption_WrongPhaseRejected(t *testing.T) {
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	optA := addOption(t, f, "sp1", entry.ID, "org1", models4togd.OutingOption{Label: "A"})
	advanceToVoting(t, f, "sp1", entry.ID, "org1")
	// Advance to Selected.
	_ = f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: entry.ID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optA,
	})
	// Adding option in Selected phase must fail.
	if _, err := f.AddOutingOption(context.Background(), "org1", AddOutingOptionRequest{
		SpotID: "sp1", OutingID: entry.ID, Option: models4togd.OutingOption{Label: "B"},
	}); err == nil {
		t.Error("expected error when adding option in Selected phase")
	}
}

func TestCastVote_ValidationError(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.CastVote(context.Background(), CastVoteRequest{}); err == nil {
		t.Error("expected validation error")
	}
}

func TestCastVote_UnknownOption(t *testing.T) {
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	advanceToVoting(t, f, "sp1", entry.ID, "org1")
	if err := f.CastVote(context.Background(), CastVoteRequest{
		SpotID: "sp1", OutingID: entry.ID, ParticipantID: "p1", OptionID: "no-such-opt",
	}); err == nil {
		t.Error("expected error for vote on unknown option")
	}
}

func TestAdvancePhase_ValidationError(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{}); err == nil {
		t.Error("expected validation error")
	}
}

func TestAdvancePhase_NonOrganizerRejected(t *testing.T) {
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	if err := f.AdvancePhase(context.Background(), "not-org", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: entry.ID, TargetPhase: models4togd.OutingPhaseVoting,
	}); err == nil {
		t.Error("expected error when non-organizer advances phase")
	}
}

func TestAdvancePhase_PrepayError(t *testing.T) {
	f := newTestOutingFacade()
	f.prepay.err = errors.New("prepay failed")
	ctx := context.Background()

	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID
	slotOptID := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{SlotRef: "slot:abc"})
	advanceToVoting(t, f, "sp1", outingID, "org1")
	if err := f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: slotOptID,
	}); err == nil {
		t.Error("expected error when PrepayOfferer fails")
	}
}

func TestConfirmParticipation_ValidationError(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.ConfirmParticipation(context.Background(), ConfirmParticipationRequest{}); err == nil {
		t.Error("expected validation error")
	}
}

func TestConfirmParticipation_NegativeCount(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.ConfirmParticipation(context.Background(), ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: "out1", ConfirmedCount: -1,
	}); err == nil {
		t.Error("expected error for negative confirmed count")
	}
}

func TestAttentionRaiser_RaiseError(t *testing.T) {
	f := newTestOutingFacade()
	f.attention.raiseErr = errors.New("raise failed")
	ctx := context.Background()

	min := 3
	entry := createTestOuting(t, f, "sp1", "org1", &models4togd.OutingBounds{Min: &min})
	outingID := entry.ID

	// Start at 3, drop to 2 → raise error must propagate.
	_ = f.ConfirmParticipation(ctx, ConfirmParticipationRequest{SpotID: "sp1", OutingID: outingID, ConfirmedCount: 3})
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{SpotID: "sp1", OutingID: outingID, ConfirmedCount: 2}); err == nil {
		t.Error("expected error from attention raise failure")
	}
}

func TestRemoveOutingOption_NotInVotingOrDraft(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID
	optA := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "A"})
	advanceToVoting(t, f, "sp1", outingID, "org1")
	_ = f.AdvancePhase(ctx, "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: outingID,
		TargetPhase: models4togd.OutingPhaseSelected, SelectedOptionID: optA,
	})
	if err := f.RemoveOutingOption(ctx, "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: outingID, OptionID: optA,
	}); err == nil {
		t.Error("expected error when removing option in Selected phase")
	}
}

func TestCreateOuting_FullPath(t *testing.T) {
	f := newTestOutingFacade()
	min, max := 2, 10
	entry, err := f.CreateOuting(context.Background(), CreateOutingRequest{
		SpotID:          "sp1",
		OrganizerUserID: "org1",
		Bounds:          &models4togd.OutingBounds{Min: &min, Max: &max},
	})
	if err != nil {
		t.Fatalf("CreateOuting: %v", err)
	}
	if entry.ID == "" {
		t.Error("expected non-empty outing ID")
	}
	// Key should be at the correct path.
	wantPrefix := "spaces/spot~sp1/ext/togethered/outings/"
	if got := entry.Key.String(); len(got) <= len(wantPrefix) || got[:len(wantPrefix)] != wantPrefix {
		t.Errorf("key = %q, expected prefix %q", got, wantPrefix)
	}
	if entry.Data.Phase != models4togd.OutingPhaseDraft {
		t.Errorf("phase = %q, want draft", entry.Data.Phase)
	}
}

// fillIntentRecord fills an intent record with valid data (already defined in pure_functions_test.go
// for the existing facade tests; this helper exists there — we just use it indirectly).
// We do NOT redefine it here — it is declared in pure_functions_test.go.
