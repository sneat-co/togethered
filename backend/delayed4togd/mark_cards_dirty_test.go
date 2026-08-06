package delayed4togd

// mark_cards_dirty_test.go — covers MarkCardsDirty (currently 0%).

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// TestMarkCardsDirty_liveCardsMarkedDirty is the basic happy path:
// two LIVE cards for a spot-day are transitioned to DIRTY;
// an ARCHIVED card for the same spot-day is skipped.
func TestMarkCardsDirty_liveCardsMarkedDirty(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 20, 10, 0, 0, 0, time.UTC)

	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot1",
		Platform:    "telegram",
		GroupChatID: "g1",
		Date:        "2026-07-20",
		State:       models4togd.CardStateLive,
		MessageRef:  "ref1",
	}, now)
	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot1",
		Platform:    "telegram",
		GroupChatID: "g2",
		Date:        "2026-07-20",
		State:       models4togd.CardStateLive,
		MessageRef:  "ref2",
	}, now)
	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot1",
		Platform:    "telegram",
		GroupChatID: "g3",
		Date:        "2026-07-20",
		State:       models4togd.CardStateArchived,
		MessageRef:  "ref3",
	}, now)

	err := MarkCardsDirty(ctx, db, "spot1", "2026-07-20", ReasonIntentCreated)
	if err != nil {
		t.Fatalf("MarkCardsDirty: %v", err)
	}

	// Verify g1 and g2 are now DIRTY.
	for _, chatID := range []string{"g1", "g2"} {
		entry := models4togd.NewSpotDayCardEntry("spot1", "telegram", chatID, "2026-07-20")
		if getErr := db.Get(ctx, entry.Record); getErr != nil {
			t.Fatalf("Get card %s: %v", chatID, getErr)
		}
		if entry.Data.State != models4togd.CardStateDirty {
			t.Errorf("card %s: state = %q, want %q", chatID, entry.Data.State, models4togd.CardStateDirty)
		}
	}

	// Verify g3 (archived) is still ARCHIVED.
	entryArchived := models4togd.NewSpotDayCardEntry("spot1", "telegram", "g3", "2026-07-20")
	if getErr := db.Get(ctx, entryArchived.Record); getErr != nil {
		t.Fatalf("Get archived card: %v", getErr)
	}
	if entryArchived.Data.State != models4togd.CardStateArchived {
		t.Errorf("archived card state = %q, want %q", entryArchived.Data.State, models4togd.CardStateArchived)
	}
}

// TestMarkCardsDirty_emptyResultSet verifies that no error occurs when
// no cards exist for the given spot-day.
func TestMarkCardsDirty_emptyResultSet(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()

	err := MarkCardsDirty(ctx, db, "spot-no-cards", "2026-07-20", ReasonIntentChanged)
	if err != nil {
		t.Fatalf("MarkCardsDirty on empty set: %v", err)
	}
}

// TestMarkCardsDirty_queryError covers the branch where the DB query fails
// and MarkCardsDirty returns a wrapped error.
func TestMarkCardsDirty_queryError(t *testing.T) {
	ctx := context.Background()
	queryErr := errors.New("query engine down")

	memDB := sneatcoretesting.NewMemoryDB()
	db := queryErrorDB{DB: memDB, queryErr: queryErr}

	err := MarkCardsDirty(ctx, db, "spot1", "2026-07-20", ReasonIntentCreated)
	if err == nil {
		t.Fatal("expected error from query failure, got nil")
	}
	if !errors.Is(err, queryErr) {
		t.Errorf("err = %v, want to wrap %v", err, queryErr)
	}
}

// TestMarkCardsDirty_dirtyCardIdempotent verifies that a DIRTY card stays DIRTY
// (TransitionToDirty is idempotent for DIRTY state).
func TestMarkCardsDirty_dirtyCardIdempotent(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 20, 10, 0, 0, 0, time.UTC)

	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot2",
		Platform:    "telegram",
		GroupChatID: "g1",
		Date:        "2026-07-21",
		State:       models4togd.CardStateDirty,
		MessageRef:  "ref1",
	}, now)

	err := MarkCardsDirty(ctx, db, "spot2", "2026-07-21", ReasonIntentChanged)
	if err != nil {
		t.Fatalf("MarkCardsDirty on dirty card: %v", err)
	}

	// Card should still be DIRTY (TransitionToDirty is a no-op for DIRTY cards).
	entry := models4togd.NewSpotDayCardEntry("spot2", "telegram", "g1", "2026-07-21")
	if getErr := db.Get(ctx, entry.Record); getErr != nil {
		t.Fatalf("Get card: %v", getErr)
	}
	if entry.Data.State != models4togd.CardStateDirty {
		t.Errorf("dirty card state = %q, want %q", entry.Data.State, models4togd.CardStateDirty)
	}
}

// TestMarkCardsDirty_getCardStateAfterUpdate verifies DB round-trip: after
// MarkCardsDirty updates a LIVE card, re-reading the card from DB shows DIRTY.
func TestMarkCardsDirty_getCardStateAfterUpdate(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 20, 10, 0, 0, 0, time.UTC)

	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot3",
		Platform:    "slack",
		GroupChatID: "ch1",
		Date:        "2026-07-22",
		State:       models4togd.CardStateLive,
		MessageRef:  "ts-12345",
	}, now)

	if err := MarkCardsDirty(ctx, db, "spot3", "2026-07-22", ReasonLiftChanged); err != nil {
		t.Fatalf("MarkCardsDirty: %v", err)
	}

	entry := models4togd.NewSpotDayCardEntry("spot3", "slack", "ch1", "2026-07-22")
	if err := db.Get(ctx, entry.Record); err != nil {
		t.Fatalf("re-read card: %v", err)
	}
	if entry.Data.State != models4togd.CardStateDirty {
		t.Errorf("state after MarkCardsDirty = %q, want dirty", entry.Data.State)
	}
}

// TestMarkCardsDirty_updateTransactionFails verifies that MarkCardsDirty
// continues processing (and returns nil) when the per-card update transaction fails.
// The failure is only logged (Warningf), not propagated as a return error.
func TestMarkCardsDirty_updateTransactionFails(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 20, 10, 0, 0, 0, time.UTC)

	memDB := sneatcoretesting.NewMemoryDB()
	seedCardForCardTest(t, memDB, &models4togd.SpotDayCardDbo{
		SpotID:      "spot4",
		Platform:    "telegram",
		GroupChatID: "g1",
		Date:        "2026-07-23",
		State:       models4togd.CardStateLive,
		MessageRef:  "ref-tx",
	}, now)

	// Wrap the DB so queries pass but RunReadwriteTransaction fails.
	db := txErrorDB{DB: memDB, err: errors.New("update tx failed")}

	// MarkCardsDirty should return nil even though the update failed (it only warns).
	err := MarkCardsDirty(ctx, db, "spot4", "2026-07-23", ReasonIntentCreated)
	if err != nil {
		t.Fatalf("MarkCardsDirty should return nil on update failure (only warns), got: %v", err)
	}
}

// TestMarkCardsDirty_unknownStateCardWarned verifies that a card with an unknown
// (non-standard) state causes TransitionToDirty to return an error, which is
// logged as a warning and the card is skipped.
func TestMarkCardsDirty_unknownStateCardWarned(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 20, 10, 0, 0, 0, time.UTC)

	db := sneatcoretesting.NewMemoryDB()
	// Seed a card with an unknown state — TransitionToDirty will return an error for it.
	seedCardForCardTestUnvalidated(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "spot5",
		Platform:    "telegram",
		GroupChatID: "g1",
		Date:        "2026-07-24",
		State:       models4togd.SpotDayCardState("custom-unknown"),
		MessageRef:  "ref-unknown",
	}, now)

	// MarkCardsDirty must return nil (warning only, not propagated).
	err := MarkCardsDirty(ctx, db, "spot5", "2026-07-24", ReasonIntentCreated)
	if err != nil {
		t.Fatalf("MarkCardsDirty must return nil even when TransitionToDirty warns, got: %v", err)
	}
}

// Ensure txErrorDB satisfies dal.DB for the query path.
var _ dal.DB = txErrorDB{}
