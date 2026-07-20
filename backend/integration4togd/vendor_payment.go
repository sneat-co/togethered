package integration4togd

// vendor_payment.go — the ToGethered → vendor-bot payment handoff
// (vendor-payment-bots Step 4, ADR 0010). When a participant is ready to pay
// their share to the vendor, ToGethered:
//   1. advances their PrepayCommitment committed → awaiting-processor (the stop
//      line — no provider needed for this transition), then
//   2. deep-links them into the vendor's own hosted payment bot
//      (t.me/<VendorBot>?start=<ref>), where the invoice is raised against the
//      vendor's own Stripe and the successful_payment crosses the stop line to
//      paid.
//
// The redirect back to @togetheredbot after paying is navigation only;
// settlement is the server-side successful_payment in the vendor bot.

import (
	"context"
	"errors"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/bookius/backend/facade4bookius"
	"github.com/sneat-co/paymentus/backend/paymentus"
)

// MoveToAwaitingProcessor advances the participant's commitment for
// (outingID, optionID) from committed to awaiting-processor — the stop line,
// where the vendor-bot invoice is raised. This transition is NOT beyond the
// stop line, so it needs no registered provider. It is idempotent: a
// commitment already at awaiting-processor (or paid) is left unchanged.
func MoveToAwaitingProcessor(ctx context.Context, db dal.DB, outingID, optionID, userID string) error {
	occasion := occasionRefForOption(outingID, optionID)
	store := paymentus.NewDalgoCommitmentStore(db)
	commitmentID := commitmentIDFor(occasion.ID, userID)

	c, err := store.GetCommitment(ctx, occasion.Space, commitmentID)
	if err != nil {
		return fmt.Errorf("adapters4togd: MoveToAwaitingProcessor get: %w", err)
	}
	switch c.Status {
	case paymentus.StatusAwaitingProcessor, paymentus.StatusPaid:
		return nil // already at/past the stop line — idempotent
	case paymentus.StatusCommitted:
		// fall through to advance
	default:
		return fmt.Errorf("adapters4togd: cannot pay from status %s (must be committed)", c.Status)
	}
	advanced, err := paymentus.AdvanceCommitment(c, paymentus.StatusAwaitingProcessor, false, nowUTC())
	if err != nil {
		return fmt.Errorf("adapters4togd: MoveToAwaitingProcessor advance: %w", err)
	}
	if err = store.SetCommitment(ctx, occasion.Space, advanced); err != nil {
		return fmt.Errorf("adapters4togd: MoveToAwaitingProcessor persist: %w", err)
	}
	return nil
}

// CommitmentIDForPayment exposes the deterministic commitment ID for a
// participant on an outing option, for building the pay deep link.
func CommitmentIDForPayment(outingID, optionID, userID string) string {
	return commitmentIDFor(occasionRefForOption(outingID, optionID).ID, userID)
}

// resolveVendorBotCode resolves the vendor payment bot serving an outing
// option: occasion -> vendor business space (mirrored at offer time) ->
// bookius GetVendorBotBySpace. Returns ok=false (no error) when the occasion
// has no linked vendor space or no enabled vendor bot is registered for it, so
// the caller shows no pay button.
func resolveVendorBotCode(ctx context.Context, db dal.DB, bookius *facade4bookius.Facade, outingID, optionID string) (code string, ok bool, err error) {
	occasion := occasionRefForOption(outingID, optionID)
	vendorSpace, err := getSlotVendorSpace(ctx, db, occasionTermsKey(occasion.ID))
	if err != nil {
		return "", false, err
	}
	if vendorSpace == "" {
		return "", false, nil // this occasion isn't linked to a vendor business
	}
	bot, err := bookius.GetVendorBotBySpace(ctx, vendorSpace)
	if err != nil {
		if errors.Is(err, facade4bookius.ErrVendorBotNotFound) {
			return "", false, nil // no vendor bot registered for the business (yet)
		}
		return "", false, err
	}
	return bot.Code, true, nil
}

// ResolveVendorPaymentTarget returns the vendor bot code plus the commitment
// ID without changing payment state. Bot delivery first validates/builds its
// platform link and only then calls MoveToAwaitingProcessor, so an unencodable
// target can never strand a commitment at the stop line.
func ResolveVendorPaymentTarget(ctx context.Context, db dal.DB, bookius *facade4bookius.Facade, outingID, optionID, userID string) (vendorBotCode, commitmentID string, ok bool, err error) {
	code, ok, err := resolveVendorBotCode(ctx, db, bookius, outingID, optionID)
	if err != nil || !ok {
		return "", "", false, err
	}
	commitmentID = CommitmentIDForPayment(outingID, optionID, userID)
	return code, commitmentID, true, nil
}
