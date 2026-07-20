package integration4togd

import (
	"context"
	"testing"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/paymentus/backend/paymentus"
	"github.com/sneat-co/togethered/backend/facade4togd"
)

// seedOffers seeds three offered commitments for the escape-room fixture and
// returns the db. Payer/participants: alice, bob, carol.
func seedOffers(t *testing.T) dal.DB {
	t.Helper()
	ctx := context.Background()
	db := dalgo2memory.NewDB()

	const slotRef = "slot:escape-room-friday"
	if err := SetSlotTerms(ctx, db, slotRef, escapeRoomTerms()); err != nil {
		t.Fatalf("SetSlotTerms: %v", err)
	}

	po := newPrepayOffererWithDB(db)
	req := facade4togd.PrepayOfferRequest{
		OutingID:         "out1",
		SpotID:           "sp1",
		SelectedOptionID: "opt1",
		SlotRef:          slotRef,
		Participants: []facade4togd.PrepayParticipant{
			{UserID: "alice"}, {UserID: "bob"}, {UserID: "carol"},
		},
	}
	if err := po.OfferPrepay(ctx, req); err != nil {
		t.Fatalf("OfferPrepay: %v", err)
	}
	return db
}

func TestCommitToPayShare_AdvancesOfferedToCommitted(t *testing.T) {
	ctx := context.Background()
	db := seedOffers(t)

	if err := CommitToPayShare(ctx, db, "out1", "opt1", "bob"); err != nil {
		t.Fatalf("CommitToPayShare: %v", err)
	}

	occasion := occasionRefForOption("out1", "opt1")
	store := paymentus.NewDalgoCommitmentStore(db)
	c, err := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "bob"))
	if err != nil {
		t.Fatalf("GetCommitment: %v", err)
	}
	if c.Status != paymentus.StatusCommitted {
		t.Errorf("bob status = %q, want committed", c.Status)
	}

	// The others remain offered.
	for _, u := range []string{"alice", "carol"} {
		other, _ := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, u))
		if other.Status != paymentus.StatusOffered {
			t.Errorf("%s status = %q, want offered", u, other.Status)
		}
	}
}

func TestSuggestGroupSplit_EqualShares(t *testing.T) {
	ctx := context.Background()
	db := seedOffers(t)

	lines, payerTotal, err := SuggestGroupSplit(ctx, db, "out1", "opt1", "alice")
	if err != nil {
		t.Fatalf("SuggestGroupSplit: %v", err)
	}
	// Payer covers the whole group total €65.
	if int64(payerTotal.Value) != 6500 {
		t.Errorf("payerTotal = %d cents, want 6500", int64(payerTotal.Value))
	}
	// Two debtors (bob, carol), payer excluded.
	if len(lines) != 2 {
		t.Fatalf("expected 2 debt lines, got %d", len(lines))
	}
	var sum int64
	for _, l := range lines {
		if l.UserID == "alice" {
			t.Errorf("payer alice must not appear as a debtor")
		}
		sum += int64(l.Amount.Value)
	}
	// Debts = covered participants' two-part shares. shares=[2167,2167,2166];
	// alice(idx0)=2167 excluded; bob+carol = 2167+2166 = 4333.
	if sum != 4333 {
		t.Errorf("sum of debts = %d cents, want 4333", sum)
	}
}

// recordingDebtRecorder captures RecordDebt calls for the cover flow test.
type recordingDebtRecorder struct {
	recorded []paymentus.RecordDebtRequest
}

func (r *recordingDebtRecorder) RecordDebt(_ context.Context, req paymentus.RecordDebtRequest) (paymentus.DebtRecordRef, error) {
	r.recorded = append(r.recorded, req)
	return paymentus.DebtRecordRef{ID: "debt-" + req.DebtorRef.ID}, nil
}

func (r *recordingDebtRecorder) CancelDebt(_ context.Context, _ paymentus.DebtRecordRef) error {
	return nil
}

func TestApplyGroupCover_CoversAndRecordsDebts(t *testing.T) {
	ctx := context.Background()
	db := seedOffers(t)
	rec := &recordingDebtRecorder{}

	payerShare, err := ApplyGroupCover(ctx, db, "out1", "opt1", "alice", rec)
	if err != nil {
		t.Fatalf("ApplyGroupCover: %v", err)
	}
	if int64(payerShare.Value) != 6500 {
		t.Errorf("payerShare = %d cents, want 6500 (group total €65)", int64(payerShare.Value))
	}

	// Debts recorded for the two covered participants (bob, carol).
	if len(rec.recorded) != 2 {
		t.Fatalf("expected 2 recorded debts, got %d", len(rec.recorded))
	}
	for _, r := range rec.recorded {
		if r.PayerRef.ID != "alice" {
			t.Errorf("debt payer = %q, want alice", r.PayerRef.ID)
		}
		if r.DebtorRef.ID == "alice" {
			t.Error("payer must not be a debtor")
		}
	}

	// Covered commitments moved to covered; payer share updated to group total.
	occasion := occasionRefForOption("out1", "opt1")
	store := paymentus.NewDalgoCommitmentStore(db)
	for _, u := range []string{"bob", "carol"} {
		c, _ := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, u))
		if c.Status != paymentus.StatusCovered {
			t.Errorf("%s status = %q, want covered", u, c.Status)
		}
		if c.CoveredBy != commitmentIDFor(occasion.ID, "alice") {
			t.Errorf("%s coveredBy = %q, want alice's commitment", u, c.CoveredBy)
		}
	}
	payer, _ := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "alice"))
	if int64(payer.Share.Value) != 6500 {
		t.Errorf("payer share = %d cents, want 6500", int64(payer.Share.Value))
	}
}

func TestApplyGroupCover_UnpricedErrors(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB() // no offers, no terms
	_, err := ApplyGroupCover(ctx, db, "outX", "optX", "alice", nil)
	if err == nil {
		t.Fatal("expected error for unpriced/absent occasion")
	}
}

var _ = money.CurrencyEUR // keep money import if fixtures move
