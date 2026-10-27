package facade4togd

// ensure_spot_day_card_err_test.go — error-branch tests for EnsureSpotDayCard
// that require mock-level DB control.

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

// newMockDBFacade builds a Facade over a freshly-controlled MockBackend.
func newMockDBFacade(t *testing.T) (*testFacade, *mock_dal.MockBackend) {
	t.Helper()
	ctrl := gomock.NewController(t)
	mockDB := mock_dal.NewMockBackend(ctrl)
	mockDB.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
	return newTestFacade(dal.NewDB(mockDB)), mockDB
}

// fillGetBinding fills a Get call sequence for the reverse + forward binding lookups.
// It marks both records as found with the given spotID.
func setupBindingGetCalls(mockDB *mock_dal.MockBackend, spotID, platform, chatID string) {
	callSeq := 0
	mockDB.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			callSeq++
			markFound(r)
			switch callSeq {
			case 1:
				// Reverse lookup: GroupChatBindingDbo
				if dbo, ok := r.Data().(*models4togd.GroupChatBindingDbo); ok {
					dbo.SpotID = spotID
					dbo.Platform = platform
					dbo.GroupChatID = chatID
				}
			case 2:
				// Forward binding: GroupBindingDbo
				if dbo, ok := r.Data().(*models4togd.GroupBindingDbo); ok {
					dbo.SpotID = spotID
					dbo.Platform = platform
					dbo.GroupChatID = chatID
					dbo.CreatedBy = "u1"
					dbo.CreatedAt = time.Now()
				}
			}
			return nil
		}).Times(2)
}

// ---- Spot record error after GetMulti succeeds with record-level error ----

func TestEnsureSpotDayCard_SpotRecordError(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	// GetMulti returns no error but spot.Record has an error set.
	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			records[0].SetError(errors.New("spot record error"))
			markNotFound(records[1])
			markNotFound(records[2])
			return nil
		})
	// RunReadonlyTransaction is not expected (early return).

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error from spot record error, got nil")
	}
}

// ---- Spot-day record error (non-not-found) ----

func TestEnsureSpotDayCard_SpotDayRecordError(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			// Spot: found OK
			markFound(records[0])
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Beach"
			}
			// SpotDay: non-not-found error
			records[1].SetError(errors.New("spot-day db error"))
			// Card: not found
			markNotFound(records[2])
			return nil
		})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error from spot-day record error, got nil")
	}
}

// ---- No spot-day (not-found → intents = empty map) ----

func TestEnsureSpotDayCard_SpotDayNotFound(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			// Spot: found OK
			markFound(records[0])
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Beach"
			}
			// SpotDay: not found → intents = {}
			markNotFound(records[1])
			// Card: not found (new card)
			markNotFound(records[2])
			return nil
		})

	// The insert transaction for the new card.
	mockDB.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			ctrl := gomock.NewController(t)
			mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
			// Re-check inside tx: not found → insert
			mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, r record.Record) error {
					markNotFound(r)
					return record.ErrRecordNotFound
				})
			mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(nil)
			return worker(ctx, mockTx)
		})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	result, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("expected no error when spotDay not found, got: %v", err)
	}
	if result.Content.GoingCount != 0 {
		t.Errorf("expected GoingCount=0 when no spot-day intents, got %d", result.Content.GoingCount)
	}
}

// ---- Race condition: card already created inside tx ----

func TestEnsureSpotDayCard_CardAlreadyCreatedInTx(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			markFound(records[0])
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Beach"
			}
			markNotFound(records[1])
			// Card: not found (triggers the tx path)
			markNotFound(records[2])
			return nil
		})

	// Inside the tx re-check: card exists (another handler beat us to it).
	mockDB.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			ctrl := gomock.NewController(t)
			mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
			mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, r record.Record) error {
					// Simulate: another handler created the card already.
					markFound(r)
					if dbo, ok := r.Data().(*models4togd.SpotDayCardDbo); ok {
						dbo.Platform = "telegram"
						dbo.GroupChatID = "g1"
						dbo.SpotID = "s1"
						dbo.Date = "2026-07-18"
						dbo.State = models4togd.CardStateLive
						dbo.MessageRef = "msg-existing"
						dbo.CreatedAt = time.Now()
					}
					return nil
				})
			return worker(ctx, mockTx)
		})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	result, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("race-condition path should not error, got: %v", err)
	}
	// The existing card is used; NeedsPost follows from card state.
	_ = result
}

// ---- Tx re-check error inside card creation ----

func TestEnsureSpotDayCard_TxGetCheckError(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			markFound(records[0])
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Beach"
			}
			markNotFound(records[1])
			markNotFound(records[2])
			return nil
		})

	mockDB.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			ctrl := gomock.NewController(t)
			mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
			mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("tx check error"))
			return worker(ctx, mockTx)
		})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error from tx Get check, got nil")
	}
}

// ---- Create projection error (tx Insert fails) ----

func TestEnsureSpotDayCard_CreateProjectionError(t *testing.T) {
	f, mockDB := newMockDBFacade(t)

	setupBindingGetCalls(mockDB, "s1", "telegram", "g1")

	mockDB.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			markFound(records[0])
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				dbo.Title = "Beach"
			}
			markNotFound(records[1])
			markNotFound(records[2])
			return nil
		})

	mockDB.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, worker dal.RWTxWorker, _ ...dal.TransactionOption) error {
			ctrl := gomock.NewController(t)
			mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
			// Re-check: not found → Insert fails
			mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
				DoAndReturn(func(_ context.Context, r record.Record) error {
					markNotFound(r)
					return record.ErrRecordNotFound
				})
			mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert projection error"))
			return worker(ctx, mockTx)
		})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error from create projection failure, got nil")
	}
}
