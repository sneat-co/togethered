package integration4togd

// prepay_offerer.go — the host's real PrepayOfferer adapter.
//
// When a ToGethered outing selection lands on a terms-bearing option, the
// togethered facade calls OfferPrepay. This adapter:
//  1. resolves the option's PaymentTerms from the SlotRef (see
//     prepay_terms_store.go — slot rung via eventius.ResolveTerms);
//  2. if the option is unpriced (no terms), it is a no-op (logged) — an
//     unpriced option must not carry commitments;
//  3. otherwise it creates one "offered" PrepayCommitment per participant,
//     with the two-part share computed by paymentus.TwoPartShares, and persists
//     each via the paymentus CommitmentStore.
//
// The occasion is the ToGethered outing option, addressed spacelessly (outings
// live in the system namespace at /ext/togethered/...), so OccasionRef.Space is
// "" and commitments live at /ext/paymentus/commitments/{id}. The commitment ID
// is deterministic — {occasionID}:{userID} — so the bot buttons (pay-my-share,
// pay-for-everyone) can address a participant's commitment without a lookup.

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/paymentus/backend/paymentus"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/facade4togd"
)

// prepayOfferer is the real PrepayOfferer adapter over the sneat DB + paymentus.
type prepayOfferer struct {
	// db is optional: when nil, methods fetch the request DB via facade.GetSneatDB
	// (the production path). Tests inject an in-memory db directly.
	db dal.DB
}

// NewPrepayOfferer returns the host's PrepayOfferer adapter (production path:
// resolves the DB per request from the context).
func NewPrepayOfferer() facade4togd.PrepayOfferer { return prepayOfferer{} }

// newPrepayOffererWithDB returns a PrepayOfferer bound to an explicit db (tests).
func newPrepayOffererWithDB(db dal.DB) facade4togd.PrepayOfferer { return prepayOfferer{db: db} }

// occasionRefForOption builds the paymentus OccasionRef for an outing option.
// ToGethered outings are spaceless (system namespace), so Space is "". The
// occasion ID encodes the outing+option so commitments are unique per option.
func occasionRefForOption(outingID, optionID string) paymentus.OccasionRef {
	return paymentus.OccasionRef{Space: "", ID: outingID + ":" + optionID}
}

// commitmentIDFor builds the deterministic commitment ID for a participant on an
// occasion — {occasionID}:{userID} — so bot callbacks can address it directly.
func commitmentIDFor(occasionID, userID string) string {
	return occasionID + ":" + userID
}

func (a prepayOfferer) resolveDB(ctx context.Context) (dal.DB, error) {
	if a.db != nil {
		return a.db, nil
	}
	return facade.GetSneatDB(ctx)
}

func (a prepayOfferer) OfferPrepay(ctx context.Context, req facade4togd.PrepayOfferRequest) error {
	db, err := a.resolveDB(ctx)
	if err != nil {
		return fmt.Errorf("adapters4togd: OfferPrepay getDB: %w", err)
	}

	terms, err := resolveSlotTerms(ctx, db, req.SlotRef)
	if err != nil {
		return fmt.Errorf("adapters4togd: OfferPrepay resolve terms: %w", err)
	}
	if terms == nil {
		// Unpriced option → no commitments. Log and return (no-op).
		slog.InfoContext(ctx, "prepay offer skipped: unpriced option",
			"outingID", req.OutingID,
			"spotID", req.SpotID,
			"selectedOptionID", req.SelectedOptionID,
			"slotRef", req.SlotRef,
		)
		return nil
	}

	occasion := occasionRefForOption(req.OutingID, req.SelectedOptionID)

	// Carry the slot's vendor business space forward so the pay step can resolve
	// the vendor payment bot by occasion (the SlotRef->business linkage).
	vendorSpace, err := getSlotVendorSpace(ctx, db, req.SlotRef)
	if err != nil {
		return fmt.Errorf("adapters4togd: OfferPrepay get vendor space: %w", err)
	}

	// Persist the resolved terms + vendor space keyed by occasion ID too, so the
	// cover/commit/pay bot callbacks (which carry only spot/outing/option, not
	// the SlotRef) can resolve terms and the vendor bot without the SlotRef.
	if err = SetSlotTermsWithVendor(ctx, db, occasionTermsKey(occasion.ID), *terms, vendorSpace); err != nil {
		return fmt.Errorf("adapters4togd: OfferPrepay persist occasion terms: %w", err)
	}

	n := len(req.Participants)
	shares := paymentus.TwoPartShares(*terms, n)

	store := paymentus.NewDalgoCommitmentStore(db)
	for i, p := range req.Participants {
		commitment := paymentus.PrepayCommitment{
			ID:          commitmentIDFor(occasion.ID, p.UserID),
			Terms:       paymentus.TermsRef{Occasion: occasion},
			Participant: paymentus.ParticipantRef{Kind: participantKindUser, ID: p.UserID},
			Status:      paymentus.StatusOffered,
			Share:       shares[i],
			CreatedAt:   nowUTC(),
			UpdatedAt:   nowUTC(),
		}
		if err = store.SetCommitment(ctx, occasion.Space, commitment); err != nil {
			return fmt.Errorf("adapters4togd: OfferPrepay persist commitment for %s: %w", p.UserID, err)
		}
	}

	slog.InfoContext(ctx, "prepay offers created",
		"outingID", req.OutingID,
		"selectedOptionID", req.SelectedOptionID,
		"occasionID", occasion.ID,
		"participantCount", n,
	)
	return nil
}
