package facade4togd

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/strongoapp/with"
	"go.uber.org/mock/gomock"
)

// ---- port fakes ----

// fakeUsers is a UserBriefProvider fake: briefs by userID; unknown users error.
type fakeUsers struct {
	briefs map[string]UserBrief
	err    error
}

func (f *fakeUsers) GetUserBrief(_ context.Context, userID string) (UserBrief, error) {
	if f.err != nil {
		return UserBrief{}, f.err
	}
	if f.briefs != nil {
		if brief, ok := f.briefs[userID]; ok {
			return brief, nil
		}
	}
	return UserBrief{}, errors.New("user not found: " + userID)
}

// fakeEdges records EdgeWriter calls; optionally failing.
type fakeEdges struct {
	mu        sync.Mutex
	written   []CoAttendeeEdge
	removed   [][2]string // (spotID, intentID)
	writeErr  error
	removeErr error
}

func (f *fakeEdges) WriteCoAttendeeEdge(_ context.Context, edge CoAttendeeEdge) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.written = append(f.written, edge)
	return nil
}

func (f *fakeEdges) RemoveCoAttendeeEdges(_ context.Context, spotID, intentID string) error {
	if f.removeErr != nil {
		return f.removeErr
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.removed = append(f.removed, [2]string{spotID, intentID})
	return nil
}

// fakeSpotSpaces records EnsureSpotSpace calls; optionally failing.
type fakeSpotSpaces struct {
	mu      sync.Mutex
	ensured []string
	err     error
}

func (f *fakeSpotSpaces) EnsureSpotSpace(_ context.Context, spotID string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ensured = append(f.ensured, spotID)
	return models4togd.SpotSpaceID(spotID), nil
}

// fakeScheduler records IntentScheduler calls; optionally failing.
type fakeScheduler struct {
	mu      sync.Mutex
	created [][2]string // (spotID, intentID)
	changed [][2]string
	err     error
}

func (f *fakeScheduler) ScheduleIntentCreated(_ context.Context, spotID, intentID string) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.created = append(f.created, [2]string{spotID, intentID})
	return nil
}

func (f *fakeScheduler) ScheduleIntentChanged(_ context.Context, spotID, intentID string) error {
	if f.err != nil {
		return f.err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.changed = append(f.changed, [2]string{spotID, intentID})
	return nil
}

// testFacade bundles a Facade with its fakes for assertions.
type testFacade struct {
	Facade
	db         dal.DB
	users      *fakeUsers
	edges      *fakeEdges
	spotSpaces *fakeSpotSpaces
	scheduler  *fakeScheduler
}

// newTestFacade builds a Facade over the given DB with fresh fakes.
// A default brief is registered for user "u1".
func newTestFacade(db dal.DB) *testFacade {
	users := &fakeUsers{briefs: map[string]UserBrief{
		"u1": {FullName: "User One"},
	}}
	edges := &fakeEdges{}
	spotSpaces := &fakeSpotSpaces{}
	scheduler := &fakeScheduler{}
	return &testFacade{
		Facade:     NewFacade(db, users, edges, spotSpaces, scheduler),
		db:         db,
		users:      users,
		edges:      edges,
		spotSpaces: spotSpaces,
		scheduler:  scheduler,
	}
}

// newMemFacade builds a test Facade over a fresh in-memory DB.
func newMemFacade() *testFacade {
	return newTestFacade(sneatcoretesting.NewMemoryDB())
}

// newMockTxFacade builds a test Facade over a mock DB that runs read-write
// transaction workers against the given mock transaction.
func newMockTxFacade(t *testing.T, mockTx *mock_dal.MockReadwriteTransaction) *testFacade {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockDB := mock_dal.NewMockBackend(ctrl)
	mockDB.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
	mockDB.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			return worker(ctx, mockTx)
		}).AnyTimes()
	// The post-commit co-presence evaluation opens a readonly transaction;
	// it is a no-op for these write-path error tests.
	mockDB.EXPECT().RunReadonlyTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil).AnyTimes()
	return newTestFacade(dal.NewDB(mockDB))
}

// newMockReadFacade builds a test Facade over a mock DB that runs readonly
// transaction workers against the given mock read transaction.
func newMockReadFacade(t *testing.T, mockTx *mock_dal.MockReadTransaction) *testFacade {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockDB := mock_dal.NewMockBackend(ctrl)
	mockDB.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
	mockDB.EXPECT().RunReadonlyTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.ROTxWorker, _ ...dal.TransactionOption) error {
			return worker(ctx, mockTx)
		}).AnyTimes()
	return newTestFacade(dal.NewDB(mockDB))
}

// markFound marks a record as existing (no error).
func markFound(r dalrecord.Record) {
	r.SetError(nil)
}

// markNotFound marks a record as not found.
func markNotFound(r dalrecord.Record) {
	r.SetError(dalrecord.ErrRecordNotFound)
}

// seedRecord inserts a record into the DB inside a transaction.
func seedRecord(t *testing.T, db dal.DB, record dalrecord.Record) {
	t.Helper()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, record)
	}); err != nil {
		t.Fatalf("seedRecord failed: %v", err)
	}
}

// seedRecordUnvalidated is seedRecord for records that are deliberately
// invalid (e.g. a corrupted stored intent/togd-user), for tests that exercise
// the facade's handling of bad data already in storage rather than the happy
// path. It uses dal.WithoutValidation, dalgo's documented escape hatch for
// "writing a record that is known invalid".
func seedRecordUnvalidated(t *testing.T, db dal.DB, record dalrecord.Record) {
	t.Helper()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(ctx, record)
	}); err != nil {
		t.Fatalf("seedRecordUnvalidated failed: %v", err)
	}
}

// seedSpot seeds a minimal valid spot record.
func seedSpot(t *testing.T, db dal.DB, spotID, title string) {
	t.Helper()
	spot := models4togd.NewSpotEntry(spotID)
	spot.Data.Title = title
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	seedRecord(t, db, spot.Record)
}

// seedIntent seeds a minimal valid intent into the DB at its spot-space key.
func seedIntent(t *testing.T, db dal.DB, spotID, intentID, userID string) {
	t.Helper()
	intent := models4togd.NewIntentEntry(spotID, intentID)
	intent.Data.Date = "2025-08-01"
	intent.Data.UserID = userID
	intent.Data.SpotID = spotID
	intent.Data.CreatedOn = "test"
	intent.Data.CreatedAtField = with.CreatedAtField{CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	intent.Data.Likelihood = models4togd.LikelihoodLikely
	intent.Data.Activities = []string{"run"}
	intent.Data.TimeArrival = "10:00"
	seedRecord(t, db, intent.Record)
}

// seedTogdUser seeds an existing (empty) UserTogetheredEntry in the DB.
func seedTogdUser(t *testing.T, db dal.DB, userID string) {
	t.Helper()
	togdUser := models4togd.NewUserTogetheredEntry(userID)
	seedRecord(t, db, togdUser.Record)
}
