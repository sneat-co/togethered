package integration4togd

import (
	"context"
	"testing"

	"github.com/sneat-co/paymentus/backend/paymentus"
)

func TestMoveToAwaitingProcessor(t *testing.T) {
	ctx := context.Background()
	db := seedOffers(t)

	// alice must be committed before she can pay.
	if err := CommitToPayShare(ctx, db, "out1", "opt1", "alice"); err != nil {
		t.Fatalf("CommitToPayShare: %v", err)
	}
	if err := MoveToAwaitingProcessor(ctx, db, "out1", "opt1", "alice"); err != nil {
		t.Fatalf("MoveToAwaitingProcessor: %v", err)
	}
	store := paymentus.NewDalgoCommitmentStore(db)
	occasion := occasionRefForOption("out1", "opt1")
	c, _ := store.GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "alice"))
	if c.Status != paymentus.StatusAwaitingProcessor {
		t.Fatalf("status = %s, want awaiting-processor", c.Status)
	}

	// Idempotent: calling again leaves it at awaiting-processor.
	if err := MoveToAwaitingProcessor(ctx, db, "out1", "opt1", "alice"); err != nil {
		t.Fatalf("idempotent MoveToAwaitingProcessor: %v", err)
	}

	// bob is still only offered (never committed) → cannot pay.
	if err := MoveToAwaitingProcessor(ctx, db, "out1", "opt1", "bob"); err == nil {
		t.Fatal("paying from offered (not committed) must error")
	}
}

func TestCommitmentIDForPayment(t *testing.T) {
	got := CommitmentIDForPayment("out1", "opt1", "alice")
	want := commitmentIDFor(occasionRefForOption("out1", "opt1").ID, "alice")
	if got != want {
		t.Fatalf("CommitmentIDForPayment = %q, want %q", got, want)
	}
}
