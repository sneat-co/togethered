package delayed4togd

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ---- fake CardMessenger ----

type fakeMessenger struct {
	postCalls int
	editCalls int
	postErr   error
	editErr   error
	postedRef string // returned by PostCard; defaults to "new-ref"
}

func (f *fakeMessenger) PostCard(_ context.Context, _ *models4togd.GroupBindingDbo, _ models4togd.CardContent) (string, error) {
	f.postCalls++
	if f.postErr != nil {
		return "", f.postErr
	}
	ref := f.postedRef
	if ref == "" {
		ref = "new-ref"
	}
	return ref, nil
}

func (f *fakeMessenger) EditCard(_ context.Context, _ *models4togd.GroupBindingDbo, _ string, _ models4togd.CardContent) error {
	f.editCalls++
	return f.editErr
}

// ---- seed helpers (mirrors facade4togd/helpers_test.go pattern) ----

func seedRecordDirect(t *testing.T, db dal.DB, record dalrecord.Record) {
	t.Helper()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, record)
	}); err != nil {
		t.Fatalf("seedRecordDirect: %v", err)
	}
}

// seedRecordDirectUnvalidated is seedRecordDirect for records that are
// deliberately invalid (e.g. an unknown SpotDayCardState), for tests that
// exercise the app's handling of a corrupted/legacy record rather than the
// happy path. It uses dal.WithoutValidation, dalgo's documented escape hatch
// for "writing a record that is known invalid".
func seedRecordDirectUnvalidated(t *testing.T, db dal.DB, record dalrecord.Record) {
	t.Helper()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(ctx, record)
	}); err != nil {
		t.Fatalf("seedRecordDirectUnvalidated: %v", err)
	}
}

func seedSpotForCardTest(t *testing.T, db dal.DB, spotID, title string) {
	t.Helper()
	entry := models4togd.NewSpotEntry(spotID)
	entry.Data.Title = title
	entry.Data.CreatedAt = time.Now()
	entry.Data.CreatedBy = "u1"
	seedRecordDirect(t, db, entry.Record)
}

func seedBindingForCardTest(t *testing.T, db dal.DB, spotID, platform, chatID string, now time.Time) {
	t.Helper()
	entry := models4togd.NewGroupBindingEntry(spotID, platform, chatID)
	entry.Data.Platform = platform
	entry.Data.GroupChatID = chatID
	entry.Data.SpotID = spotID
	entry.Data.CreatedBy = "u1"
	entry.Data.CreatedAt = now
	seedRecordDirect(t, db, entry.Record)
}

func seedCardForCardTest(t *testing.T, db dal.DB, card *models4togd.SpotDayCardDbo, now time.Time) {
	t.Helper()
	entry := models4togd.NewSpotDayCardEntry(card.SpotID, card.Platform, card.GroupChatID, card.Date)
	*entry.Data = *card
	if entry.Data.CreatedAt.IsZero() {
		entry.Data.CreatedAt = now
	}
	seedRecordDirect(t, db, entry.Record)
}

// seedCardForCardTestUnvalidated is seedCardForCardTest for cards seeded with
// a deliberately unknown State, to test the app's handling of a corrupted
// projection (see seedRecordDirectUnvalidated).
func seedCardForCardTestUnvalidated(t *testing.T, db dal.DB, card *models4togd.SpotDayCardDbo, now time.Time) {
	t.Helper()
	entry := models4togd.NewSpotDayCardEntry(card.SpotID, card.Platform, card.GroupChatID, card.Date)
	*entry.Data = *card
	if entry.Data.CreatedAt.IsZero() {
		entry.Data.CreatedAt = now
	}
	seedRecordDirectUnvalidated(t, db, entry.Record)
}

func seedSpotDayForCardTest(t *testing.T, db dal.DB, spotID string, date time.Time, day *models4togd.SpotDayDbo) {
	t.Helper()
	entry := models4togd.NewSpotDayEntry(spotID, date)
	*entry.Data = *day
	seedRecordDirect(t, db, entry.Record)
}

// ---- tests ----

// TestProcessCardUpdate_createOnFirstDate verifies that the first /date call
// posts a new card (NeedsRepost is true for a new projection record).
func TestProcessCardUpdate_createOnFirstDate(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Lahinch Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedSpotDayForCardTest(t, db, "s1", time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC), &models4togd.SpotDayDbo{
		Intents: map[string]*models4togd.SpotDayIntent{
			"u1": {
				UserID:    "u1",
				UserTitle: "Alice",
				IntentBase: models4togd.IntentBase{
					Likelihood:    models4togd.LikelihoodYes,
					TimeArrival:   "10:00",
					TimeDeparture: "12:00",
				},
			},
		},
	})

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	// Card does not exist yet → PostCard.
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
	if fm.editCalls != 0 {
		t.Errorf("EditCard calls = %d, want 0", fm.editCalls)
	}
}

// TestProcessCardUpdate_noopOnSameHash verifies the SYS-CARD-020 no-op guard:
// if the content hash has not changed, no platform call is made.
func TestProcessCardUpdate_noopOnSameHash(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	spotEntry := models4togd.NewSpotEntry("s1")
	spotEntry.Data.Title = "Beach"
	spotEntry.Data.CreatedBy = "u1"
	spotEntry.Data.CreatedAt = now
	seedRecordDirect(t, db, spotEntry.Record)
	bindingEntry := models4togd.NewGroupBindingEntry("s1", "telegram", "g1")
	bindingEntry.Data.Platform = "telegram"
	bindingEntry.Data.GroupChatID = "g1"
	bindingEntry.Data.SpotID = "s1"
	bindingEntry.Data.CreatedBy = "u1"
	bindingEntry.Data.CreatedAt = now
	seedRecordDirect(t, db, bindingEntry.Record)

	// Compute the hash that an empty spot-day card would produce.
	content := models4togd.BuildSpotDayCardContent(spotEntry.Data,
		time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC),
		map[string]*models4togd.SpotDayIntent{}, bindingEntry.Data, nil, now)
	expectedHash := HashCardContent(content)

	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		Platform:        "telegram",
		GroupChatID:     "g1",
		SpotID:          "s1",
		Date:            "2026-07-18",
		State:           models4togd.CardStateLive,
		MessageRef:      "existing-ref",
		RenderedVersion: expectedHash,
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentChanged, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	// Same hash → no platform call.
	if fm.postCalls != 0 || fm.editCalls != 0 {
		t.Errorf("expected no-op (same hash); PostCard=%d EditCard=%d", fm.postCalls, fm.editCalls)
	}
}

// TestProcessCardUpdate_dirtyToLiveViaEdit verifies that a DIRTY card with a
// changed content hash results in an EditCard call.
func TestProcessCardUpdate_dirtyToLiveViaEdit(t *testing.T) {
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
		State:           models4togd.CardStateDirty,
		MessageRef:      "old-ref",
		RenderedVersion: "old-hash-differs",
		LastEditAt:      now.Add(-1 * time.Hour),
	}, now)

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	if fm.postCalls != 0 {
		t.Errorf("PostCard calls = %d, want 0", fm.postCalls)
	}
}

// TestProcessCardUpdate_editFailsStaleRepost verifies the STALE→repost path
// when EditCard returns ErrMessageGone.
func TestProcessCardUpdate_editFailsStaleRepost(t *testing.T) {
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

	fm := &fakeMessenger{editErr: ErrMessageGone, postedRef: "new-repost-ref"}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.editCalls != 1 {
		t.Errorf("EditCard calls = %d, want 1", fm.editCalls)
	}
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1 (repost after stale)", fm.postCalls)
	}
}

// TestProcessCardUpdate_editRejectedRepost verifies the STALE→repost path
// when EditCard returns ErrEditRejected.
func TestProcessCardUpdate_editRejectedRepost(t *testing.T) {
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

	fm := &fakeMessenger{editErr: ErrEditRejected}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.postCalls != 1 {
		t.Errorf("PostCard calls = %d, want 1", fm.postCalls)
	}
}

// TestProcessCardUpdate_throttled verifies the 30s coalescing throttle:
// a non-count-changing reason within 30s of the last edit is skipped.
func TestProcessCardUpdate_throttled(t *testing.T) {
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
		State:           models4togd.CardStateDirty,
		MessageRef:      "old-ref",
		RenderedVersion: "old-hash",
		LastEditAt:      now.Add(-5 * time.Second), // within 30s throttle
	}, now)

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentChanged, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.editCalls != 0 || fm.postCalls != 0 {
		t.Errorf("expected throttled no-op; PostCard=%d EditCard=%d", fm.postCalls, fm.editCalls)
	}
}

// TestProcessCardUpdate_archivedNeverEdited verifies that an archived card is
// never edited, regardless of the trigger reason.
func TestProcessCardUpdate_archivedNeverEdited(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)
	seedCardForCardTest(t, db, &models4togd.SpotDayCardDbo{
		Platform:    "telegram",
		GroupChatID: "g1",
		SpotID:      "s1",
		Date:        "2026-07-18",
		State:       models4togd.CardStateArchived,
		MessageRef:  "old-ref",
	}, now)

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, db, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.editCalls != 0 || fm.postCalls != 0 {
		t.Errorf("archived card must never be edited; PostCard=%d EditCard=%d", fm.postCalls, fm.editCalls)
	}
}

func TestProcessCardUpdate_noSpotDayYet(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	seedSpotForCardTest(t, db, "s1", "Beach")
	seedBindingForCardTest(t, db, "s1", "telegram", "g1", now)

	injDB := recordErrorInjectorDB{
		DB: db,
		injectedErrors: map[int]error{
			3: dalrecord.ErrRecordNotFound,
		},
	}

	fm := &fakeMessenger{}
	err := ProcessCardUpdate(ctx, injDB, fm, "s1", "telegram", "g1", "2026-07-18", nil, ReasonIntentCreated, now)
	if err != nil {
		t.Fatalf("ProcessCardUpdate: %v", err)
	}
	if fm.postCalls != 1 {
		t.Errorf("expected 1 PostCard call, got %d", fm.postCalls)
	}
}
