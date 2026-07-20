package integration4togd

// prepay_service.go — host-side helpers over the paymentus commitment Service
// and CoverService, used by the outing bot buttons (cmds4togd):
//
//   - CommitToPayShare: advance one participant's commitment offered→committed.
//   - SuggestGroupSplit: preview an equal-share split for the pay-for-everyone
//     flow (SuggestDebts) without persisting anything.
//   - ApplyGroupCover: run CoverService.CoverGroup — mark others covered, update
//     payer share to the group total, and record debts via the DebtRecorder.
//
// These build the paymentus stores/services lazily from the sneat DB, the same
// way adapters4eventiusbot builds eventius stores per request.

import (
	"context"
	"fmt"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/paymentus/backend/paymentus"
)

// prepayIDGen is a no-op IDGenerator: the outing cover/commit flows do not create
// new attention items that need host-generated IDs. The Service requires a
// non-nil IDGenerator; this satisfies the constructor.
type prepayIDGen struct{}

func (prepayIDGen) NewID() string { return "" }

// newPaymentusService builds the paymentus commitment Service over db.
func newPaymentusService(db dal.DB) *paymentus.Service {
	return paymentus.NewService(
		paymentus.NewDalgoCommitmentStore(db),
		paymentus.NewDalgoAttentionStore(db),
		nil, // nil emitter → module uses a no-op emitter
		prepayIDGen{},
	)
}

// CommitToPayShare advances the participant's commitment for (outingID, optionID)
// from offered to committed. The participant is identified by userID; the
// commitment ID is deterministic (see commitmentIDFor). No PaymentProvider is
// registered — committing stays before the stop line, which is legal.
func CommitToPayShare(ctx context.Context, db dal.DB, outingID, optionID, userID string) error {
	occasion := occasionRefForOption(outingID, optionID)
	store := paymentus.NewDalgoCommitmentStore(db)
	commitmentID := commitmentIDFor(occasion.ID, userID)

	c, err := store.GetCommitment(ctx, occasion.Space, commitmentID)
	if err != nil {
		return fmt.Errorf("adapters4togd: CommitToPayShare get commitment: %w", err)
	}
	advanced, err := paymentus.AdvanceCommitment(c, paymentus.StatusCommitted, false, nowUTC())
	if err != nil {
		return fmt.Errorf("adapters4togd: CommitToPayShare advance: %w", err)
	}
	if err = store.SetCommitment(ctx, occasion.Space, advanced); err != nil {
		return fmt.Errorf("adapters4togd: CommitToPayShare persist: %w", err)
	}
	return nil
}

// GroupSplitLine is one participant's suggested equal share in a pay-for-everyone
// preview, addressed by the participant's user ID.
type GroupSplitLine struct {
	UserID string
	Amount money.Amount
}

// SuggestGroupSplit previews the equal-share split for the pay-for-everyone flow:
// the payer covers everyone, and each other participant owes their two-part
// share. It reads the live commitments and runs the pure SuggestDebts math — it
// persists nothing. Returns the per-debtor lines and the payer's group total.
func SuggestGroupSplit(ctx context.Context, db dal.DB, outingID, optionID, payerUserID string) (lines []GroupSplitLine, payerTotal money.Amount, err error) {
	occasion := occasionRefForOption(outingID, optionID)

	terms, err := resolveOccasionTerms(ctx, db, outingID, optionID)
	if err != nil {
		return nil, money.Amount{}, err
	}
	if terms == nil {
		return nil, money.Amount{}, fmt.Errorf("adapters4togd: SuggestGroupSplit: occasion is unpriced")
	}

	store := paymentus.NewDalgoCommitmentStore(db)
	commitments, err := store.ListCommitmentsByOccasion(ctx, occasion)
	if err != nil {
		return nil, money.Amount{}, fmt.Errorf("adapters4togd: SuggestGroupSplit list: %w", err)
	}
	commitments = sortCommitmentsByID(commitments)

	payerCommitmentID := commitmentIDFor(occasion.ID, payerUserID)
	payerIdx := indexOfCommitment(commitments, payerCommitmentID)
	if payerIdx < 0 {
		return nil, money.Amount{}, fmt.Errorf("adapters4togd: SuggestGroupSplit: payer has no commitment")
	}

	debts := paymentus.SuggestDebts(*terms, commitments, payerIdx)
	lines = make([]GroupSplitLine, 0, len(debts))
	for _, d := range debts {
		lines = append(lines, GroupSplitLine{UserID: d.ParticipantRef.ID, Amount: d.Amount})
	}
	payerTotal = terms.Total(len(commitments))
	return lines, payerTotal, nil
}

// ApplyGroupCover runs the real cover: it marks all other offered|committed
// commitments covered, updates the payer's share to the group total, and records
// each covered participant's debt via the DebtRecorder. It returns the payer's
// updated share. debtRecorder may be nil (debts are then skipped).
func ApplyGroupCover(ctx context.Context, db dal.DB, outingID, optionID, payerUserID string, debtRecorder paymentus.DebtRecorder) (payerShare money.Amount, err error) {
	occasion := occasionRefForOption(outingID, optionID)

	terms, err := resolveOccasionTerms(ctx, db, outingID, optionID)
	if err != nil {
		return money.Amount{}, err
	}
	if terms == nil {
		return money.Amount{}, fmt.Errorf("adapters4togd: ApplyGroupCover: occasion is unpriced")
	}

	store := paymentus.NewDalgoCommitmentStore(db)
	commitments, err := store.ListCommitmentsByOccasion(ctx, occasion)
	if err != nil {
		return money.Amount{}, fmt.Errorf("adapters4togd: ApplyGroupCover list: %w", err)
	}
	commitments = sortCommitmentsByID(commitments)

	svc := newPaymentusService(db)
	coverSvc := paymentus.NewCoverService(svc, debtRecorder)

	payerCommitmentID := commitmentIDFor(occasion.ID, payerUserID)
	result, err := coverSvc.CoverGroup(ctx, paymentus.CoverGroupParams{
		OccasionRef:       occasion,
		PayerCommitmentID: payerCommitmentID,
		Terms:             *terms,
		Commitments:       commitments,
		Now:               nowUTC(),
	})
	if err != nil {
		return money.Amount{}, fmt.Errorf("adapters4togd: ApplyGroupCover: %w", err)
	}
	// The payer now covers the whole group: CoverGroup sets the payer commitment's
	// persisted Share to the group total (CoverResult.PayerShare is the payer's own
	// two-part share — a different quantity). Return the group total so the surface
	// can say "you're covering €X".
	for _, c := range result.Commitments {
		if c.ID == payerCommitmentID {
			return c.Share, nil
		}
	}
	return terms.Total(len(commitments)), nil
}

// resolveOccasionTerms resolves the PaymentTerms for an outing option. The slot
// ref is not carried into the callback token (only spot/outing/option), so we
// read the terms directly from the occasion's commitments' terms ref is not
// enough — instead we look up the persisted slot terms via the commitment's
// stored TermsRef.Occasion is the same occasion; the SlotRef → terms mapping is
// keyed by SlotRef in prepay_terms_store.go. Because the callback path does not
// carry the SlotRef, we persist the resolved terms keyed by the OCCASION id at
// offer time as well (see prepay_offerer). Here we resolve by occasion id.
func resolveOccasionTerms(ctx context.Context, db dal.DB, outingID, optionID string) (*paymentus.PaymentTerms, error) {
	occasion := occasionRefForOption(outingID, optionID)
	return resolveSlotTerms(ctx, db, occasionTermsKey(occasion.ID))
}
