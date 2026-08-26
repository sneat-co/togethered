package integration4togd

import (
	"context"
	"fmt"
	"sort"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	bookiuscontract "github.com/sneat-co/sneat-ext-contracts/bookius/facade4bookius"
	calendariuscontract "github.com/sneat-co/sneat-ext-contracts/calendarius/facade4calendarius"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/facade4togd"
)

// OutingPayments is Togethered's consumer-owned port to generic Paymentus
// occasion-payment behavior. Its signatures use only primitives and shared
// money values, so Paymentus can satisfy it without importing Togethered.
type OutingPayments interface {
	OfferPrepay(ctx context.Context, occasionID, termsRef string, participantUserIDs []string) error
	CommitToPayShare(ctx context.Context, occasionID, userID string) error
	SuggestGroupSplit(ctx context.Context, occasionID, payerUserID string) (map[string]money.Amount, money.Amount, error)
	ApplyGroupCover(ctx context.Context, occasionID, payerUserID string) (money.Amount, error)
	MoveToAwaitingProcessor(ctx context.Context, occasionID, userID string) error
	VendorSpaceForOccasion(ctx context.Context, occasionID string) (string, error)
	CommitmentID(occasionID, userID string) string
}

var (
	recurringHappeningsFactory func(dal.DB) calendariuscontract.RecurringHappeningsFacade
	outingPaymentsFactory      func(dal.DB) OutingPayments
	vendorBotResolverFactory   func(dal.DB) bookiuscontract.VendorBotResolver
)

// ConfigureCrossExtensionFactories binds provider implementations at the
// executable composition root. Togethered never imports those implementations.
func ConfigureCrossExtensionFactories(
	recurring func(dal.DB) calendariuscontract.RecurringHappeningsFacade,
	payments func(dal.DB) OutingPayments,
	vendorBots func(dal.DB) bookiuscontract.VendorBotResolver,
) {
	recurringHappeningsFactory = recurring
	outingPaymentsFactory = payments
	vendorBotResolverFactory = vendorBots
}

func occasionIDForOption(outingID, optionID string) string { return outingID + ":" + optionID }

func configuredOutingPayments(db dal.DB) (OutingPayments, error) {
	if outingPaymentsFactory == nil {
		return nil, fmt.Errorf("togethered: outing payments factory is not configured")
	}
	return outingPaymentsFactory(db), nil
}

type prepayOfferer struct{}

// NewPrepayOfferer returns the Togethered port adapter to configured Paymentus behavior.
func NewPrepayOfferer() facade4togd.PrepayOfferer { return prepayOfferer{} }

func (prepayOfferer) OfferPrepay(ctx context.Context, req facade4togd.PrepayOfferRequest) error {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return err
	}
	payments, err := configuredOutingPayments(db)
	if err != nil {
		return err
	}
	participants := make([]string, len(req.Participants))
	for i := range req.Participants {
		participants[i] = req.Participants[i].UserID
	}
	return payments.OfferPrepay(ctx, occasionIDForOption(req.OutingID, req.SelectedOptionID), req.SlotRef, participants)
}

func withOutingPayments(ctx context.Context, fn func(OutingPayments) error) error {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return err
	}
	payments, err := configuredOutingPayments(db)
	if err != nil {
		return err
	}
	return fn(payments)
}

// CommitToPayShare commits one participant's offered share.
func CommitToPayShare(ctx context.Context, outingID, optionID, userID string) error {
	return withOutingPayments(ctx, func(payments OutingPayments) error {
		return payments.CommitToPayShare(ctx, occasionIDForOption(outingID, optionID), userID)
	})
}

// GroupSplitLine is one participant's suggested share in a group cover.
type GroupSplitLine struct {
	UserID string
	Amount money.Amount
}

// SuggestGroupSplit returns deterministic, user-sorted split lines.
func SuggestGroupSplit(ctx context.Context, outingID, optionID, payerUserID string) (lines []GroupSplitLine, payerTotal money.Amount, err error) {
	err = withOutingPayments(ctx, func(payments OutingPayments) error {
		var amounts map[string]money.Amount
		amounts, payerTotal, err = payments.SuggestGroupSplit(ctx, occasionIDForOption(outingID, optionID), payerUserID)
		if err != nil {
			return err
		}
		userIDs := make([]string, 0, len(amounts))
		for userID := range amounts {
			userIDs = append(userIDs, userID)
		}
		sort.Strings(userIDs)
		lines = make([]GroupSplitLine, 0, len(userIDs))
		for _, userID := range userIDs {
			lines = append(lines, GroupSplitLine{UserID: userID, Amount: amounts[userID]})
		}
		return nil
	})
	return
}

// ApplyGroupCover confirms a payer covering the selected outing option.
func ApplyGroupCover(ctx context.Context, outingID, optionID, payerUserID string) (share money.Amount, err error) {
	err = withOutingPayments(ctx, func(payments OutingPayments) error {
		share, err = payments.ApplyGroupCover(ctx, occasionIDForOption(outingID, optionID), payerUserID)
		return err
	})
	return
}

// MoveToAwaitingProcessor advances a committed share to the provider stop line.
func MoveToAwaitingProcessor(ctx context.Context, outingID, optionID, userID string) error {
	return withOutingPayments(ctx, func(payments OutingPayments) error {
		return payments.MoveToAwaitingProcessor(ctx, occasionIDForOption(outingID, optionID), userID)
	})
}

// ResolveVendorPaymentTarget resolves a vendor bot through the public Bookius
// contract and returns the opaque Paymentus commitment id.
func ResolveVendorPaymentTarget(ctx context.Context, outingID, optionID, userID string) (vendorBotCode, commitmentID string, ok bool, err error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return "", "", false, err
	}
	payments, err := configuredOutingPayments(db)
	if err != nil {
		return "", "", false, err
	}
	vendorSpaceID, err := payments.VendorSpaceForOccasion(ctx, occasionIDForOption(outingID, optionID))
	if err != nil || vendorSpaceID == "" {
		return "", "", false, err
	}
	if vendorBotResolverFactory == nil {
		return "", "", false, fmt.Errorf("togethered: vendor bot resolver factory is not configured")
	}
	bot, ok, err := vendorBotResolverFactory(db).ResolveVendorBotBySpace(ctx, vendorSpaceID)
	if err != nil || !ok {
		return "", "", false, err
	}
	return bot.Code, payments.CommitmentID(occasionIDForOption(outingID, optionID), userID), true, nil
}
