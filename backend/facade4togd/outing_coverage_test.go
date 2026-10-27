package facade4togd

// outing_coverage_test.go — additional tests to hit uncovered branches in
// outing_facade.go and reach the ≥98.7% facade coverage floor.

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

// newMockOutingFacade builds an OutingFacade over a mock DB that runs
// read-write transaction workers against the given mock transaction.
func newMockOutingFacade(t *testing.T, mockTx *mock_dal.MockReadwriteTransaction) *testOutingFacade {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockBackend := mock_dal.NewMockBackend(ctrl)
	mockBackend.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
	mockBackend.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			return worker(ctx, mockTx)
		}).AnyTimes()
	prepay := &fakePrepay{}
	attention := &fakeAttention{}
	mockDB := dal.NewDB(mockBackend)
	return &testOutingFacade{
		OutingFacade: NewOutingFacade(mockDB, prepay, attention),
		db:           mockDB,
		prepay:       prepay,
		attention:    attention,
	}
}

// fillOutingRecord marks an outing record as found and fills it with minimal
// valid data matching the given spotID and organizerID.
func fillOutingRecord(r record.Record, spotID, organizerID string, phase models4togd.OutingPhase, options map[string]*models4togd.OutingOption) {
	r.SetError(nil)
	if dbo, ok := r.Data().(*models4togd.OutingDbo); ok {
		dbo.SpotID = spotID
		dbo.OrganizerUserID = organizerID
		dbo.Phase = phase
		dbo.Options = options
	}
}

// ---- CreateOuting coverage: missing fields and insert error ----

func TestCreateOuting_MissingOrganizerUserID(t *testing.T) {
	f := newTestOutingFacade()
	if _, err := f.CreateOuting(context.Background(), CreateOutingRequest{SpotID: "sp1"}); err == nil {
		t.Error("expected validation error for missing organizerUserID")
	}
}

func TestCreateOuting_InvalidBounds(t *testing.T) {
	f := newTestOutingFacade()
	min, max := 5, 2
	if _, err := f.CreateOuting(context.Background(), CreateOutingRequest{
		SpotID:          "sp1",
		OrganizerUserID: "org1",
		Bounds:          &models4togd.OutingBounds{Min: &min, Max: &max},
	}); err == nil {
		t.Error("expected validation error for min > max bounds")
	}
}

func TestCreateOuting_InsertError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("insert error"))
	f := newMockOutingFacade(t, mockTx)
	if _, err := f.CreateOuting(context.Background(), CreateOutingRequest{
		SpotID: "sp1", OrganizerUserID: "org1",
	}); err == nil {
		t.Error("expected error from Insert failure")
	}
}

// ---- SetOutingBounds coverage: missing outingID, invalid bounds, get error ----

func TestSetOutingBounds_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.SetOutingBounds(context.Background(), SetOutingBoundsRequest{SpotID: "sp1"}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestSetOutingBounds_InvalidBounds(t *testing.T) {
	f := newTestOutingFacade()
	min, max := 5, 2
	if err := f.SetOutingBounds(context.Background(), SetOutingBoundsRequest{
		SpotID: "sp1", OutingID: "out1",
		Bounds: &models4togd.OutingBounds{Min: &min, Max: &max},
	}); err == nil {
		t.Error("expected validation error for invalid bounds")
	}
}

func TestSetOutingBounds_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if err := f.SetOutingBounds(context.Background(), SetOutingBoundsRequest{
		SpotID: "sp1", OutingID: "out1",
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

// ---- AddOutingOption coverage: missing outingID, get error ----

func TestAddOutingOption_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if _, err := f.AddOutingOption(context.Background(), "org1", AddOutingOptionRequest{
		SpotID: "sp1", Option: models4togd.OutingOption{Label: "A"},
	}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestAddOutingOption_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if _, err := f.AddOutingOption(context.Background(), "org1", AddOutingOptionRequest{
		SpotID: "sp1", OutingID: "out1", Option: models4togd.OutingOption{Label: "A"},
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

// ---- RemoveOutingOption coverage: missing fields, empty organizer, get error, non-organizer ----

func TestRemoveOutingOption_MissingSpotID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.RemoveOutingOption(context.Background(), "org1", RemoveOutingOptionRequest{
		OutingID: "out1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected validation error for missing spotID")
	}
}

func TestRemoveOutingOption_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.RemoveOutingOption(context.Background(), "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestRemoveOutingOption_MissingOptionID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.RemoveOutingOption(context.Background(), "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: "out1",
	}); err == nil {
		t.Error("expected validation error for missing optionID")
	}
}

func TestRemoveOutingOption_EmptyOrganizer(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.RemoveOutingOption(context.Background(), "", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: "out1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected error for empty organizerUserID")
	}
}

func TestRemoveOutingOption_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if err := f.RemoveOutingOption(context.Background(), "org1", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: "out1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

func TestRemoveOutingOption_NonOrganizerRejected(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			fillOutingRecord(r, "sp1", "org1", models4togd.OutingPhaseDraft, nil)
			return nil
		})
	f := newMockOutingFacade(t, mockTx)
	if err := f.RemoveOutingOption(context.Background(), "not-org", RemoveOutingOptionRequest{
		SpotID: "sp1", OutingID: "out1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected error when non-organizer removes option")
	}
}

// ---- CastVote coverage: missing fields ----

func TestCastVote_MissingSpotID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.CastVote(context.Background(), CastVoteRequest{
		OutingID: "out1", ParticipantID: "p1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected validation error for missing spotID")
	}
}

func TestCastVote_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.CastVote(context.Background(), CastVoteRequest{
		SpotID: "sp1", ParticipantID: "p1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestCastVote_MissingParticipantID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.CastVote(context.Background(), CastVoteRequest{
		SpotID: "sp1", OutingID: "out1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected validation error for missing participantID")
	}
}

func TestCastVote_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if err := f.CastVote(context.Background(), CastVoteRequest{
		SpotID: "sp1", OutingID: "out1", ParticipantID: "p1", OptionID: "opt1",
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

// ---- AdvancePhase coverage: missing fields, get error, empty organizer ----

func TestAdvancePhase_MissingSpotID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		OutingID: "out1", TargetPhase: models4togd.OutingPhaseVoting,
	}); err == nil {
		t.Error("expected validation error for missing spotID")
	}
}

func TestAdvancePhase_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		SpotID: "sp1", TargetPhase: models4togd.OutingPhaseVoting,
	}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestAdvancePhase_BadTargetPhase(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: "out1", TargetPhase: "limbo",
	}); err == nil {
		t.Error("expected validation error for unknown targetPhase")
	}
}

func TestAdvancePhase_EmptyOrganizer(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.AdvancePhase(context.Background(), "", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: "out1", TargetPhase: models4togd.OutingPhaseVoting,
	}); err == nil {
		t.Error("expected error for empty organizerUserID")
	}
}

func TestAdvancePhase_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: "out1", TargetPhase: models4togd.OutingPhaseVoting,
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

func TestAdvancePhase_DraftTargetIsReleased(t *testing.T) {
	// Draft → Released is illegal; validates the bad-target-phase path.
	f := newTestOutingFacade()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	if err := f.AdvancePhase(context.Background(), "org1", AdvancePhaseRequest{
		SpotID: "sp1", OutingID: entry.ID, TargetPhase: models4togd.OutingPhaseReleased,
	}); err == nil {
		t.Error("expected error for illegal Draft→Released transition")
	}
}

// ---- ConfirmParticipation coverage: get error, resolve-attention error ----

func TestConfirmParticipation_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))
	f := newMockOutingFacade(t, mockTx)
	if err := f.ConfirmParticipation(context.Background(), ConfirmParticipationRequest{
		SpotID: "sp1", OutingID: "out1", ConfirmedCount: 3,
	}); err == nil {
		t.Error("expected error from Get failure")
	}
}

func TestConfirmParticipation_MissingOutingID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.ConfirmParticipation(context.Background(), ConfirmParticipationRequest{
		SpotID: "sp1",
	}); err == nil {
		t.Error("expected validation error for missing outingID")
	}
}

func TestConfirmParticipation_MissingSpotID(t *testing.T) {
	f := newTestOutingFacade()
	if err := f.ConfirmParticipation(context.Background(), ConfirmParticipationRequest{
		OutingID: "out1", ConfirmedCount: 3,
	}); err == nil {
		t.Error("expected validation error for missing spotID")
	}
}

func TestAttentionRaiser_ResolveError(t *testing.T) {
	f := newTestOutingFacade()
	f.attention.resolveErr = errors.New("resolve failed")
	ctx := context.Background()

	min := 3
	entry := createTestOuting(t, f, "sp1", "org1", &models4togd.OutingBounds{Min: &min})
	outingID := entry.ID

	// Start at 3, drop to 2 → raise (no raise error here).
	_ = f.ConfirmParticipation(ctx, ConfirmParticipationRequest{SpotID: "sp1", OutingID: outingID, ConfirmedCount: 3})
	_ = f.ConfirmParticipation(ctx, ConfirmParticipationRequest{SpotID: "sp1", OutingID: outingID, ConfirmedCount: 2})

	// Recover to 4 → resolve fails.
	if err := f.ConfirmParticipation(ctx, ConfirmParticipationRequest{SpotID: "sp1", OutingID: outingID, ConfirmedCount: 4}); err == nil {
		t.Error("expected error from attention resolve failure")
	}
}

// TestCastVoteUpdate_UpdateCalled tests the Update path in CastVote (via real DB).
func TestCastVoteUpdate_UpdateCalled(t *testing.T) {
	// The existing AC test already exercises Update via the full path;
	// this verifies we get a different branch: initial nil Votes map filled first.
	f := newTestOutingFacade()
	ctx := context.Background()
	entry := createTestOuting(t, f, "sp1", "org1", nil)
	outingID := entry.ID
	optA := addOption(t, f, "sp1", outingID, "org1", models4togd.OutingOption{Label: "A"})
	advanceToVoting(t, f, "sp1", outingID, "org1")

	// First vote — initialises the nil map and calls Update.
	if err := f.CastVote(ctx, CastVoteRequest{
		SpotID: "sp1", OutingID: outingID, ParticipantID: "p-new", OptionID: optA,
	}); err != nil {
		t.Fatalf("CastVote with nil Votes: %v", err)
	}
	dbo := getOuting(t, f, "sp1", outingID)
	if dbo.Votes["p-new"] != optA {
		t.Errorf("vote not persisted: %v", dbo.Votes)
	}
}
