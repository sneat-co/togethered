package facade4togd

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

func seedIntentWithDate(t *testing.T, db dal.DB, spotID, intentID, userID, date string) {
	t.Helper()
	intent := models4togd.NewIntentEntry(spotID, intentID)
	intent.Data.Date = date
	intent.Data.SpotID = spotID
	intent.Data.UserID = userID
	intent.Data.CreatedOn = "test"
	intent.Data.CreatedAt = time.Now()
	intent.Data.Likelihood = models4togd.LikelihoodLikely
	intent.Data.Activities = []string{"run"}
	intent.Data.TimeArrival = "10:00"
	seedRecord(t, db, intent.Record)
}

func TestDeleteIntent_ValidationError(t *testing.T) {
	f := newMemFacade()
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{}); err == nil {
		t.Error("expected validation error, got nil")
	}
}

// TestDeleteIntent_IntentNotFound exercises the intent-not-found no-op path.
func TestDeleteIntent_IntentNotFound(t *testing.T) {
	f := newMemFacade()
	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "missing"})
	if err != nil {
		t.Fatalf("DeleteIntent (not found): %v", err)
	}
}

func TestDeleteIntent_WithSpotDay_SingleIntent(t *testing.T) {
	f := newMemFacade()

	intentDate := time.Now().UTC().Truncate(24 * time.Hour)
	dateStr := intentDate.Format(time.DateOnly)

	seedIntentWithDate(t, f.db, "sp1", "int1", "u1", dateStr)

	// Seed spotDay with only this intent
	spotDay := models4togd.NewSpotDayEntry("sp1", intentDate)
	spotDay.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"int1": {
			UserID:    "u1",
			UserTitle: "User One",
			IntentBase: models4togd.IntentBase{
				Activities:  []string{"run"},
				Likelihood:  models4togd.LikelihoodLikely,
				TimeArrival: "10:00",
			},
		},
	}
	seedRecord(t, f.db, spotDay.Record)

	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"})
	if err != nil {
		t.Fatalf("DeleteIntent (single intent in spotDay): %v", err)
	}
}

// TestDeleteIntent_SpotDayNotFound exercises delete of intent when spotDay is missing.
func TestDeleteIntent_SpotDayNotFound(t *testing.T) {
	f := newMemFacade()

	intentDate := time.Now().UTC().Truncate(24 * time.Hour)
	dateStr := intentDate.Format(time.DateOnly)

	seedIntentWithDate(t, f.db, "sp1", "int2", "u1", dateStr)

	// No spotDay — should return nil (not-found is no-op)
	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int2"})
	if err != nil {
		t.Fatalf("DeleteIntent (spotDay not found): %v", err)
	}
}

// TestDeleteIntent_WithSpotDay_MultipleIntents exercises intent removal from a
// spotDay with multiple intents.
func TestDeleteIntent_WithSpotDay_MultipleIntents(t *testing.T) {
	f := newMemFacade()

	intentDate := time.Now().UTC().Truncate(24 * time.Hour)
	dateStr := intentDate.Format(time.DateOnly)

	seedIntentWithDate(t, f.db, "sp1", "int3", "u1", dateStr)

	// SpotDay has TWO intents — after deletion one remains
	spotDay := models4togd.NewSpotDayEntry("sp1", intentDate)
	spotDay.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"int3": {
			UserID:    "u1",
			UserTitle: "User One",
			IntentBase: models4togd.IntentBase{
				Activities:  []string{"run"},
				Likelihood:  models4togd.LikelihoodLikely,
				TimeArrival: "10:00",
			},
		},
		"int_other": {
			UserID:    "u2",
			UserTitle: "User Two",
			IntentBase: models4togd.IntentBase{
				Activities:  []string{"swim"},
				Likelihood:  models4togd.LikelihoodMaybe,
				TimeArrival: "11:00",
			},
		},
	}
	seedRecord(t, f.db, spotDay.Record)

	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int3"})
	if err != nil {
		t.Fatalf("DeleteIntent (multiple intents): %v", err)
	}
}

// TestDeleteIntent_IntentNotInSpotDay exercises the branch where the intent
// exists but is not registered in the spot-day.
func TestDeleteIntent_IntentNotInSpotDay(t *testing.T) {
	f := newMemFacade()

	intentDate := time.Now().UTC().Truncate(24 * time.Hour)
	dateStr := intentDate.Format(time.DateOnly)

	seedIntentWithDate(t, f.db, "sp1", "int4", "u1", dateStr)

	spotDay := models4togd.NewSpotDayEntry("sp1", intentDate)
	spotDay.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"int_other": {
			UserID:    "u2",
			UserTitle: "User Two",
			IntentBase: models4togd.IntentBase{
				Activities:  []string{"swim"},
				Likelihood:  models4togd.LikelihoodMaybe,
				TimeArrival: "11:00",
			},
		},
	}
	seedRecord(t, f.db, spotDay.Record)

	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int4"})
	if err != nil {
		t.Fatalf("DeleteIntent (intent not in spotDay): %v", err)
	}
}

// TestDeleteIntent_BadDate exercises the GetDate parse error branch.
func TestDeleteIntent_BadDate(t *testing.T) {
	f := newMemFacade()

	intent := models4togd.NewIntentEntry("sp1", "int5")
	intent.Data.Date = "not-a-date"
	intent.Data.SpotID = "sp1"
	intent.Data.UserID = "u1"
	seedRecordUnvalidated(t, f.db, intent.Record)

	_, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int5"})
	if err == nil {
		t.Error("expected error for bad intent date, got nil")
	}
}

// ---- mock error branches ----

func TestDeleteIntent_GetIntentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Get(intent), got nil")
	}
}

// fillIntentRecord populates a mock-fetched intent record.
func fillIntentRecord(r record.Record, spotID, userID, date string) {
	markFound(r)
	if dbo, ok := r.Data().(*models4togd.IntentDbo); ok {
		dbo.Date = date
		dbo.SpotID = spotID
		dbo.UserID = userID
		dbo.Likelihood = models4togd.LikelihoodLikely
		dbo.TimeArrival = "10:00"
		dbo.Activities = []string{"run"}
		dbo.CreatedOn = "test"
		if dbo.CreatedAt.IsZero() {
			dbo.CreatedAt = time.Now()
		}
	}
}

func TestDeleteIntent_GetSpotDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
				return nil
			}
			return errors.New("spot day get error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Get(spotDay), got nil")
	}
}

func TestDeleteIntent_DeleteIntentKeyError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDayDbo); ok {
					dbo.Intents = map[string]*models4togd.SpotDayIntent{"int1": {UserID: "u1", UserTitle: "U", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00"}}}
				}
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(errors.New("delete error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Delete(intent), got nil")
	}
}

func TestDeleteIntent_DeleteSpotDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDayDbo); ok {
					dbo.Intents = map[string]*models4togd.SpotDayIntent{"int1": {UserID: "u1", UserTitle: "U", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00"}}}
				}
			}
			return nil
		}).Times(2)
	delSeq := 0
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ *record.Key) error {
			delSeq++
			if delSeq == 1 {
				return nil // intent delete succeeds
			}
			return errors.New("spot day delete error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Delete(spotDay), got nil")
	}
}

func TestDeleteIntent_UpdateSpotDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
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
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from Update(spotDay), got nil")
	}
}

func TestDeleteIntent_SpotDayValidateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.SpotDayDbo); ok {
					dbo.Intents = map[string]*models4togd.SpotDayIntent{
						"int1":  {UserID: "u1", UserTitle: "U", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00"}},
						"other": {}, // invalid remaining intent → Validate fails
					}
				}
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(nil)

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected error from spotDay.Validate(), got nil")
	}
}

func TestDeleteIntent_NoDocumentToUpdate(t *testing.T) {
	// tx.Update fails with "No document to update" → falls back to Insert.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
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
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("No document to update"))
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(nil)

	f := newMockTxFacade(t, mockTx)
	// After a successful fallback Insert the error is cleared (err is
	// reassigned by the Insert call) — behavior preserved in the move.
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err != nil {
		t.Errorf("expected nil after successful fallback insert, got: %v", err)
	}
}

func TestDeleteIntent_NoDocumentToUpdate_InsertError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			} else {
				markFound(r)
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
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("No document to update"))
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.DeleteIntent(context.Background(), DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}); err == nil {
		t.Error("expected insert error, got nil")
	}
}
