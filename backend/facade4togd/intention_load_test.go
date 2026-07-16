package facade4togd

import (
	"context"
	"testing"
	"time"

	"github.com/sneat-co/togethered/backend/models4togd"
)

// TestLoadUserIntents_Empty exercises LoadUserIntents with empty result set.
func TestLoadUserIntents_Empty(t *testing.T) {
	f := newMemFacade()
	intents, spots, err := f.LoadUserIntents(context.Background(), 10, "u1", "")
	if err != nil {
		t.Fatalf("LoadUserIntents (empty): %v", err)
	}
	if len(intents) != 0 {
		t.Errorf("expected 0 intents, got %d", len(intents))
	}
	_ = spots
}

// TestLoadUserIntents_WithSpotIDFilter exercises the spot-scoped query path.
func TestLoadUserIntents_WithSpotIDFilter(t *testing.T) {
	f := newMemFacade()
	intents, spots, err := f.LoadUserIntents(context.Background(), 10, "u1", "sp1")
	if err != nil {
		t.Fatalf("LoadUserIntents (spotID filter): %v", err)
	}
	_ = intents
	if len(spots) != 0 {
		t.Errorf("expected empty spots map with spotID filter, got %d entries", len(spots))
	}
}

// TestLoadUserIntents_DefaultLimit exercises the default limit (0 → 100) path.
func TestLoadUserIntents_DefaultLimit(t *testing.T) {
	f := newMemFacade()
	_, _, err := f.LoadUserIntents(context.Background(), 0, "u1", "")
	if err != nil {
		t.Fatalf("LoadUserIntents (default limit): %v", err)
	}
}

// TestLoadUserIntents_WithResults seeds an intent via SetIntent and reads it
// back cross-spot (collection-group query over spot spaces).
func TestLoadUserIntents_WithResults(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	arrival := time.Now().Add(2 * time.Hour).Truncate(time.Minute)
	if _, err := f.SetIntent(context.Background(), "u1", SetIntentRequest{
		SpotID:     "sp1",
		Activities: []string{"run"},
		Likelihood: models4togd.LikelihoodLikely,
		Arrival:    arrival,
		CreatedOn:  "test",
	}); err != nil {
		t.Fatalf("SetIntent: %v", err)
	}

	intents, spots, err := f.LoadUserIntents(context.Background(), 10, "u1", "")
	if err != nil {
		t.Fatalf("LoadUserIntents (with results): %v", err)
	}
	if len(intents) == 0 {
		t.Error("expected at least 1 intent, got 0")
	}
	if _, ok := spots["sp1"]; !ok {
		t.Error("expected spots map to contain sp1")
	}

	// Scoped to the spot: same intent visible via the parented query.
	scoped, _, err := f.LoadUserIntents(context.Background(), 10, "u1", "sp1")
	if err != nil {
		t.Fatalf("LoadUserIntents (spot-scoped): %v", err)
	}
	if len(scoped) == 0 {
		t.Error("expected at least 1 intent via spot-scoped query, got 0")
	}
}
