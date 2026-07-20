package integration4togd

// prepay_terms_store.go — host-owned PaymentTerms lookup keyed by an occasion
// (slot) ref.
//
// Terms-resolution honesty (payments-foundation Task 7):
//
// A ToGethered outing option carries an opaque SlotRef string (an availability-
// occurrence ref in assetus/eventius format, e.g. "slot:escape-room-a"). The
// full eventius price-resolution ladder (slot override → happening-level →
// asset default → unpriced) needs the eventius booking/console stores
// (SlotPriceSetter / AssetTermsSetter targets) which are NOT wired in this
// sneat-go composition root yet. So this adapter reads the slot-level terms
// from a host-owned record persisted in the paymentus ext namespace, keyed by
// the SlotRef, and feeds it to eventius.ResolveTerms as the slot rung. The
// happening/asset rungs are nil here (no wired store), so ResolveTerms returns
// the slot terms when present, else unpriced (nil) — the honest behavior until
// the eventius asset-booking stores land in this host.
//
// The record is a plain paymentus.PaymentTerms document at:
//
//	/ext/paymentus/slotTerms/{slotRef}
//
// A future booking/console flow (eventius SlotPriceSetter adapter) writes it;
// today tests seed it directly, matching the escape-room fixture.

import (
	"context"
	"fmt"

	"github.com/dal-go/dalgo/dal"
	eventiuslib "github.com/sneat-co/eventius/backend/eventius"
	"github.com/sneat-co/paymentus/backend/paymentus"
)

const (
	paymentusExtCollection = "ext"
	paymentusModuleID      = "paymentus"
	slotTermsCollection    = "slotTerms"
)

// slotTermsKey builds the dalgo key for a slot's terms record in the spaceless
// paymentus ext namespace (ToGethered outings are system-namespace / spaceless).
func slotTermsKey(slotRef string) *dal.Key {
	moduleKey := dal.NewKeyWithID(paymentusExtCollection, paymentusModuleID)
	return dal.NewKeyWithParentAndID(moduleKey, slotTermsCollection, slotRef)
}

// occasionTermsKey builds the terms-store key used to look terms up by occasion
// ID (outingID:optionID). The bot callback tokens carry only spot/outing/option
// (not the slot ref), so the offerer also persists the resolved terms under this
// key so the cover/commit callbacks can resolve terms without the SlotRef.
func occasionTermsKey(occasionID string) string {
	return "occasion:" + occasionID
}

// slotTermsDbo is the persisted terms record. It embeds paymentus.PaymentTerms
// so the stored shape matches the module's own terms type exactly, plus the
// vendor's Sneat business space (VendorSpaceID) so the pay step can resolve
// which vendor payment bot serves this slot (bookius GetVendorBotBySpace) —
// the SlotRef -> business linkage, kept here because the eventius
// slot->asset->business stores are not wired into this composition root.
type slotTermsDbo struct {
	paymentus.PaymentTerms
	VendorSpaceID string `json:"vendorSpaceID,omitempty" firestore:"vendorSpaceID,omitempty"`
}

// SetSlotTerms persists PaymentTerms for a slot ref, with no vendor space
// linked (unpriced-vendor / test convenience). Prefer SetSlotTermsWithVendor
// when the business space is known.
func SetSlotTerms(ctx context.Context, db dal.DB, slotRef string, terms paymentus.PaymentTerms) error {
	return SetSlotTermsWithVendor(ctx, db, slotRef, terms, "")
}

// SetSlotTermsWithVendor persists PaymentTerms + the vendor's business space
// for a slot ref. Exposed so a booking/console adapter (or a test) can seed the
// terms and the vendor linkage the PrepayOfferer later mirrors by occasion.
func SetSlotTermsWithVendor(ctx context.Context, db dal.DB, slotRef string, terms paymentus.PaymentTerms, vendorSpaceID string) error {
	if slotRef == "" {
		return fmt.Errorf("adapters4togd: SetSlotTerms: empty slotRef")
	}
	dbo := slotTermsDbo{PaymentTerms: terms, VendorSpaceID: vendorSpaceID}
	rec := dal.NewRecordWithData(slotTermsKey(slotRef), &dbo)
	return db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := tx.Set(ctx, rec); err != nil {
			return fmt.Errorf("adapters4togd: persist slot terms %q: %w", slotRef, err)
		}
		return nil
	})
}

// getSlotVendorSpace reads the vendor business space linked to a slot/occasion
// terms key. Returns "" (no error) when the record or the field is absent.
func getSlotVendorSpace(ctx context.Context, db dal.DB, key string) (string, error) {
	var dbo slotTermsDbo
	rec := dal.NewRecordWithData(slotTermsKey(key), &dbo)
	if err := db.Get(ctx, rec); err != nil {
		if dal.IsNotFound(err) {
			return "", nil
		}
		return "", fmt.Errorf("adapters4togd: get vendor space for %q: %w", key, err)
	}
	return dbo.VendorSpaceID, nil
}

// resolveSlotTerms reads the slot-level terms for slotRef (if any) and runs the
// eventius ResolveTerms ladder. It returns (nil, nil) — unpriced — when no terms
// record exists for the ref. Any real read error is returned.
//
// The mapping between paymentus.PaymentTerms and eventius.Terms is field-for-
// field (both are the two-part {PerAsset, PerPerson, Prepay, Deadline} shape);
// we convert to eventius.Terms only to run the shared ResolveTerms ladder, then
// convert the winning rung back to paymentus.PaymentTerms.
func resolveSlotTerms(ctx context.Context, db dal.DB, slotRef string) (*paymentus.PaymentTerms, error) {
	if slotRef == "" {
		return nil, nil
	}
	var dbo slotTermsDbo
	rec := dal.NewRecordWithData(slotTermsKey(slotRef), &dbo)
	if err := db.Get(ctx, rec); err != nil {
		if dal.IsNotFound(err) {
			return nil, nil // no slot-level terms → unpriced (no wired higher rungs)
		}
		return nil, fmt.Errorf("adapters4togd: get slot terms %q: %w", slotRef, err)
	}

	slotRung := paymentTermsToEventius(dbo.PaymentTerms)
	// Higher rungs (happening-level, asset default) are nil in this composition
	// root — no eventius booking/console store is wired here to supply them.
	resolved := eventiuslib.ResolveTerms(&slotRung, nil, nil)
	if resolved == nil {
		return nil, nil
	}
	out := eventiusToPaymentTerms(*resolved)
	return &out, nil
}

// paymentTermsToEventius maps paymentus.PaymentTerms → eventius.Terms.
func paymentTermsToEventius(t paymentus.PaymentTerms) eventiuslib.Terms {
	return eventiuslib.Terms{
		PerAsset:  t.PerAsset,
		PerPerson: t.PerPerson,
		Prepay:    eventiuslib.PrepayMode(t.Prepay),
		Deadline:  t.Deadline,
	}
}

// eventiusToPaymentTerms maps eventius.Terms → paymentus.PaymentTerms.
func eventiusToPaymentTerms(t eventiuslib.Terms) paymentus.PaymentTerms {
	return paymentus.PaymentTerms{
		PerAsset:  t.PerAsset,
		PerPerson: t.PerPerson,
		Prepay:    paymentus.PrepayMode(t.Prepay),
		Deadline:  t.Deadline,
	}
}
