package facade4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/dalgo/recordset"
	"github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

func TestFacade_DB(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	f := newTestFacade(db)
	if f.DB() != db {
		t.Error("DB() should return the injected database")
	}
}

// ---- runUserExtWorker persistence branches (direct unit tests) ----

func TestRunUserExtWorker_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update error"))

	f := newMockTxFacade(t, mockTx)
	err := f.runUserExtWorker(context.Background(), "u1", func(_ context.Context, _ dal.ReadwriteTransaction, params *userExtWorkerParams) error {
		markFound(params.UserExt.Record)
		params.UserExt.Record.MarkAsChanged()
		params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldName("activities", []string{"run"}))
		return nil
	})
	if err == nil {
		t.Error("expected error from Update(userExt), got nil")
	}
}

func TestRunUserExtWorker_SetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).Return(errors.New("set error"))

	f := newMockTxFacade(t, mockTx)
	err := f.runUserExtWorker(context.Background(), "u1", func(_ context.Context, _ dal.ReadwriteTransaction, params *userExtWorkerParams) error {
		markFound(params.UserExt.Record)
		params.UserExt.Record.MarkAsChanged()
		// no updates queued → rewrite via Set
		return nil
	})
	if err == nil {
		t.Error("expected error from Set(userExt), got nil")
	}
}

func TestRunUserExtWorker_InsertError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert error"))

	f := newMockTxFacade(t, mockTx)
	err := f.runUserExtWorker(context.Background(), "u1", func(_ context.Context, _ dal.ReadwriteTransaction, params *userExtWorkerParams) error {
		markNotFound(params.UserExt.Record)
		params.UserExt.Record.MarkAsChanged()
		return nil
	})
	if err == nil {
		t.Error("expected error from Insert(userExt), got nil")
	}
}

func TestRunUserExtWorker_UpdatesWithoutChange(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	f := newMockTxFacade(t, mockTx)
	err := f.runUserExtWorker(context.Background(), "u1", func(_ context.Context, _ dal.ReadwriteTransaction, params *userExtWorkerParams) error {
		markFound(params.UserExt.Record)
		params.UserExtUpdates = append(params.UserExtUpdates, update.ByFieldName("activities", []string{"run"}))
		return nil // updates queued but record NOT marked as changed
	})
	if err == nil {
		t.Error("expected consistency error, got nil")
	}
}

// ---- SetIntent extra branches ----

func TestSetIntent_CoPresenceWarnNonFatal(t *testing.T) {
	// A failing EdgeWriter must NOT fail SetIntent (SYS-CP-010 is non-fatal).
	f := newMemFacade()
	f.edges.writeErr = errors.New("edge write failed")
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	// Pre-seed the spot-day with ANOTHER user's eligible intent so the
	// co-presence evaluation finds a pair and hits the failing port.
	req := validSetIntentRequest()
	date := req.Arrival.Format(time.DateOnly)
	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"other-int": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodYes, TimeArrival: "00:00", TimeDeparture: "23:59", Activities: []string{"run"},
		}},
	})
	// Seed the other intent record too (referenced by the spot-day).
	seedIntentWithDate(t, f.db, "sp1", "other-int", "u2", date)

	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("SetIntent must not fail on co-presence errors: %v", err)
	}
}

func TestSetIntentTxWorker_DayIntentWithoutID(t *testing.T) {
	// A spot-day intents map keyed by "" yields dayIntent without an ID.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected 'dayIntent returned without ID' error, got nil")
	}
}

func TestSetIntentTxWorker_SpotDayValidateError(t *testing.T) {
	// The spot-day carries an INVALID other intent → Validate fails before save.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			markFound(records[0])
			markFound(records[1])
			markFound(records[2])
			if dbo, ok := records[1].Data().(*models4togd.SpotDayDbo); ok {
				dbo.Intents = map[string]*models4togd.SpotDayIntent{
					"bad": {}, // invalid other intent
				}
			}
			return nil
		})
	// New intent insert succeeds and assigns an ID.
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record, _ ...dal.InsertOption) error {
			r.Key().ID = "int-gen"
			return nil
		})

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected spotDay.Validate error, got nil")
	}
}

func TestSetIntent_MaterialChangeSchedulerError(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	req := validSetIntentRequest()
	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("first SetIntent: %v", err)
	}
	f.scheduler.err = errors.New("enqueue failed")
	req.Likelihood = models4togd.LikelihoodYes // material change
	if _, err := f.SetIntent(context.Background(), "u1", req); err == nil {
		t.Error("expected error from failing scheduler on material change, got nil")
	}
}

// ---- DeleteIntent: spot-day not existing → Insert branch ----

func TestDeleteIntent_SpotDayNotExisting_Insert(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				// Spot-day data present but record marked as NOT existing.
				markNotFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDayDbo); ok {
					dbo.Intents = map[string]*models4togd.SpotDayIntent{
						"int1":  {UserID: "u1", UserTitle: "U", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00"}},
						"other": {UserID: "u2", UserTitle: "V", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "11:00"}},
					}
				}
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(nil)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Insert(spotDay), got nil")
	}
}

// ---- LoadUserIntents error branches ----

type loadQueryErrorDB struct {
	dal.DB
	queryErr error
}

func (d loadQueryErrorDB) ExecuteQueryToRecordsReader(_ context.Context, _ dal.Query) (dal.RecordsReader, error) {
	return nil, d.queryErr
}

func (d loadQueryErrorDB) ExecuteQueryToRecordsetReader(_ context.Context, _ dal.Query, _ ...recordset.Option) (dal.RecordsetReader, error) {
	return nil, d.queryErr
}

func TestLoadUserIntents_QueryError(t *testing.T) {
	f := newTestFacade(loadQueryErrorDB{DB: sneatcoretesting.NewMemoryDB(), queryErr: errors.New("query failed")})
	if _, _, err := f.LoadUserIntents(context.Background(), 10, "u1", ""); err == nil {
		t.Error("expected query error, got nil")
	}
}

// getMultiErrorDB wraps a dal.DB and fails GetMulti (used to cover the
// spot-records fetch error branch in LoadUserIntents).
type getMultiErrorDB struct {
	dal.DB
	err error
}

func (d getMultiErrorDB) GetMulti(_ context.Context, _ []record.Record) error {
	return d.err
}

func TestLoadUserIntents_SpotGetMultiError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	tomorrow := time.Now().Add(24 * time.Hour).Format(time.DateOnly)
	f0 := newTestFacade(memDB)
	_ = f0
	seedIntentWithDateDB(t, memDB, "sp1", "int1", "u1", tomorrow)

	f := newTestFacade(getMultiErrorDB{DB: memDB, err: errors.New("get multi failed")})
	_, _, err := f.LoadUserIntents(context.Background(), 10, "u1", "")
	if err == nil {
		t.Error("expected error from spots GetMulti, got nil")
	}
}

// seedIntentWithDateDB is seedIntentWithDate for an explicit db handle.
func seedIntentWithDateDB(t *testing.T, db dal.DB, spotID, intentID, userID, date string) {
	t.Helper()
	seedIntentWithDate(t, db, spotID, intentID, userID, date)
}

// ---- CreateSpot extra branches ----

func TestCreateSpot_TogdUserInvalid(t *testing.T) {
	f := newMemFacade()
	// Seed a togd user with an INVALID spot brief (empty title).
	togdUser := models4togd.NewUserTogetheredEntry("u1")
	togdUser.Data.Spots = map[string]*models4togd.SpotBrief{"spX": {}}
	seedRecordUnvalidated(t, f.db, togdUser.Record)

	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error for invalid stored togd user, got nil")
	}
}

func TestCreateSpotWorker_ExistingSpotDifferentBase(t *testing.T) {
	// The spotCode-matched spot has a different base and location items remain
	// → the slug loop retries with the next location item.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			switch seq {
			case 1:
				markNotFound(r) // togdUser: new
				return record.ErrRecordNotFound
			case 2:
				// spotCode: found, references spot sp1
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotCodeDbo); ok {
					dbo.SpotID = "sp1"
				}
				return nil
			case 3:
				// spot sp1: found with a DIFFERENT base
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDbo); ok {
					dbo.Title = "Different Title"
					dbo.CreatedBy = "u1"
					dbo.CreatedAt = time.Now()
				}
				return nil
			default:
				// second slug attempt: spotCode not found → new spot
				markNotFound(r)
				return record.ErrRecordNotFound
			}
		}).Times(4)
	// New spot + spotCode + togdUser inserts succeed.
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(nil).Times(3)

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	req.Country = "Ireland"
	spot, _, err := f.CreateSpot(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot (different base retry): %v", err)
	}
	if spot.ID == "" {
		t.Error("expected new spot ID after slug retry")
	}
}

func TestCreateSpotWorker_UpdateSpotActivitiesError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			switch seq {
			case 1:
				markNotFound(r)
				return record.ErrRecordNotFound
			case 2:
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotCodeDbo); ok {
					dbo.SpotID = "sp1"
				}
				return nil
			default:
				// spot: found, SAME base (matched), no "swim" activity yet
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDbo); ok {
					dbo.Title = "Spot"
					dbo.CreatedBy = "u1"
					dbo.CreatedAt = time.Now()
				}
				return nil
			}
		}).Times(3)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update activities error"))

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	req.Activities = []string{"swim"}
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Update(spot activities), got nil")
	}
}

func TestCreateSpotWorker_UpdateTogdUserError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r) // togdUser exists (empty, valid)
				return nil
			}
			markNotFound(r) // spotCode: not found → new spot
			return record.ErrRecordNotFound
		}).Times(2)
	insertSeq := 0
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record, _ ...dal.InsertOption) error {
			insertSeq++
			return nil // spot + spotCode inserts succeed
		}).Times(2)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update togd user error"))

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Update(togdUser), got nil")
	}
}

func TestCreateSpotWorker_InsertTogdUserError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markNotFound(r) // togdUser new; spotCode not found
			return record.ErrRecordNotFound
		}).Times(2)
	insertSeq := 0
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record, _ ...dal.InsertOption) error {
			insertSeq++
			if insertSeq <= 2 {
				return nil // spot + spotCode inserts succeed
			}
			return errors.New("insert togd user error")
		}).Times(3)

	f := newMockTxFacade(t, mockTx)
	req := CreateSpotRequest{}
	req.Title = "Spot"
	if _, _, err := f.CreateSpot(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Insert(togdUser), got nil")
	}
}

// ---- favorites worker error branches ----

func TestAddSpotToFavoritesWorker_GetMultiError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("get multi error"))

	f := newMockTxFacade(t, mockTx)
	if _, _, err := f.AddSpot(context.Background(), "u1", AddSpotToFavoritesRequest{SpotID: "sp1"}); err == nil {
		t.Error("expected error from GetMulti, got nil")
	}
}

func TestAddSpotToFavoritesWorker_AnyRecordError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, records []record.Record) error {
			records[0].SetError(errors.New("spot record error"))
			markFound(records[1])
			return nil
		})

	f := newMockTxFacade(t, mockTx)
	if _, _, err := f.AddSpot(context.Background(), "u1", AddSpotToFavoritesRequest{SpotID: "sp1"}); err == nil {
		t.Error("expected error from record error, got nil")
	}
}

func TestRemoveSpotFromFavoritesWorker_GetMultiError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("get multi error"))

	f := newMockTxFacade(t, mockTx)
	if _, _, err := f.RemoveSpotFromFavorites(context.Background(), "u1", RemoveSpotFromFavoritesRequest{SpotID: "sp1"}); err == nil {
		t.Error("expected error from GetMulti, got nil")
	}
}

// ---- SetSpotTimezone get error ----

func TestSetSpotTimezone_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetSpotTimezone(context.Background(), "sp1", time.UTC); err == nil {
		t.Error("expected error from Get(spot), got nil")
	}
}

// ---- RemoveUserActivity without stored record ----

func TestRemoveUserActivity_NewUserExt(t *testing.T) {
	f := newMemFacade()
	if _, err := f.RemoveUserActivity(context.Background(), "u1", "run"); err != nil {
		t.Fatalf("RemoveUserActivity (no user ext record): %v", err)
	}
}
