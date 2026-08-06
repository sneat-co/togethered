package delayed4togd

// process_card_update_errors_test.go — covers error branches in ProcessCardUpdate
// that require DB-level error injection or specific messenger failures.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/recordset"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ---- DB wrappers for error injection ----

// getMultiErrorDB wraps a dal.DB so that GetMulti always returns a fixed error.
type getMultiErrorDB struct {
	dal.DB
	err error
}

func (d getMultiErrorDB) GetMulti(_ context.Context, _ []record.Record) error {
	return d.err
}

// recordErrorInjectorDB wraps a dal.DB so that GetMulti calls through to the
// inner DB and then injects a custom error onto the first record in the list
// for which the error is set.
//
// injectedErrors maps an index position (0-based within the []record.Record slice)
// to the error that should be set on that record after the real GetMulti call.
type recordErrorInjectorDB struct {
	dal.DB
	injectedErrors map[int]error
}

func (d recordErrorInjectorDB) GetMulti(ctx context.Context, records []record.Record) error {
	if err := d.DB.GetMulti(ctx, records); err != nil {
		return err
	}
	for idx, injErr := range d.injectedErrors {
		if idx < len(records) {
			records[idx].SetError(injErr)
		}
	}
	return nil
}

// txErrorDB wraps a dal.DB so that RunReadwriteTransaction always returns a fixed error.
type txErrorDB struct {
	dal.DB
	err error
}

func (d txErrorDB) RunReadwriteTransaction(ctx context.Context, f func(context.Context, dal.ReadwriteTransaction) error, opts ...dal.TransactionOption) error {
	return d.err
}

func (d txErrorDB) ExecuteQueryToRecordsReader(ctx context.Context, q dal.Query) (dal.RecordsReader, error) {
	return d.DB.ExecuteQueryToRecordsReader(ctx, q)
}

func (d txErrorDB) ExecuteQueryToRecordsetReader(ctx context.Context, q dal.Query, opts ...recordset.Option) (dal.RecordsetReader, error) {
	return d.DB.ExecuteQueryToRecordsetReader(ctx, q, opts...)
}

// ---- GetMulti record index constants for ProcessCardUpdate ----
// Order in process_card_update.go: cardEntry(0), spotEntry(1), spotDayEntry(2), bindingEntry(3)
const (
	idxCard    = 0
	idxSpot    = 1
	idxSpotDay = 2
	idxBinding = 3
)

// ---- Tests ----

// TestProcessCardUpdate_cardRecordError covers the card record non-not-found error branch (line 88-90).
func TestProcessCardUpdate_cardRecordError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	cardErr := errors.New("card internal error")
	memDB := sneatcoretesting.NewMemoryDB()
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	seedBindingForCardTest(t, memDB, "s1", "telegram", "g1", now)
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxCard: cardErr},
	}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from card record, got nil")
	}
	if !errors.Is(err, cardErr) {
		t.Errorf("err = %v, want to wrap %v", err, cardErr)
	}
}

// TestProcessCardUpdate_spotDayNotFound covers the spot-day not-found path
// (line 126: intents = map[string]*models4togd.SpotDayIntent{}).
// With dalgo2memory, Record.Error() is nil for missing records, so we need
// to inject a not-found error explicitly on the spot-day record.
func TestProcessCardUpdate_spotDayNotFound(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	memDB := sneatcoretesting.NewMemoryDB()
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	seedBindingForCardTest(t, memDB, "s1", "telegram", "g1", now)
	// Inject not-found on spotDay (index 2) to exercise the "no spot-day yet" branch.
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxSpotDay: record.ErrRecordNotFound},
	}

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate with no spot-day: %v", err)
	}
	// Card not yet posted → PostCard should be called.
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1 (no spot-day → post with empty intents)", fm.postCalls)
	}
}

// TestProcessCardUpdate_invalidDate covers the early return on bad date format (line 67-69).
func TestProcessCardUpdate_invalidDate(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "not-a-date", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error for invalid date, got nil")
	}
	if !errors.Is(err, &time.ParseError{}) {
		// just check it contains the date string
		expected := "not-a-date"
		if !containsStr(err.Error(), expected) {
			t.Errorf("error %q does not mention bad date %q", err.Error(), expected)
		}
	}
}

// TestProcessCardUpdate_getMultiLoadFailed covers the GetMulti fatal error branch (line 82-84).
func TestProcessCardUpdate_getMultiLoadFailed(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	wantErr := errors.New("simulated multi-load failure")
	db := getMultiErrorDB{DB: sneatcoretesting.NewMemoryDB(), err: wantErr}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, wantErr) {
		t.Errorf("err = %v, want to wrap %v", err, wantErr)
	}
}

// TestProcessCardUpdate_spotRecordError covers the spot record error branch (line 91-93).
// The spot is not seeded, so GetMulti sets it to not-found; we then inject a
// non-not-found error to hit the return path.
func TestProcessCardUpdate_spotRecordError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	spotErr := errors.New("spot internal error")
	memDB := sneatcoretesting.NewMemoryDB()
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxSpot: spotErr},
	}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from spot record, got nil")
	}
	if !errors.Is(err, spotErr) {
		t.Errorf("err = %v, want to wrap %v", err, spotErr)
	}
}

// TestProcessCardUpdate_bindingRecordError covers the binding record error branch (line 94-96).
func TestProcessCardUpdate_bindingRecordError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	bindingErr := errors.New("binding internal error")
	memDB := sneatcoretesting.NewMemoryDB()
	// Seed spot so its record is found; inject error only on binding.
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxBinding: bindingErr},
	}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from binding record, got nil")
	}
	if !errors.Is(err, bindingErr) {
		t.Errorf("err = %v, want to wrap %v", err, bindingErr)
	}
}

// TestProcessCardUpdate_spotDayNonNotFoundError covers the spot-day non-not-found error
// branch (line 122-124): spotDayEntry.Record.Error() is non-nil AND not IsNotFound.
func TestProcessCardUpdate_spotDayNonNotFoundError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	spotDayErr := errors.New("spot-day internal error")
	memDB := sneatcoretesting.NewMemoryDB()
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	seedBindingForCardTest(t, memDB, "s1", "telegram", "g1", now)
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxSpotDay: spotDayErr},
	}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from spot-day record, got nil")
	}
	if !errors.Is(err, spotDayErr) {
		t.Errorf("err = %v, want to wrap %v", err, spotDayErr)
	}
}

// TestProcessCardUpdate_postCardFails covers the PostCard failure branch (line 152-154):
// new card (no existing card projection) and PostCard returns an error.
func TestProcessCardUpdate_postCardFails(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	// No card seeded → first post path (NeedsRepost = true for no MessageRef).

	postErr := errors.New("post delivery failure")
	fm := &fakeMessenger{postErr: postErr}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from PostCard, got nil")
	}
	if !errors.Is(err, postErr) {
		t.Errorf("err = %v, want to wrap %v", err, postErr)
	}
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
}

// TestProcessCardUpdate_postCardAfterStaleFails covers the second PostCard failure branch
// (line 168-170): EditCard returns ErrMessageGone, then PostCard also fails.
func TestProcessCardUpdate_postCardAfterStaleFails(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		Platform:        "telegram",
		GroupChatID:     "g1",
		SpotID:          "s1",
		Date:            "2026-07-18",
		State:           models4togd.CardStateLive,
		MessageRef:      "old-ref",
		RenderedVersion: "old-hash",
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	postErr := errors.New("repost after stale failed")
	fm := &fakeMessenger{editErr: ErrMessageGone, postErr: postErr}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from second PostCard, got nil")
	}
	if !errors.Is(err, postErr) {
		t.Errorf("err = %v, want to wrap %v", err, postErr)
	}
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
}

// TestProcessCardUpdate_editCardNonTypedError covers the generic EditCard failure branch
// (line 175-177): editErr is neither ErrMessageGone nor ErrEditRejected.
func TestProcessCardUpdate_editCardNonTypedError(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		Platform:        "telegram",
		GroupChatID:     "g1",
		SpotID:          "s1",
		Date:            "2026-07-18",
		State:           models4togd.CardStateLive,
		MessageRef:      "old-ref",
		RenderedVersion: "old-hash",
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	editErr := errors.New("transient platform error")
	fm := &fakeMessenger{editErr: editErr}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from EditCard, got nil")
	}
	if !errors.Is(err, editErr) {
		t.Errorf("err = %v, want to wrap %v", err, editErr)
	}
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	if fm.postCalls != 0 {
		t.Errorf("PostCard calls = %d, want 0", fm.postCalls)
	}
}

// TestProcessCardUpdate_dbTransactionFails covers the final RunReadwriteTransaction error:
// after a successful PostCard, the DB transaction (Insert/Update) fails.
func TestProcessCardUpdate_dbTransactionFails(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	txErr := errors.New("db transaction failed")
	memDB := sneatcoretesting.NewMemoryDB()
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	seedBindingForCardTest(t, memDB, "s1", "telegram", "g1", now)
	// No card seeded → new card path → Insert in transaction.

	// Wrap the DB so GetMulti passes (reads from real DB), but RunReadwriteTransaction fails.
	db := txErrorDB{DB: memDB, err: txErr}

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from DB transaction, got nil")
	}
	if !errors.Is(err, txErr) {
		t.Errorf("err = %v, want to wrap %v", err, txErr)
	}
	// PostCard was called before the failed transaction.
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
}

// TestProcessCardUpdate_cardRecordNonNotFoundError covers the card record error branch
// (line 88-90): cardEntry.Record.Error() is non-nil AND not not-found.
func TestProcessCardUpdate_cardRecordNonNotFoundError(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	cardErr := errors.New("card internal error")
	memDB := sneatcoretesting.NewMemoryDB()
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxCard: cardErr},
	}

	err := ProcessCardUpdate(ctx, db, &fakeMessenger{}, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected error from card record, got nil")
	}
	if !errors.Is(err, cardErr) {
		t.Errorf("err = %v, want to wrap %v", err, cardErr)
	}
}

// TestProcessCardUpdate_spotDayNotFoundEmptyIntents covers the spot-day not-found path
// (line 125-126): spotDayEntry.Record.Error() is ErrRecordNotFound → empty intents.
// The test verifies that the function continues successfully (posts a new card)
// when the spot-day record is not found (not an error case).
func TestProcessCardUpdate_spotDayNotFoundEmptyIntents(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	memDB := sneatcoretesting.NewMemoryDB()
	seedSpotForCardTest(t, memDB, "s1", "Beach")
	seedBindingForCardTest(t, memDB, "s1", "telegram", "g1", now)
	// Inject ErrRecordNotFound for spot-day to hit the empty-intents path.
	db := recordErrorInjectorDB{
		DB:             memDB,
		injectedErrors: map[int]error{idxSpotDay: record.ErrRecordNotFound},
	}

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate with not-found spot-day: %v", err)
	}
	// Should have posted a card (new card, no previous state).
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1 (new card with empty intents)", fm.postCalls)
	}
}

// TestProcessCardUpdate_transitionToLiveFailsAfterPost covers the TransitionToLive
// error return (line 156-158): PostCard succeeds but the state-machine transition
// fails because the card is in an unknown state.
//
// A card with state "unknown" (not a valid SpotDayCardState) and no MessageRef
// satisfies NeedsRepost (MessageRef is empty) and is not archived, so PostCard
// runs — but TransitionToLive's default branch returns a CardTransitionError.
func TestProcessCardUpdate_transitionToLiveFailsAfterPost(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	// Seed a card with an unknown state and no MessageRef.
	// NeedsRepost = true (empty MessageRef), IsArchived = false, ShouldEditNow = true.
	seedCardForCardTestUnvalidated(t, db, &models4togd.SpotDayCardDbo{
		SpotID:      "s1",
		Platform:    "telegram",
		GroupChatID: "g1",
		Date:        "2026-07-18",
		State:       models4togd.SpotDayCardState("unknown"),
		MessageRef:  "", // NeedsRepost = true
	}, now)

	fm := &fakeMessenger{} // PostCard succeeds
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected CardTransitionError from TransitionToLive, got nil")
	}
	var txErr *models4togd.CardTransitionError
	if !errors.As(err, &txErr) {
		t.Errorf("err = %v, want CardTransitionError", err)
	}
	// PostCard was called (before the failed transition).
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
}

// TestProcessCardUpdate_transitionToStaleFailsOnMessageGone covers the TransitionToStale
// error return (line 165-167): EditCard returns ErrMessageGone but the state-machine
// transition to STALE fails because the card is in an unknown state.
//
// A card with state "unknown" and a MessageRef (so NeedsRepost=false, EditCard path)
// causes TransitionToStale's default branch to return a CardTransitionError.
func TestProcessCardUpdate_transitionToStaleFailsOnMessageGone(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedCardForCardTestUnvalidated(t, db, &models4togd.SpotDayCardDbo{
		SpotID:          "s1",
		Platform:        "telegram",
		GroupChatID:     "g1",
		Date:            "2026-07-18",
		State:           models4togd.SpotDayCardState("unknown"),
		MessageRef:      "old-ref",  // NeedsRepost = false (has MessageRef, not stale)
		RenderedVersion: "old-hash", // content changed → won't no-op
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	fm := &fakeMessenger{editErr: ErrMessageGone}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected CardTransitionError from TransitionToStale, got nil")
	}
	var txErr *models4togd.CardTransitionError
	if !errors.As(err, &txErr) {
		t.Errorf("err = %v, want CardTransitionError", err)
	}
	// EditCard was called.
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	// PostCard was NOT called (TransitionToStale failed before repost).
	if fm.postCalls != 0 {
		t.Errorf("PostCard calls = %d, want 0", fm.postCalls)
	}
}

// TestProcessCardUpdate_transitionToLiveFailsAfterEdit covers the TransitionToLive
// error return at line 179-181: EditCard succeeds but the state-machine transition
// fails because the card is in an unknown state.
//
// A card with state "invalid" and a non-empty MessageRef satisfies:
//   - NeedsRepost = false (has MessageRef, not stale) → EditCard path
//   - IsArchived = false
//   - ShouldEditNow = true (count-changing reason)
//
// EditCard succeeds → TransitionToLive("invalid") → default branch → error.
func TestProcessCardUpdate_transitionToLiveFailsAfterEdit(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedCardForCardTestUnvalidated(t, db, &models4togd.SpotDayCardDbo{
		SpotID:          "s1",
		Platform:        "telegram",
		GroupChatID:     "g1",
		Date:            "2026-07-18",
		State:           models4togd.SpotDayCardState("invalid"),
		MessageRef:      "old-ref",  // NeedsRepost = false
		RenderedVersion: "old-hash", // content changed → no no-op
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	fm := &fakeMessenger{} // EditCard succeeds (no editErr)
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err == nil {
		t.Fatal("expected CardTransitionError from TransitionToLive after EditCard, got nil")
	}
	var txErr *models4togd.CardTransitionError
	if !errors.As(err, &txErr) {
		t.Errorf("err = %v, want CardTransitionError", err)
	}
	// EditCard was called; PostCard was not.
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	if fm.postCalls != 0 {
		t.Errorf("PostCard calls = %d, want 0", fm.postCalls)
	}
}

// containsStr checks if s contains sub.
func containsStr(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(sub); i++ {
				if s[i:i+len(sub)] == sub {
					return true
				}
			}
			return false
		}())
}
