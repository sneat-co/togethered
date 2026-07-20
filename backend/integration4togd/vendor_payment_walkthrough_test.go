package integration4togd

import (
	"context"
	"testing"

	"github.com/sneat-co/paymentus/backend/paymentus"
)

// TestVendorPayment_prepareWalkthrough covers the Togethered-owned portion of
// the vendor-payment flow. Transport-specific deep-link encoding and vendor-bot
// settlement are tested by their owning bot/host packages.
func TestVendorPayment_prepareWalkthrough(t *testing.T) {
	ctx := context.Background()
	db := seedVendorOffers(t)
	bookius := registerVendorBot(t, db, "AcmeEscapeBot", testVendorSpace)

	if err := CommitToPayShare(ctx, db, "out2", "opt2", "alice"); err != nil {
		t.Fatalf("commit: %v", err)
	}
	code, commitmentID, ok, err := ResolveVendorPaymentTarget(ctx, db, bookius, "out2", "opt2", "alice")
	if err != nil || !ok {
		t.Fatalf("ResolveVendorPaymentTarget = (%q, %q, %v, %v)", code, commitmentID, ok, err)
	}
	if code != "AcmeEscapeBot" || commitmentID != "out2:opt2:alice" {
		t.Fatalf("payment target = (%q, %q)", code, commitmentID)
	}
	if err = MoveToAwaitingProcessor(ctx, db, "out2", "opt2", "alice"); err != nil {
		t.Fatalf("MoveToAwaitingProcessor: %v", err)
	}

	store := paymentus.NewDalgoCommitmentStore(db)
	occasion := occasionRefForOption("out2", "opt2")
	commitment, err := store.GetCommitment(ctx, occasion.Space, commitmentID)
	if err != nil {
		t.Fatalf("get commitment: %v", err)
	}
	if commitment.Status != paymentus.StatusAwaitingProcessor {
		t.Fatalf("status = %s, want awaiting-processor", commitment.Status)
	}
}
