package delayed4togd

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/recordset"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// fakeSender records AddNotification calls; optionally failing with err.
type fakeSender struct {
	mu  sync.Mutex
	got []AddNotificationRequest
	err error
}

func (f *fakeSender) AddNotification(_ context.Context, r AddNotificationRequest) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, r)
	return f.err
}

// getErrorDB wraps a dal.DB and returns a fixed error from Get().
type getErrorDB struct {
	dal.DB
	getErr error
}

func (d getErrorDB) Get(_ context.Context, _ record.Record) error {
	return d.getErr
}

// queryErrorDB wraps a dal.DB and returns a fixed error from ExecuteQueryToRecordsReader.
// This covers the dal.ExecuteQueryAndReadAllToRecords error path inside loadSubscriptions.
type queryErrorDB struct {
	dal.DB
	queryErr error
}

func (d queryErrorDB) ExecuteQueryToRecordsReader(_ context.Context, _ dal.Query) (dal.RecordsReader, error) {
	return nil, d.queryErr
}

func (d queryErrorDB) ExecuteQueryToRecordsetReader(_ context.Context, _ dal.Query, _ ...recordset.Option) (dal.RecordsetReader, error) {
	return nil, d.queryErr
}

// seedIntent inserts an IntentDbo record into the in-memory DB at its
// spot-space key. Callers set only the fields their test cares about; any
// other field IntentDbo.Validate requires is backfilled here with a fixed,
// otherwise-inert value, so a test exercising e.g. Activities routing doesn't
// have to restate Date/Likelihood/TimeArrival/CreatedOn/CreatedAt boilerplate.
func seedIntent(t *testing.T, db dal.DB, spotID, id string, data *models4togd.IntentDbo) {
	t.Helper()
	ctx := context.Background()
	entry := models4togd.NewIntentEntry(spotID, id)
	*entry.Data = *data
	if entry.Data.Date == "" {
		entry.Data.Date = "2026-07-14"
	}
	if entry.Data.Likelihood == "" {
		entry.Data.Likelihood = models4togd.LikelihoodYes
	}
	if entry.Data.TimeArrival == "" {
		entry.Data.TimeArrival = "12:00"
	}
	if entry.Data.CreatedOn == "" {
		entry.Data.CreatedOn = "test-bot@telegram"
	}
	if entry.Data.CreatedAt.IsZero() {
		entry.Data.CreatedAt = time.Now()
	}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, entry.Record)
	}); err != nil {
		t.Fatalf("seedIntent: %v", err)
	}
}

// seedIntentUnvalidated inserts an IntentDbo that is deliberately incomplete
// (e.g. missing SpotID), for tests that exercise the app's handling of
// legacy/corrupt records rather than the happy path. It uses
// dal.WithoutValidation, dalgo's documented escape hatch for "writing a
// record that is known invalid" — unlike seedIntent, it backfills nothing.
func seedIntentUnvalidated(t *testing.T, db dal.DB, spotID, id string, data *models4togd.IntentDbo) {
	t.Helper()
	ctx := context.Background()
	entry := models4togd.NewIntentEntry(spotID, id)
	*entry.Data = *data
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(ctx, entry.Record)
	}); err != nil {
		t.Fatalf("seedIntentUnvalidated: %v", err)
	}
}

func TestProcessIntentCreated_EmptyIntentID(t *testing.T) {
	// Empty intentID → logus.Errorf branch covered, then db.Get returns not-found → nil
	db := sneatcoretesting.NewMemoryDB()
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "   ")
	if err != nil {
		t.Errorf("unexpected error for empty intentID: %v", err)
	}
}

func TestProcessIntentCreated_IntentGetError(t *testing.T) {
	// db.Get returns a non-NotFound error → covers the return err branch
	wantErr := errors.New("internal db error")
	db := getErrorDB{DB: sneatcoretesting.NewMemoryDB(), getErr: wantErr}
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent1")
	if !errors.Is(err, wantErr) {
		t.Errorf("err = %v, want to wrap %v", err, wantErr)
	}
}

func TestProcessIntentCreated_IntentNotFound(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	// Intent not seeded → record not found → should return nil (user deleted it)
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "missing-intent")
	if err != nil {
		t.Errorf("expected nil for not-found intent, got: %v", err)
	}
}

func TestProcessIntentCreated_NoSpotID(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	seedIntentUnvalidated(t, db, "spot1", "intent1", &models4togd.IntentDbo{
		SpotID: "", // no spot in DBO → getSubscriptionsForIntent not called
		UserID: "user1",
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestProcessIntentCreated_WithSpotID_NoSubscribers(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent1", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Activities: []string{"swimming"},
		},
	})
	// No subscriptions seeded → subscribedUserIDs empty → returns nil
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent1")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetSubscriptionsForIntent_ActivitiesContainsAll(t *testing.T) {
	// When Activities already contains "*", the slices.Contains(activities, All)
	// branch is true so activities = intent.Data.Activities (not appended).
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent4", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Activities: []string{models4togd.All},
		},
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent4")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

// TestGetSubscriptionsForIntent_QueryError covers the loadSubscriptions branch
// where ExecuteQueryAndReadAllToRecords returns an error: the closure sets err
// and returns early. The error is silently discarded by
// getSubscriptionsForIntent (subscribedUserIDs stays empty → returns nil), so
// ProcessIntentCreated returns nil too.
func TestGetSubscriptionsForIntent_QueryError(t *testing.T) {
	queryErr := errors.New("query engine failure")
	memDB := sneatcoretesting.NewMemoryDB()
	seedIntent(t, memDB, "spot1", "intent-qerr", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
	})
	db := queryErrorDB{DB: memDB, queryErr: queryErr}

	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent-qerr")
	if err != nil {
		t.Errorf("expected nil (query error discarded), got: %v", err)
	}
}

func TestGetSubscriptionsForIntent_ManyActivities(t *testing.T) {
	// >10 activities → second batch loop iteration
	db := sneatcoretesting.NewMemoryDB()
	activities := make([]string, 11)
	for i := range activities {
		activities[i] = "activity" + string(rune('a'+i))
	}
	seedIntent(t, db, "spot1", "intent5", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Activities: activities,
		},
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent5")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestProcessIntentCreated_SenderError(t *testing.T) {
	// A failing NotificationSender surfaces as an error from ProcessIntentCreated.
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent-err", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "author1",
		Date:   "2026-07-14",
		IntentBase: models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodYes,
			Activities: []string{"swimming"},
		},
	})
	spotTarget := models4togd.NewFollowTarget(models4togd.FollowSpot, "spot1")
	seedSubscription(t, db, spotTarget, "subscriber1", []string{"swimming"}, []string{models4togd.All})

	sender := &fakeSender{err: errors.New("delivery failed")}
	err := ProcessIntentCreated(context.Background(), db, sender, "spot1", "intent-err")
	if err == nil {
		t.Error("expected error from failing sender")
	}
}

func TestProcessIntentCreated_ActivitiesWithAll(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	seedIntent(t, db, "spot1", "intent-all", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "user1",
		IntentBase: models4togd.IntentBase{
			Activities: []string{models4togd.All},
		},
	})
	err := ProcessIntentCreated(context.Background(), db, &fakeSender{}, "spot1", "intent-all")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}
