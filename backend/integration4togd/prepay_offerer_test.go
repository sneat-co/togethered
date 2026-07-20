package integration4togd

import (
	"context"
	"testing"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/sneat-co/paymentus/backend/paymentus"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/strongo/decimal"
)

func TestNewPrepayOfferer(t *testing.T) {
	if po := NewPrepayOfferer(); po == nil {
		t.Fatal("expected non-nil PrepayOfferer")
	}
}

// escapeRoomTerms is the plan's Friday-evening slot override fixture:
// {perAsset €20, perPerson €15}. For 3 participants total = €20 + €15×3 = €65.
func escapeRoomTerms() paymentus.PaymentTerms {
	return paymentus.PaymentTerms{
		PerAsset:  money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(2000)},
		PerPerson: money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(1500)},
		Prepay:    paymentus.PrepayOptional,
	}
}

func TestPrepayOfferer_UnpricedOptionIsNoOp(t *testing.T) {
	db := dalgo2memory.NewDB()
	po := newPrepayOffererWithDB(db)

	// No slot terms seeded → unpriced → no-op, no error, no commitments.
	req := facade4togd.PrepayOfferRequest{
		OutingID:         "out1",
		SpotID:           "sp1",
		SelectedOptionID: "opt1",
		SlotRef:          "slot:unpriced",
		Participants:     []facade4togd.PrepayParticipant{{UserID: "u1"}, {UserID: "u2"}},
	}
	if err := po.OfferPrepay(context.Background(), req); err != nil {
		t.Fatalf("OfferPrepay (unpriced): %v", err)
	}

	occasion := occasionRefForOption("out1", "opt1")
	store := paymentus.NewDalgoCommitmentStore(db)
	got, err := store.ListCommitmentsByOccasion(context.Background(), occasion)
	if err != nil {
		t.Fatalf("ListCommitmentsByOccasion: %v", err)
	}
	if len(got) != 0 {
		t.Fatalf("unpriced option must create no commitments, got %d", len(got))
	}
}

func TestPrepayOfferer_PricedCreatesOfferedCommitments(t *testing.T) {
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

	occasion := occasionRefForOption("out1", "opt1")
	store := paymentus.NewDalgoCommitmentStore(db)
	got, err := store.ListCommitmentsByOccasion(ctx, occasion)
	if err != nil {
		t.Fatalf("ListCommitmentsByOccasion: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 offered commitments, got %d", len(got))
	}

	// Two-part shares for {2000, 1500}, n=3: perPerson 1500 + splitEqually(2000,3).
	// 2000/3 = 666 r2 → [667, 667, 666]; shares = [2167, 2167, 2166]; Σ = 6500 (€65).
	var sum int64
	for _, c := range got {
		if c.Status != paymentus.StatusOffered {
			t.Errorf("commitment %s status = %q, want offered", c.ID, c.Status)
		}
		if c.Terms.Occasion.ID != occasion.ID {
			t.Errorf("commitment %s occasion = %q, want %q", c.ID, c.Terms.Occasion.ID, occasion.ID)
		}
		if c.Participant.Kind != participantKindUser {
			t.Errorf("commitment %s participant kind = %q, want user", c.ID, c.Participant.Kind)
		}
		sum += int64(c.Share.Value)
	}
	if sum != 6500 {
		t.Errorf("sum of shares = %d cents, want 6500 (€65 total)", sum)
	}

	// Deterministic commitment IDs so buttons can address them.
	if _, err := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "alice")); err != nil {
		t.Errorf("expected deterministic commitment for alice: %v", err)
	}
}
