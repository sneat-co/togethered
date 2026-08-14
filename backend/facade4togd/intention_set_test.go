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

func validSetIntentRequest() SetIntentRequest {
	return SetIntentRequest{
		SpotID:     "sp1",
		Activities: []string{"run"},
		Likelihood: models4togd.LikelihoodLikely,
		Arrival:    time.Now().Add(2 * time.Hour).Truncate(time.Minute),
		CreatedOn:  "test",
	}
}

// ---- db-backed paths ----

func TestSetIntent_ValidationError(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetIntent(context.Background(), "u1", SetIntentRequest{}); err == nil {
		t.Error("expected validation error, got nil")
	}
}

func TestSetIntent_EmptyUserID(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetIntent(context.Background(), "", validSetIntentRequest()); err == nil {
		t.Error("expected error for empty userID, got nil")
	}
}

func TestSetIntent_UserBriefError(t *testing.T) {
	f := newMemFacade()
	if _, err := f.SetIntent(context.Background(), "unknown-user", validSetIntentRequest()); err == nil {
		t.Error("expected error for unknown user, got nil")
	}
}

func TestSetIntent_FullPath(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	intent, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest())
	if err != nil {
		t.Fatalf("SetIntent: %v", err)
	}
	if intent.ID == "" {
		t.Fatal("expected non-empty intent ID")
	}
	// The intent record lives in the spot's space.
	if s := intent.Key.String(); s != "spaces/spot~sp1/ext/togethered/intents/"+intent.ID {
		t.Errorf("intent key = %q", s)
	}
	// Creation schedules delayed processing with (spotID, intentID).
	if len(f.scheduler.created) != 1 || f.scheduler.created[0] != [2]string{"sp1", intent.ID} {
		t.Errorf("scheduler.created = %v", f.scheduler.created)
	}
	// The spot-day intent carries the user's display title from the brief.
	date, _ := time.Parse(time.DateOnly, intent.Data.Date)
	spotDay := models4togd.NewSpotDayEntry("sp1", date)
	if err := f.db.Get(context.Background(), spotDay.Record); err != nil {
		t.Fatalf("get spotDay: %v", err)
	}
	dayIntent := spotDay.Data.Intents[intent.ID]
	if dayIntent == nil || dayIntent.UserTitle != "User One" {
		t.Errorf("spot-day intent = %+v, want UserTitle 'User One'", dayIntent)
	}
}

func TestSetIntent_FreshSharedLinkUserInitializesExtensionAndIsIdempotent(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	f.users.briefs["fresh-web-user"] = UserBrief{FullName: "Fresh Web User"}

	req := validSetIntentRequest()
	req.Visibility = "public"
	first, err := f.SetIntent(context.Background(), "fresh-web-user", req)
	if err != nil {
		t.Fatalf("first SetIntent for fresh web user: %v", err)
	}

	userExt := models4togd.NewUserTogetheredEntry("fresh-web-user")
	if err := f.db.Get(context.Background(), userExt.Record); err != nil {
		t.Fatalf("fresh web user extension was not initialized: %v", err)
	}
	if !userExt.Record.Exists() {
		t.Fatal("fresh web user extension does not exist after first intent")
	}

	second, err := f.SetIntent(context.Background(), "fresh-web-user", req)
	if err != nil {
		t.Fatalf("idempotent second SetIntent: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("second intent ID = %q, want existing %q", second.ID, first.ID)
	}
	if len(f.scheduler.created) != 1 {
		t.Fatalf("ScheduleIntentCreated calls = %d, want 1", len(f.scheduler.created))
	}
	if len(f.scheduler.changed) != 0 {
		t.Fatalf("ScheduleIntentChanged calls = %d, want 0 for idempotent update", len(f.scheduler.changed))
	}
}

func TestSetIntent_UpdateExisting_MaterialChange(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	req := validSetIntentRequest()
	intent, err := f.SetIntent(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("first SetIntent: %v", err)
	}

	// Raise likelihood — material change → ScheduleIntentChanged.
	req.Likelihood = models4togd.LikelihoodYes
	updated, err := f.SetIntent(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("second SetIntent: %v", err)
	}
	if updated.ID != intent.ID {
		t.Errorf("expected same intent ID %q, got %q", intent.ID, updated.ID)
	}
	if len(f.scheduler.changed) != 1 {
		t.Errorf("scheduler.changed = %v, want 1 call", f.scheduler.changed)
	}
}

func TestSetIntent_UpdateExisting_NoMaterialChange(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	req := validSetIntentRequest()
	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("first SetIntent: %v", err)
	}
	// Same request again — no material change → no ScheduleIntentChanged.
	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("second SetIntent: %v", err)
	}
	if len(f.scheduler.changed) != 0 {
		t.Errorf("scheduler.changed = %v, want none", f.scheduler.changed)
	}
}

func TestSetIntent_WithSpotTimezone(t *testing.T) {
	f := newMemFacade()

	spot := models4togd.NewSpotEntry("sp1")
	spot.Data.Title = "Spot"
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	loc, _ := time.LoadLocation("Europe/Dublin")
	if _, err := spot.Data.SetTimezone(loc); err != nil {
		t.Fatalf("SetTimezone: %v", err)
	}
	seedRecord(t, f.db, spot.Record)
	seedTogdUser(t, f.db, "u1")

	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err != nil {
		t.Fatalf("SetIntent with spot timezone: %v", err)
	}
}

func TestSetIntent_InvalidSpotTimezone(t *testing.T) {
	f := newMemFacade()

	spot := models4togd.NewSpotEntry("sp1")
	spot.Data.Title = "Spot"
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Not/A_Real_Timezone_XYZ"}
	seedRecord(t, f.db, spot.Record)
	seedTogdUser(t, f.db, "u1")

	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error for invalid spot timezone, got nil")
	}
}

func TestSetIntent_InvalidUserTimezone(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u1"] = UserBrief{FullName: "User One", IanaTimezone: "Not/A_Real_Timezone_XYZ"}
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error for invalid user timezone, got nil")
	}
}

func TestSetIntent_SchedulerError(t *testing.T) {
	f := newMemFacade()
	f.scheduler.err = errors.New("enqueue failed")
	seedSpot(t, f.db, "sp1", "Spot")
	seedTogdUser(t, f.db, "u1")

	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from failing scheduler, got nil")
	}
}

func TestSetIntent_WithLocationFields(t *testing.T) {
	f := newMemFacade()

	spot := models4togd.NewSpotEntry("sp1")
	spot.Data.Title = "Spot"
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	spot.Data.WithLocationFields = models4togd.WithLocationFields{Country: "ie", City: "Dublin"}
	seedRecord(t, f.db, spot.Record)
	seedTogdUser(t, f.db, "u1")

	intent, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest())
	if err != nil {
		t.Fatalf("SetIntent: %v", err)
	}
	if intent.Data.Country != "ie" || intent.Data.City != "Dublin" {
		t.Errorf("intent location = %+v, want inherited from spot", intent.Data.WithLocationFields)
	}
}

// ---- mock error branches ----

func TestSetIntentTxWorker_GetMultiError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("get multi error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from GetMulti, got nil")
	}
}

// getMultiFiller returns a GetMulti DoAndReturn that marks records:
// records[0] = spot, records[1] = spotDay, records[2] = togdUser.
func getMultiFiller(spotErr, spotDayErr, togdUserErr error, fillSpot func(*models4togd.SpotDbo)) func(context.Context, []record.Record) error {
	return func(_ context.Context, records []record.Record) error {
		setRecErr := func(r record.Record, err error) {
			if err == nil {
				markFound(r)
			} else if record.IsNotFound(err) {
				markNotFound(r)
			} else {
				r.SetError(err)
			}
		}
		setRecErr(records[0], spotErr)
		setRecErr(records[1], spotDayErr)
		setRecErr(records[2], togdUserErr)
		if spotErr == nil && fillSpot != nil {
			if dbo, ok := records[0].Data().(*models4togd.SpotDbo); ok {
				fillSpot(dbo)
			}
		}
		return nil
	}
}

func TestSetIntentTxWorker_SpotRecordError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(getMultiFiller(errors.New("spot record error"), record.ErrRecordNotFound, nil, nil))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from spot record, got nil")
	}
}

func TestSetIntentTxWorker_TogdUserRecordError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(getMultiFiller(nil, record.ErrRecordNotFound, errors.New("togd user record error"), nil))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from togd user record, got nil")
	}
}

func TestSetIntentTxWorker_SpotDayRecordError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(getMultiFiller(nil, errors.New("spot day record error"), nil, nil))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from spot day record, got nil")
	}
}

func TestSetIntentTxWorker_InsertIntentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(getMultiFiller(nil, record.ErrRecordNotFound, nil, nil))
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("insert intent error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from Insert(intent), got nil")
	}
}

func TestSetIntentTxWorker_InsertSpotDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(getMultiFiller(nil, record.ErrRecordNotFound, nil, nil))
	// intent insert succeeds and assigns an ID
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record, _ ...dal.InsertOption) error {
			r.Key().ID = "int-gen"
			return nil
		})
	// spot day insert fails (no variadic options on this call)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert spot day error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from Insert(spotDay), got nil")
	}
}

// spotDayWithUserIntent returns a GetMulti filler where the spot-day exists
// and already carries the user's intent under the given intent ID.
func spotDayWithUserIntent(intentID string, base models4togd.IntentBase) func(context.Context, []record.Record) error {
	return func(_ context.Context, records []record.Record) error {
		markFound(records[0])
		markFound(records[1])
		markFound(records[2])
		if dbo, ok := records[1].Data().(*models4togd.SpotDayDbo); ok {
			dbo.Intents = map[string]*models4togd.SpotDayIntent{
				intentID: {UserID: "u1", UserTitle: "User One", IntentBase: base},
			}
		}
		return nil
	}
}

func TestSetIntentTxWorker_ExistingIntentGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("intent get error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from Get(existing intent), got nil")
	}
}

func TestSetIntentTxWorker_ExistingIntentSetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	// Existing intent record found with same base (but request differs → Set)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			return nil
		})
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).Return(errors.New("intent set error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.SetIntent(context.Background(), "u1", validSetIntentRequest()); err == nil {
		t.Error("expected error from Set(intent), got nil")
	}
}

func TestSetIntentTxWorker_ExistingIntentNotInDB(t *testing.T) {
	// The spot-day references an intent whose record is missing → the intent
	// is recreated via Set and the spot-day updated.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			markNotFound(r)
			return record.ErrRecordNotFound
		})
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).Return(nil)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

	f := newMockTxFacade(t, mockTx)
	// Request differs from the stored day intent → both records change.
	req := validSetIntentRequest()
	req.Likelihood = models4togd.LikelihoodYes
	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("SetIntent (existing intent not in DB): %v", err)
	}
	if len(f.scheduler.changed) != 1 {
		t.Errorf("scheduler.changed = %v, want 1", f.scheduler.changed)
	}
}

func TestSetIntentTxWorker_UpdateSpotDayError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			return nil
		})
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).Return(nil)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update spot day error"))

	f := newMockTxFacade(t, mockTx)
	req := validSetIntentRequest()
	req.Likelihood = models4togd.LikelihoodYes
	if _, err := f.SetIntent(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Update(spotDay), got nil")
	}
}

func TestSetIntentTxWorker_SetSpotDayFallback(t *testing.T) {
	// Update fails with "No document to update" → falls back to Set.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			return nil
		})
	setSeq := 0
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record) error {
			setSeq++
			return nil
		}).Times(2) // intent Set + spotDay fallback Set
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("No document to update"))

	f := newMockTxFacade(t, mockTx)
	req := validSetIntentRequest()
	req.Likelihood = models4togd.LikelihoodYes
	if _, err := f.SetIntent(context.Background(), "u1", req); err != nil {
		t.Fatalf("SetIntent (spotDay Set fallback): %v", err)
	}
}

func TestSetIntentTxWorker_SetSpotDayFallbackError(t *testing.T) {
	// Update fails with "No document to update" and the fallback Set fails too.
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).
		DoAndReturn(spotDayWithUserIntent("int1", models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", Activities: []string{"run"},
		}))
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			fillIntentRecord(r, "sp1", "u1", "2025-08-01")
			return nil
		})
	setSeq := 0
	mockTx.EXPECT().Set(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, _ record.Record) error {
			setSeq++
			if setSeq == 1 {
				return nil // intent Set succeeds
			}
			return errors.New("spot day set error")
		}).Times(2)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("No document to update"))

	f := newMockTxFacade(t, mockTx)
	req := validSetIntentRequest()
	req.Likelihood = models4togd.LikelihoodYes
	if _, err := f.SetIntent(context.Background(), "u1", req); err == nil {
		t.Error("expected error from fallback Set(spotDay), got nil")
	}
}
