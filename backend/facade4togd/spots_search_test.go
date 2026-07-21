package facade4togd

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
)

func TestSearchSpotsByTitlePrefix_Found(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One"}

	// Seed: create a spot + add it to the user's togd record
	ctx := context.Background()
	spot, _, err := f.CreateSpot(ctx, "u1", CreateSpotRequest{SpotBrief: models4togd.SpotBrief{SpotBase: models4togd.SpotBase{Title: "Lahinch Beach"}}})
	if err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}

	matches, err := f.SearchSpotsByTitlePrefix(ctx, "u1", "lahinch")
	if err != nil {
		t.Fatalf("SearchSpotsByTitlePrefix: %v", err)
	}
	if len(matches) != 1 {
		t.Fatalf("expected 1 match, got %d: %+v", len(matches), matches)
	}
	if matches[0].SpotID != spot.ID {
		t.Errorf("expected spotID %s, got %s", spot.ID, matches[0].SpotID)
	}
	if matches[0].Title != "Lahinch Beach" {
		t.Errorf("expected title %q, got %q", "Lahinch Beach", matches[0].Title)
	}
}

func TestSearchSpotsByTitlePrefix_NoUser(t *testing.T) {
	f := newMemFacade()
	// User has no togd record → return empty list (not an error)
	matches, err := f.SearchSpotsByTitlePrefix(context.Background(), "u1", "lahinch")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

func TestSearchSpotsByTitlePrefix_NoMatch(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One"}
	if _, _, err := f.CreateSpot(context.Background(), "u1", CreateSpotRequest{SpotBrief: models4togd.SpotBrief{SpotBase: models4togd.SpotBase{Title: "Doolin"}}}); err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}
	matches, err := f.SearchSpotsByTitlePrefix(context.Background(), "u1", "lahinch")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("expected 0 matches, got %d", len(matches))
	}
}

// ---- SearchSpotsByTitlePrefix: tx.Get non-not-found error (line 31) ----

// errGetReadTxDB wraps a DB and injects a failing Get inside a readonly tx worker.
type errGetReadTxDB struct {
	dal.DB
	err error
}

func (d errGetReadTxDB) RunReadonlyTransaction(ctx context.Context, worker dal.ROTxWorker, opts ...dal.TransactionOption) error {
	// Run worker with a read-transaction that makes Get return d.err.
	return d.DB.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		return worker(ctx, &errGetReadTx{ReadTransaction: tx, err: d.err})
	}, opts...)
}

type errGetReadTx struct {
	dal.ReadTransaction
	err error
}

func (t *errGetReadTx) Get(_ context.Context, _ record.Record) error {
	return t.err
}

func TestSearchSpotsByTitlePrefix_TxGetError(t *testing.T) {
	f := newTestFacade(errGetReadTxDB{DB: newMemFacade().db, err: errors.New("tx get error")})
	_, err := f.SearchSpotsByTitlePrefix(context.Background(), "u1", "beach")
	if err == nil {
		t.Fatal("expected error from tx Get failure, got nil")
	}
}

// ---- SearchSpotsByTitlePrefix: nil brief in spots map (line 43) ----

func TestSearchSpotsByTitlePrefix_NilBrief(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	// Create a spot to get a valid togd user, then manually set a nil brief.
	if _, _, err := f.CreateSpot(ctx, "u1", CreateSpotRequest{SpotBrief: models4togd.SpotBrief{SpotBase: models4togd.SpotBase{Title: "Beach"}}}); err != nil {
		t.Fatalf("CreateSpot: %v", err)
	}

	// Update togd user to have a nil brief entry.
	togdUser := models4togd.NewUserTogetheredEntry("u1")
	if err := f.db.Get(ctx, togdUser.Record); err != nil {
		t.Fatalf("Get togdUser: %v", err)
	}
	togdUser.Data.Spots["nil-spot"] = nil
	seedRecord(t, f.db, togdUser.Record)

	matches, err := f.SearchSpotsByTitlePrefix(ctx, "u1", "beach")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Should return the valid spot match and skip the nil-brief entry.
	if len(matches) < 1 {
		t.Errorf("expected at least 1 match (Beach), got %d", len(matches))
	}
}
