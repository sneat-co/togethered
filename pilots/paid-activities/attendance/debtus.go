package attendance

import (
	"context"
	"errors"
	"strconv"
	"time"

	debt "github.com/sneat-co/sneat-ext-contracts/debtus/contract4debtus"
)

// An injected Debtus provider must enforce authenticated source and party
// authority. No provider credentials or implementation imports belong here.
type Provider interface {
	ReconcileSourceObligations(context.Context, debt.ReconcileSourceObligationsRequest) (debt.ReconcileSourceObligationsResult, error)
	debt.SourceObligationRepayments
}

type Applied struct {
	Charge       Charge
	ObligationID string
}

var ErrUnconfirmed = errors.New("Debtus did not confirm the requested operation")

func (c Charge) source() debt.SourceRef {
	return debt.SourceRef{Namespace: "togethered", SpaceID: c.Space, RecordID: c.Key}
}

// Each component has its own immutable source. Never replay a changed
// amount over an applied receipt or manufacture a repayment on cancellation.
func (c Charge) Post(ctx context.Context, p Provider) (Applied, error) {
	line := debt.ObligationLine{LineID: "fee", Currency: "EUR", AmountMinor: c.Minor, Debtor: debt.ContactRef{SpaceID: c.Space, ContactID: c.From}, Creditor: debt.ContactRef{SpaceID: c.Space, ContactID: c.To}}
	req := debt.ReconcileSourceObligationsRequest{Source: c.source(), NewRevision: 1, RecorderUserID: c.Actor, OperationKey: c.Key, DesiredLines: []debt.ObligationLine{line}}
	digest, err := req.CanonicalInputDigest()
	if err != nil {
		return Applied{}, err
	}
	req.InputDigest = digest
	if err = req.Validate(); err != nil {
		return Applied{}, err
	}
	result, err := p.ReconcileSourceObligations(ctx, req)
	if err != nil {
		return Applied{}, err
	}
	receipt := result.AppliedReceipt
	if result.Validate() != nil || result.PostingStatus != debt.PostingStatusApplied || receipt == nil || receipt.ReceiptID == "" || receipt.Source != req.Source || receipt.OperationKey != req.OperationKey || receipt.InputDigest != digest || receipt.Revision != 1 || len(receipt.Obligations) != 1 || receipt.Obligations[0].LineID != line.LineID || len(receipt.Obligations[0].ObligationIDs) != 1 || receipt.Obligations[0].ObligationIDs[0] == "" {
		return Applied{}, ErrUnconfirmed
	}
	return Applied{c, receipt.Obligations[0].ObligationIDs[0]}, nil
}

// RecordCash is called only on evidence of an actual handover. The same
// receipt ID and observed time must survive retries. The provider owns
// outstanding amounts and rejects stale/unavailable repayments.
func (a Applied) RecordCash(ctx context.Context, p Provider, actorUserID, receiptID string, minor int64, at time.Time) (debt.RecordSourceObligationRepaymentResult, error) {
	var empty debt.RecordSourceObligationRepaymentResult
	if receiptID == "" || minor <= 0 || minor > a.Charge.Minor {
		return empty, errors.New("invalid receipt or amount")
	}
	req := debt.RecordSourceObligationRepaymentRequest{ContractVersion: debt.SourceRepaymentContractVersion, Source: a.Charge.source(), LineID: "fee", ObligationID: a.ObligationID, Currency: "EUR", AmountMinor: debt.ExactMinorAmountString(strconv.FormatInt(minor, 10)), RepaidAt: at.UTC().Truncate(time.Millisecond), OperationKey: key(a.Charge.Key, receiptID), ActorUserID: actorUserID}
	if err := req.Validate(); err != nil {
		return empty, err
	}
	result, err := p.RecordSourceObligationRepayment(ctx, req)
	if err != nil {
		return empty, err
	}
	if result.ValidateFor(req) != nil || result.Obligation.Debtor.ContactID != a.Charge.From || result.Obligation.Creditor.ContactID != a.Charge.To || result.Obligation.Debtor.SpaceID != a.Charge.Space {
		return empty, ErrUnconfirmed
	}
	return result, nil
}
