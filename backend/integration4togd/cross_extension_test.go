package integration4togd

import (
	"context"
	"testing"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	bookiuscontract "github.com/sneat-co/sneat-ext-contracts/bookius/facade4bookius"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/strongo/decimal"
)

type fakeOutingPayments struct {
	occasionID   string
	participants []string
}

func (f *fakeOutingPayments) OfferPrepay(_ context.Context, occasionID, _ string, participants []string) error {
	f.occasionID = occasionID
	f.participants = participants
	return nil
}

func (f *fakeOutingPayments) CommitToPayShare(_ context.Context, occasionID, _ string) error {
	f.occasionID = occasionID
	return nil
}

func (f *fakeOutingPayments) SuggestGroupSplit(context.Context, string, string) (map[string]money.Amount, money.Amount, error) {
	return map[string]money.Amount{
		"zoe": {Currency: "EUR", Value: decimal.Decimal64p2(1200)},
		"amy": {Currency: "EUR", Value: decimal.Decimal64p2(1100)},
	}, money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(2300)}, nil
}

func (f *fakeOutingPayments) ApplyGroupCover(context.Context, string, string) (money.Amount, error) {
	return money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(2300)}, nil
}

func (f *fakeOutingPayments) MoveToAwaitingProcessor(context.Context, string, string) error {
	return nil
}
func (f *fakeOutingPayments) VendorSpaceForOccasion(context.Context, string) (string, error) {
	return "company~vendor", nil
}
func (f *fakeOutingPayments) CommitmentID(occasionID, userID string) string {
	return occasionID + ":" + userID
}

type fakeVendorBots struct{}

func (fakeVendorBots) ResolveVendorBotBySpace(_ context.Context, vendorSpaceID string) (bookiuscontract.VendorBot, bool, error) {
	if vendorSpaceID != "company~vendor" {
		return bookiuscontract.VendorBot{}, false, nil
	}
	return bookiuscontract.VendorBot{Code: "VendorBot"}, true, nil
}

func TestCrossExtensionPorts(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDB(context.Background(), db)
	payments := new(fakeOutingPayments)
	ConfigureCrossExtensionFactories(
		nil,
		func(dal.DB) OutingPayments { return payments },
		func(dal.DB) bookiuscontract.VendorBotResolver { return fakeVendorBots{} },
	)
	defer ConfigureCrossExtensionFactories(nil, nil, nil)

	offerer := NewPrepayOfferer()
	if err := offerer.OfferPrepay(ctx, facade4togd.PrepayOfferRequest{
		OutingID: "outing", SelectedOptionID: "option", SlotRef: "slot",
		Participants: []facade4togd.PrepayParticipant{{UserID: "u1"}, {UserID: "u2"}},
	}); err != nil {
		t.Fatal(err)
	}
	if payments.occasionID != "outing:option" || len(payments.participants) != 2 {
		t.Fatalf("offer mapped to occasion=%q participants=%v", payments.occasionID, payments.participants)
	}

	lines, total, err := SuggestGroupSplit(ctx, "outing", "option", "payer")
	if err != nil || len(lines) != 2 || lines[0].UserID != "amy" || int64(total.Value) != 2300 {
		t.Fatalf("SuggestGroupSplit = (%+v, %v, %v)", lines, total, err)
	}
	botCode, commitmentID, ok, err := ResolveVendorPaymentTarget(ctx, "outing", "option", "payer")
	if err != nil || !ok || botCode != "VendorBot" || commitmentID != "outing:option:payer" {
		t.Fatalf("ResolveVendorPaymentTarget = (%q, %q, %v, %v)", botCode, commitmentID, ok, err)
	}
}
