package models4togd

import "testing"

func TestIsKnownIntentOrigin(t *testing.T) {
	if !IsKnownIntentOrigin(IntentOriginManual) {
		t.Error("empty origin is known (manual)")
	}
	if !IsKnownIntentOrigin(IntentOriginOccurrence) {
		t.Error("occurrence origin is known")
	}
	if IsKnownIntentOrigin("bogus") {
		t.Error("bogus origin is not known")
	}
}

func TestIntentBase_Validate_OriginAndOccurrenceRef(t *testing.T) {
	// Manual intent with no occurrence ref → valid.
	base := validIntentBase()
	if err := base.Validate(); err != nil {
		t.Fatalf("manual intent should be valid: %v", err)
	}

	// Manual intent must not carry an occurrence ref.
	badManual := validIntentBase()
	badManual.OccurrenceRef = "h1@2026-07-16"
	if err := badManual.Validate(); err == nil {
		t.Error("manual intent with occurrenceRef should fail")
	}

	// Unknown origin → fail.
	badOrigin := validIntentBase()
	badOrigin.Origin = "bogus"
	if err := badOrigin.Validate(); err == nil {
		t.Error("unknown origin should fail")
	}

	// Occurrence intent requires an occurrence ref.
	occNoRef := validIntentBase()
	occNoRef.Likelihood = LikelihoodLikely
	occNoRef.Origin = IntentOriginOccurrence
	if err := occNoRef.Validate(); err == nil {
		t.Error("occurrence intent without occurrenceRef should fail")
	}

	// Occurrence intent may not exceed likely (§2.1).
	occYes := validIntentBase()
	occYes.Origin = IntentOriginOccurrence
	occYes.OccurrenceRef = "h1@2026-07-16"
	occYes.Likelihood = LikelihoodYes
	if err := occYes.Validate(); err == nil {
		t.Error("occurrence intent at yes should fail")
	}

	// Valid provisional occurrence intent.
	occOK := validIntentBase()
	occOK.Origin = IntentOriginOccurrence
	occOK.OccurrenceRef = "h1@2026-07-16"
	occOK.Likelihood = LikelihoodLikely
	if err := occOK.Validate(); err != nil {
		t.Errorf("valid provisional intent: %v", err)
	}
}

func TestIntentBase_Equal_OriginFields(t *testing.T) {
	a := validIntentBase()
	a.Origin = IntentOriginOccurrence
	a.OccurrenceRef = "h1@2026-07-16"
	a.Likelihood = LikelihoodLikely

	b := a
	if !a.Equal(b) {
		t.Error("identical occurrence intents should be equal")
	}
	b.OccurrenceRef = "h1@2026-07-23"
	if a.Equal(b) {
		t.Error("different occurrenceRef should not be equal")
	}
	c := a
	c.Origin = IntentOriginManual
	if a.Equal(c) {
		t.Error("different origin should not be equal")
	}
}
