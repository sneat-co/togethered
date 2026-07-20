package integration4togd

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/bookius/backend/facade4bookius"
	"github.com/sneat-co/paymentus/backend/paymentus"
	"github.com/sneat-co/togethered/backend/facade4togd"
)

const testVendorSpace = "company~acme"

// seedVendorOffers seeds a priced, vendor-linked outing (out2/opt2) with three
// offered participants and returns the db.
func seedVendorOffers(t *testing.T) dal.DB {
	t.Helper()
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	const slotRef = "slot:acme-escape-friday"
	if err := SetSlotTermsWithVendor(ctx, db, slotRef, escapeRoomTerms(), testVendorSpace); err != nil {
		t.Fatalf("SetSlotTermsWithVendor: %v", err)
	}
	po := newPrepayOffererWithDB(db)
	req := facade4togd.PrepayOfferRequest{
		OutingID: "out2", SpotID: "sp2", SelectedOptionID: "opt2", SlotRef: slotRef,
		Participants: []facade4togd.PrepayParticipant{{UserID: "alice"}, {UserID: "bob"}, {UserID: "carol"}},
	}
	if err := po.OfferPrepay(ctx, req); err != nil {
		t.Fatalf("OfferPrepay: %v", err)
	}
	return db
}

func registerVendorBot(t *testing.T, db dal.DB, code, space string) *facade4bookius.Facade {
	t.Helper()
	f := facade4bookius.NewFacade(db, facade4bookius.Options{})
	if err := f.RegisterVendorBot(context.Background(), facade4bookius.RegisterVendorBotRequest{
		Code: code, Title: code, BotTokenRef: "bt", ProviderTokenRef: "pt", VendorSpaceID: space,
	}); err != nil {
		t.Fatalf("RegisterVendorBot: %v", err)
	}
	return f
}

func TestResolveVendorPaymentTarget(t *testing.T) {
	ctx := context.Background()
	db := seedVendorOffers(t)
	bookius := registerVendorBot(t, db, "AcmeEscapeBot", testVendorSpace)

	// alice commits, then pays.
	if err := CommitToPayShare(ctx, db, "out2", "opt2", "alice"); err != nil {
		t.Fatalf("CommitToPayShare: %v", err)
	}
	code, commitmentID, ok, err := ResolveVendorPaymentTarget(ctx, db, bookius, "out2", "opt2", "alice")
	if err != nil {
		t.Fatalf("ResolveVendorPaymentTarget: %v", err)
	}
	if !ok {
		t.Fatal("expected a payment target for a vendor-linked outing")
	}
	if code != "AcmeEscapeBot" || commitmentID != "out2:opt2:alice" {
		t.Fatalf("payment target = (%q, %q)", code, commitmentID)
	}
	// Resolving the target must not advance payment state; bot delivery validates
	// its link before crossing the stop line.
	occasion := occasionRefForOption("out2", "opt2")
	c, _ := paymentus.NewDalgoCommitmentStore(db).GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "alice"))
	if c.Status != paymentus.StatusCommitted {
		t.Fatalf("status = %s, want committed", c.Status)
	}
}

func TestResolveVendorPaymentTarget_noVendorBot(t *testing.T) {
	ctx := context.Background()
	db := seedVendorOffers(t) // vendor space linked, but no bot registered for it
	bookius := facade4bookius.NewFacade(db, facade4bookius.Options{})
	if err := CommitToPayShare(ctx, db, "out2", "opt2", "alice"); err != nil {
		t.Fatal(err)
	}
	_, _, ok, err := ResolveVendorPaymentTarget(ctx, db, bookius, "out2", "opt2", "alice")
	if err != nil {
		t.Fatalf("ResolveVendorPaymentTarget: %v", err)
	}
	if ok {
		t.Fatal("no registered vendor bot → ok=false (no pay button)")
	}
	// And the commitment must NOT have advanced (no place to pay).
	occasion := occasionRefForOption("out2", "opt2")
	c, _ := paymentus.NewDalgoCommitmentStore(db).GetCommitment(ctx, occasion.Space, commitmentIDFor(occasion.ID, "alice"))
	if c.Status == paymentus.StatusAwaitingProcessor {
		t.Fatal("must not advance to the stop line when there's no vendor bot")
	}
}

func TestResolveVendorPaymentTarget_noVendorSpace(t *testing.T) {
	ctx := context.Background()
	db := seedOffers(t) // seeds out1/opt1 with NO vendor space (plain SetSlotTerms)
	bookius := registerVendorBot(t, db, "AcmeEscapeBot", testVendorSpace)
	if err := CommitToPayShare(ctx, db, "out1", "opt1", "alice"); err != nil {
		t.Fatal(err)
	}
	_, _, ok, err := ResolveVendorPaymentTarget(ctx, db, bookius, "out1", "opt1", "alice")
	if err != nil {
		t.Fatalf("ResolveVendorPaymentTarget: %v", err)
	}
	if ok {
		t.Fatal("occasion with no linked vendor space → ok=false")
	}
}
