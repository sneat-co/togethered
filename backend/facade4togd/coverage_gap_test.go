package facade4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ---- read_views.go tests ----

func TestReadViews_GetSpot(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	// Missing spot -> error
	if _, err := f.GetSpot(ctx, "missing"); err == nil {
		t.Fatal("expected error for missing spot, got nil")
	}

	// Existing spot -> success
	seedSpot(t, f.db, "sp1", "Spot 1")
	spot, err := f.GetSpot(ctx, "sp1")
	if err != nil {
		t.Fatalf("GetSpot failed: %v", err)
	}
	if spot.ID != "sp1" {
		t.Errorf("got spot ID %q, want sp1", spot.ID)
	}
}

func TestReadViews_GetSpotDay(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()
	date := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)

	// Missing spot day -> returns entry with Exists() == false, err == nil
	entry, err := f.GetSpotDay(ctx, "sp1", date)
	if err != nil {
		t.Fatalf("GetSpotDay missing error: %v", err)
	}
	if entry.Record.Exists() {
		t.Error("expected spotDay to not exist")
	}

	// Existing spot day -> success
	day := models4togd.NewSpotDayEntry("sp1", date)
	day.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"u1": {
			UserID:    "u1",
			UserTitle: "Alice",
			IntentBase: models4togd.IntentBase{
				Likelihood:    models4togd.LikelihoodLikely,
				TimeArrival:   "10:00",
				TimeDeparture: "11:00",
			},
		},
	}
	seedRecord(t, f.db, day.Record)

	got, err := f.GetSpotDay(ctx, "sp1", date)
	if err != nil {
		t.Fatalf("GetSpotDay existing error: %v", err)
	}
	if !got.Record.Exists() {
		t.Error("expected spotDay to exist")
	}

	// DB error on Get
	failingDB := failingGetSingleDB{DB: f.db, getErr: errors.New("io error")}
	fFailing := newTestFacade(failingDB)
	if _, err := fFailing.GetSpotDay(ctx, "sp1", date); err == nil {
		t.Fatal("expected error from failing DB, got nil")
	}
}

type failingGetSingleDB struct {
	dal.DB
	getErr error
}

func (f failingGetSingleDB) Get(ctx context.Context, record dalrecord.Record) error {
	if f.getErr != nil {
		return f.getErr
	}
	return f.DB.Get(ctx, record)
}

// ---- outing_facade.go RemoveOutingOption removes votes ----

func TestOutingFacade_RemoveOutingOption_RemovesVotes(t *testing.T) {
	f := newTestOutingFacade()
	ctx := context.Background()

	outing := models4togd.NewOutingEntry("sp1", "out1")
	outing.Data.SpotID = "sp1"
	outing.Data.OrganizerUserID = "u1"
	outing.Data.Phase = models4togd.OutingPhaseVoting
	outing.Data.Options = map[string]*models4togd.OutingOption{
		"opt1": {Label: "Option 1"},
		"opt2": {Label: "Option 2"},
	}
	outing.Data.Votes = map[string]string{
		"u2": "opt1",
		"u3": "opt2",
	}
	seedRecord(t, f.db, outing.Record)

	err := f.RemoveOutingOption(ctx, "u1", RemoveOutingOptionRequest{
		SpotID:   "sp1",
		OutingID: "out1",
		OptionID: "opt1",
	})
	if err != nil {
		t.Fatalf("RemoveOutingOption failed: %v", err)
	}

	// Verify opt1 deleted and u2 vote removed, while u3 vote remains
	reloaded := models4togd.NewOutingEntry("sp1", "out1")
	if err := f.db.Get(ctx, reloaded.Record); err != nil {
		t.Fatal(err)
	}
	if _, ok := reloaded.Data.Options["opt1"]; ok {
		t.Error("expected opt1 to be removed from Options")
	}
	if _, ok := reloaded.Data.Votes["u2"]; ok {
		t.Error("expected u2 vote to be removed from Votes")
	}
	if reloaded.Data.Votes["u3"] != "opt2" {
		t.Errorf("u3 vote = %q, want opt2", reloaded.Data.Votes["u3"])
	}
}

// ---- regular_facade.go: logusWarn, ListSpotRegulars, changeOccurrenceLikelihood ----

func TestRegularFacade_LogusWarn(t *testing.T) {
	logusWarn(context.Background(), "test message: %s", "ok")
}

type fakeScheduleStoreWithError struct {
	fakeScheduleStore
	listErr error
}

func (s *fakeScheduleStoreWithError) ListActiveRegulars(ctx context.Context) ([]models4togd.RegularActivity, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.fakeScheduleStore.ListActiveRegulars(ctx)
}

func TestRegularFacade_ListSpotRegulars_Error(t *testing.T) {
	f, _ := newRECFacade()
	f.schedules = &fakeScheduleStoreWithError{listErr: errors.New("schedule db down")}
	if _, err := f.ListSpotRegulars(context.Background(), "sp1"); err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRegularFacade_ChangeOccurrenceLikelihood_MaterialRaiseLogusWarn(t *testing.T) {
	f, _ := newRECFacade()
	ctx := context.Background()
	date := "2026-07-20"
	d, _ := time.Parse(time.DateOnly, date)

	// Seed u1 intent at `no`
	intent := models4togd.NewIntentEntry("sp1", "int1")
	intent.Data.UserID = "u1"
	intent.Data.SpotID = "sp1"
	intent.Data.Date = date
	intent.Data.CreatedOn = date
	intent.Data.CreatedAt = time.Now()
	intent.Data.Likelihood = models4togd.LikelihoodNo
	intent.Data.TimeArrival = "10:00"
	intent.Data.TimeDeparture = "12:00"
	seedRecord(t, f.db, intent.Record)

	// Seed u2 intent at `yes` overlapping
	intent2 := models4togd.NewIntentEntry("sp1", "int2")
	intent2.Data.UserID = "u2"
	intent2.Data.SpotID = "sp1"
	intent2.Data.Date = date
	intent2.Data.CreatedOn = date
	intent2.Data.CreatedAt = time.Now()
	intent2.Data.Likelihood = models4togd.LikelihoodYes
	intent2.Data.TimeArrival = "10:30"
	intent2.Data.TimeDeparture = "12:30"
	seedRecord(t, f.db, intent2.Record)

	day := models4togd.NewSpotDayEntry("sp1", d)
	day.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"int1": {
			UserID:     "u1",
			UserTitle:  "Alice",
			IntentBase: intent.Data.IntentBase,
		},
		"int2": {
			UserID:     "u2",
			UserTitle:  "Bob",
			IntentBase: intent2.Data.IntentBase,
		},
	}
	seedRecord(t, f.db, day.Record)

	// Edge writer failure will trigger logusWarn when material raise evaluates co-presence
	f.edges.writeErr = errors.New("edge write failed")

	// Raise from `no` to `likely` (material = true)
	changed, err := f.changeOccurrenceLikelihood(ctx, "u1", "sp1", date, models4togd.LikelihoodLikely)
	if err != nil {
		t.Fatalf("changeOccurrenceLikelihood unexpected error: %v", err)
	}
	if !changed {
		t.Error("expected changed = true")
	}
}

func TestRegularFacade_ChangeOccurrenceLikelihood_NonMaterialDropLogusWarn(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	failingTxDB := failingReadonlyTxDB{DB: memDB, err: errors.New("readonly tx failure")}
	f := newTestFacade(failingTxDB)
	store := newFakeScheduleStore()
	f.Facade = f.WithRegularScheduleStore(store)

	ctx := context.Background()
	date := "2026-07-21"
	d, _ := time.Parse(time.DateOnly, date)

	// Seed u1 intent at `likely`
	intent := models4togd.NewIntentEntry("sp1", "int1")
	intent.Data.UserID = "u1"
	intent.Data.SpotID = "sp1"
	intent.Data.Date = date
	intent.Data.CreatedOn = date
	intent.Data.CreatedAt = time.Now()
	intent.Data.Likelihood = models4togd.LikelihoodLikely
	intent.Data.TimeArrival = "10:00"
	intent.Data.TimeDeparture = "12:00"
	seedRecord(t, memDB, intent.Record)

	day := models4togd.NewSpotDayEntry("sp1", d)
	day.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"int1": {
			UserID:     "u1",
			UserTitle:  "Alice",
			IntentBase: intent.Data.IntentBase,
		},
	}
	seedRecord(t, memDB, day.Record)

	// Drop from `likely` to `no` (non-material)
	changed, err := f.changeOccurrenceLikelihood(ctx, "u1", "sp1", date, models4togd.LikelihoodNo)
	if err != nil {
		t.Fatalf("changeOccurrenceLikelihood unexpected error: %v", err)
	}
	if !changed {
		t.Error("expected changed = true")
	}
}

type failingReadonlyTxDB struct {
	dal.DB
	err error
}

func (f failingReadonlyTxDB) RunReadonlyTransaction(ctx context.Context, fTx dal.ROTxWorker, options ...dal.TransactionOption) error {
	if f.err != nil {
		return f.err
	}
	return f.DB.RunReadonlyTransaction(ctx, fTx, options...)
}

func TestRegularFacade_ChangeOccurrenceLikelihood_TxErrors(t *testing.T) {
	ctx := context.Background()
	date := "2026-07-22"
	d, _ := time.Parse(time.DateOnly, date)

	// 1. spotDay Get error (not ErrRecordNotFound)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		f := newTestFacade(failingTxGetDB{DB: memDB, failKind: "days"})
		_, err := f.changeOccurrenceLikelihood(ctx, "u1", "sp1", date, models4togd.LikelihoodNo)
		if err == nil {
			t.Fatal("expected error on spotDay Get, got nil")
		}
	}

	// 2. intent Update error
	{
		memDB := sneatcoretesting.NewMemoryDB()
		seedSpot(t, memDB, "sp1", "Spot 1")
		intent := models4togd.NewIntentEntry("sp1", "int1")
		intent.Data.UserID = "u1"
		intent.Data.SpotID = "sp1"
		intent.Data.Date = date
		intent.Data.CreatedOn = date
		intent.Data.CreatedAt = time.Now()
		intent.Data.Likelihood = models4togd.LikelihoodLikely
		intent.Data.TimeArrival = "10:00"
		intent.Data.TimeDeparture = "12:00"
		seedRecord(t, memDB, intent.Record)

		day := models4togd.NewSpotDayEntry("sp1", d)
		day.Data.Intents = map[string]*models4togd.SpotDayIntent{
			"int1": {UserID: "u1", UserTitle: "Alice", IntentBase: intent.Data.IntentBase},
		}
		seedRecord(t, memDB, day.Record)

		f := newTestFacade(failingTxUpdateDB{DB: memDB, failCollection: models4togd.IntentsCollection})
		_, err := f.changeOccurrenceLikelihood(ctx, "u1", "sp1", date, models4togd.LikelihoodNo)
		if err == nil {
			t.Fatal("expected error on intent Update, got nil")
		}
	}

	// 3. spotDay Update error
	{
		memDB := sneatcoretesting.NewMemoryDB()
		seedSpot(t, memDB, "sp1", "Spot 1")
		intent := models4togd.NewIntentEntry("sp1", "int1")
		intent.Data.UserID = "u1"
		intent.Data.SpotID = "sp1"
		intent.Data.Date = date
		intent.Data.CreatedOn = date
		intent.Data.CreatedAt = time.Now()
		intent.Data.Likelihood = models4togd.LikelihoodLikely
		intent.Data.TimeArrival = "10:00"
		intent.Data.TimeDeparture = "12:00"
		seedRecord(t, memDB, intent.Record)

		day := models4togd.NewSpotDayEntry("sp1", d)
		day.Data.Intents = map[string]*models4togd.SpotDayIntent{
			"int1": {UserID: "u1", UserTitle: "Alice", IntentBase: intent.Data.IntentBase},
		}
		seedRecord(t, memDB, day.Record)

		f := newTestFacade(failingTxUpdateDB{DB: memDB, failCollection: models4togd.DaysCollection})
		_, err := f.changeOccurrenceLikelihood(ctx, "u1", "sp1", date, models4togd.LikelihoodNo)
		if err == nil {
			t.Fatal("expected error on spotDay Update, got nil")
		}
	}
}

type failingTxGetDB struct {
	dal.DB
	failKind string
}

func (d failingTxGetDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTxGet{ReadwriteTransaction: tx, failKind: d.failKind})
	}, options...)
}

type failingTxGet struct {
	dal.ReadwriteTransaction
	failKind string
}

func (tx failingTxGet) Get(ctx context.Context, record dalrecord.Record) error {
	if record.Key().Collection() == tx.failKind {
		return errors.New("simulated tx get error")
	}
	return tx.ReadwriteTransaction.Get(ctx, record)
}

type failingTxUpdateDB struct {
	dal.DB
	failCollection string
}

func (d failingTxUpdateDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTxUpdate{ReadwriteTransaction: tx, failCollection: d.failCollection})
	}, options...)
}

type failingTxUpdate struct {
	dal.ReadwriteTransaction
	failCollection string
}

func (tx failingTxUpdate) Update(ctx context.Context, key *dalrecord.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	if key.Collection() == tx.failCollection {
		return errors.New("simulated tx update error")
	}
	return tx.ReadwriteTransaction.Update(ctx, key, updates, preconditions...)
}

// ---- regular_pattern.go tests ----

func TestRegularPattern_EditPattern_OccurrenceProcessedError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	store := newFakeScheduleStore()
	seedActivityInStore(store, "h1", "sp1", "u1")

	now := time.Now()
	exp := &fakeExpander{occs: []models4togd.OccurrenceInfo{
		{HappeningID: "h1", Date: now.Add(24 * time.Hour).Format(time.DateOnly), Start: now.Add(24 * time.Hour)},
	}}

	f := newTestFacade(failingGetSingleDB{DB: memDB, getErr: errors.New("db error")})
	f.Facade = f.WithRegularScheduleStore(store)

	ctx := context.Background()
	_, err := f.EditPattern(ctx, EditRegularPatternRequest{SpotID: "sp1", HappeningID: "h1"}, exp, now, now.Add(48*time.Hour))
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestRegularPattern_CancelProvisionalIntents_Branches(t *testing.T) {
	ctx := context.Background()

	// 1. Different happening OccurrenceRef prefix (line 196)
	{
		f, _ := newRECFacade()
		// Seed an intent belonging to a different happening
		intentOther := models4togd.NewIntentEntry("sp1", "intOther")
		intentOther.Data.SpotID = "sp1"
		intentOther.Data.UserID = "u1"
		intentOther.Data.Date = "2026-08-01"
		intentOther.Data.CreatedOn = "2026-08-01"
		intentOther.Data.CreatedAt = time.Now()
		intentOther.Data.Origin = models4togd.IntentOriginOccurrence
		intentOther.Data.Likelihood = models4togd.LikelihoodLikely
		intentOther.Data.OccurrenceRef = "different-happening@2026-08-01"
		intentOther.Data.TimeArrival = "10:00"
		intentOther.Data.TimeDeparture = "12:00"
		seedRecord(t, f.db, intentOther.Record)

		affected, err := f.cancelProvisionalIntents(ctx, "sp1", "h1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(affected) != 0 {
			t.Errorf("expected 0 affected, got %d", len(affected))
		}
	}

	// 2. Query error (line 189)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		store := newFakeScheduleStore()
		f := newTestFacade(failingQueryDB{DB: memDB, queryErr: errors.New("query failure")})
		f.Facade = f.WithRegularScheduleStore(store)
		_, err := f.cancelProvisionalIntents(ctx, "sp1", "h1")
		if err == nil {
			t.Fatal("expected query error, got nil")
		}
	}

	// 3. tx.Get not found (line 206)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		store := newFakeScheduleStore()
		intent := models4togd.NewIntentEntry("sp1", "int1")
		intent.Data.SpotID = "sp1"
		intent.Data.UserID = "u1"
		intent.Data.Date = "2026-08-01"
		intent.Data.CreatedOn = "2026-08-01"
		intent.Data.CreatedAt = time.Now()
		intent.Data.Origin = models4togd.IntentOriginOccurrence
		intent.Data.Likelihood = models4togd.LikelihoodLikely
		intent.Data.OccurrenceRef = "h1@2026-08-01"
		intent.Data.TimeArrival = "10:00"
		intent.Data.TimeDeparture = "12:00"
		seedRecord(t, memDB, intent.Record)

		f := newTestFacade(failingTxGetNotFoundDB{DB: memDB})
		f.Facade = f.WithRegularScheduleStore(store)
		affected, err := f.cancelProvisionalIntents(ctx, "sp1", "h1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(affected) != 0 {
			t.Errorf("expected 0 affected, got %d", len(affected))
		}
	}

	// 4. tx.Get error (line 208)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		store := newFakeScheduleStore()
		intent := models4togd.NewIntentEntry("sp1", "int1")
		intent.Data.SpotID = "sp1"
		intent.Data.UserID = "u1"
		intent.Data.Date = "2026-08-01"
		intent.Data.CreatedOn = "2026-08-01"
		intent.Data.CreatedAt = time.Now()
		intent.Data.Origin = models4togd.IntentOriginOccurrence
		intent.Data.Likelihood = models4togd.LikelihoodLikely
		intent.Data.OccurrenceRef = "h1@2026-08-01"
		intent.Data.TimeArrival = "10:00"
		intent.Data.TimeDeparture = "12:00"
		seedRecord(t, memDB, intent.Record)

		f := newTestFacade(failingTxGetDB{DB: memDB, failKind: models4togd.IntentsCollection})
		f.Facade = f.WithRegularScheduleStore(store)
		_, err := f.cancelProvisionalIntents(ctx, "sp1", "h1")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	}

	// 4b. tx.Update error (line 215)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		store := newFakeScheduleStore()
		intent := models4togd.NewIntentEntry("sp1", "int1")
		intent.Data.SpotID = "sp1"
		intent.Data.UserID = "u1"
		intent.Data.Date = "2026-08-01"
		intent.Data.CreatedOn = "2026-08-01"
		intent.Data.CreatedAt = time.Now()
		intent.Data.Origin = models4togd.IntentOriginOccurrence
		intent.Data.Likelihood = models4togd.LikelihoodLikely
		intent.Data.OccurrenceRef = "h1@2026-08-01"
		intent.Data.TimeArrival = "10:00"
		intent.Data.TimeDeparture = "12:00"
		seedRecord(t, memDB, intent.Record)

		f := newTestFacade(failingTxUpdateDB{DB: memDB, failCollection: models4togd.IntentsCollection})
		f.Facade = f.WithRegularScheduleStore(store)
		_, err := f.cancelProvisionalIntents(ctx, "sp1", "h1")
		if err == nil {
			t.Fatal("expected error, got nil")
		}
	}

	// 5. CancelRegular when cancelProvisionalIntents fails (line 264)
	{
		memDB := sneatcoretesting.NewMemoryDB()
		store := newFakeScheduleStore()
		act := models4togd.RegularActivity{
			HappeningID: "h1",
			SpotID:      "sp1",
			Overlay: models4togd.RegularOverlay{
				SpotID: "sp1",
				Members: map[string]models4togd.RegularMember{
					"u1": {DefaultLikelihood: models4togd.LikelihoodLikely},
				},
			},
		}
		store.activities = map[string]models4togd.RegularActivity{"h1": act}
		f := newTestFacade(failingQueryDB{DB: memDB, queryErr: errors.New("query error in cancel")})
		f.Facade = f.WithRegularScheduleStore(store)

		_, err := f.CancelRegular(ctx, "sp1", "h1", nil)
		if err == nil {
			t.Fatal("expected error from CancelRegular, got nil")
		}
	}
}

type failingQueryDB struct {
	dal.DB
	queryErr error
}

func (d failingQueryDB) ExecuteQueryToRecordsReader(ctx context.Context, query dal.Query) (dal.RecordsReader, error) {
	if d.queryErr != nil {
		return nil, d.queryErr
	}
	return d.DB.ExecuteQueryToRecordsReader(ctx, query)
}

type failingTxGetNotFoundDB struct {
	dal.DB
}

func (d failingTxGetNotFoundDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTxGetNotFound{ReadwriteTransaction: tx})
	}, options...)
}

type failingTxGetNotFound struct {
	dal.ReadwriteTransaction
}

func (tx failingTxGetNotFound) Get(ctx context.Context, record dalrecord.Record) error {
	return dalrecord.ErrRecordNotFound
}

// ---- spots_facade.go: slug loop break & togetheredUser Validate error ----

func TestSpotsFacade_SlugLoopBreak(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	// Seed existing spot "s1"
	spot1 := models4togd.NewSpotEntry("s1")
	spot1.Data.Title = "Miami Surf"
	spot1.Data.CreatedBy = "u1"
	spot1.Data.CreatedAt = time.Now()
	seedRecord(t, f.db, spot1.Record)

	// Seed spotCode pointing to "s1"
	spotCode := models4togd.NewSpotCodeEntry("miami-surf")
	spotCode.Data.SpotID = "s1"
	seedRecord(t, f.db, spotCode.Record)

	seedTogdUser(t, f.db, "u1")

	// Call CreateSpot with Title containing City, so locItems is empty, but City differs
	// Loop checks exisingSpotBase.Equal(requestSpotBase) -> false, then len(locItems) == 0 -> break (line 166)
	req := CreateSpotRequest{
		SpotBrief: models4togd.SpotBrief{
			SpotBase: models4togd.SpotBase{
				Title: "Miami Surf",
				WithLocationFields: models4togd.WithLocationFields{
					City: "Miami",
				},
			},
		},
		Activities: []string{"surf"},
	}
	newSpot, _, err := f.CreateSpot(ctx, "u1", req)
	if err != nil {
		t.Fatalf("CreateSpot failed: %v", err)
	}
	if newSpot.ID != "s1" {
		t.Errorf("expected s1, got %s", newSpot.ID)
	}
}

func TestSpotsFacade_CreateSpot_TogetheredUserInvalid(t *testing.T) {
	ctx := context.Background()

	// 1. When togetheredUser exists in DB but is invalid -> line 111
	{
		f := newMemFacade()
		f2 := newTestFacade(corruptingTogdUserDB{DB: f.db, onExist: true})
		seedTogdUser(t, f.db, "u1")

		req := CreateSpotRequest{
			SpotBrief: models4togd.SpotBrief{
				SpotBase: models4togd.SpotBase{
					Title: "Surf Beach",
				},
			},
			Activities: []string{"surf"},
		}
		_, _, err := f2.CreateSpot(ctx, "u1", req)
		if err == nil {
			t.Fatal("expected error on invalid togetheredUser at line 111, got nil")
		}
	}

	// 2. When togetheredUser does NOT exist in DB yet, but has invalid data -> line 235
	{
		f := newMemFacade()
		f2 := newTestFacade(corruptingTogdUserDB{DB: f.db, onExist: false})
		req := CreateSpotRequest{
			SpotBrief: models4togd.SpotBrief{
				SpotBase: models4togd.SpotBase{
					Title: "Surf Beach 2",
				},
			},
			Activities: []string{"surf"},
		}
		_, _, err := f2.CreateSpot(ctx, "u1", req)
		if err == nil {
			t.Fatal("expected error on invalid togetheredUser at line 235, got nil")
		}
	}
}

type corruptingTogdUserDB struct {
	dal.DB
	onExist bool
}

func (d corruptingTogdUserDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, corruptingTogdUserTx{ReadwriteTransaction: tx, onExist: d.onExist})
	}, options...)
}

type corruptingTogdUserTx struct {
	dal.ReadwriteTransaction
	onExist bool
}

func (tx corruptingTogdUserTx) Get(ctx context.Context, rec dalrecord.Record) error {
	err := tx.ReadwriteTransaction.Get(ctx, rec)
	if u, ok := rec.Data().(*models4togd.UserTogetheredDbo); ok {
		if (tx.onExist && rec.Exists()) || (!tx.onExist && !rec.Exists()) {
			if u.Spots == nil {
				u.Spots = make(map[string]*models4togd.SpotBrief)
			}
			u.Spots[""] = &models4togd.SpotBrief{}
		}
	}
	return err
}

func (tx corruptingTogdUserTx) GetMulti(ctx context.Context, records []dalrecord.Record) error {
	err := tx.ReadwriteTransaction.GetMulti(ctx, records)
	for _, rec := range records {
		if u, ok := rec.Data().(*models4togd.UserTogetheredDbo); ok {
			if (tx.onExist && rec.Exists()) || (!tx.onExist && !rec.Exists()) {
				if u.Spots == nil {
					u.Spots = make(map[string]*models4togd.SpotBrief)
				}
				u.Spots[""] = &models4togd.SpotBrief{}
			}
		}
	}
	return err
}

// ---- intention_load_by_user.go: line 74 AnyRecordWithError ----

func TestIntentionLoadByUser_RecordError(t *testing.T) {
	memDB := sneatcoretesting.NewMemoryDB()
	seedSpot(t, memDB, "sp1", "Spot 1")

	// Seed intent with a spotID
	intent := models4togd.NewIntentEntry("sp1", "int1")
	intent.Data.UserID = "u1"
	intent.Data.SpotID = "sp1"
	intent.Data.Date = time.Now().Format(time.DateOnly)
	intent.Data.CreatedOn = intent.Data.Date
	intent.Data.CreatedAt = time.Now()
	intent.Data.TimeArrival = "10:00"
	intent.Data.TimeDeparture = "12:00"
	intent.Data.Likelihood = models4togd.LikelihoodLikely
	seedRecord(t, memDB, intent.Record)

	f2 := newTestFacade(failingGetMultiRecordDB{DB: memDB})

	ctx := context.Background()
	_, _, err := f2.LoadUserIntents(ctx, 10, "u1", "")
	if err == nil {
		t.Fatal("expected error from LoadUserIntents, got nil")
	}
}

type failingGetMultiRecordDB struct {
	dal.DB
}

func (d failingGetMultiRecordDB) GetMulti(ctx context.Context, records []dalrecord.Record) error {
	if err := d.DB.GetMulti(ctx, records); err != nil {
		return err
	}
	for _, r := range records {
		r.SetError(errors.New("injected spot error"))
	}
	return nil
}

// ---- intention_set.go lines 140, 199 ----

func TestSetIntent_TogetheredUserInvalid(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "sp1", "Spot 1")
	seedTogdUser(t, f.db, "u1")

	// Make togetheredUser invalid when loaded in tx (line 140)
	f2 := newTestFacade(corruptingTogdUserDB{DB: f.db, onExist: true})
	_, err := f2.SetIntent(ctx, "u1", validSetIntentRequest())
	if err == nil {
		t.Fatal("expected error for invalid togetheredUser, got nil")
	}
}

func TestSetIntent_TogetheredUserInsertError(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "sp1", "Spot 1")
	// Note: togetheredUser is NOT seeded, so it will attempt to tx.Insert(togetheredUser) (line 199)

	f2 := newTestFacade(failingTxInsertTogdUserDB{DB: f.db})
	_, err := f2.SetIntent(ctx, "u1", validSetIntentRequest())
	if err == nil {
		t.Fatal("expected error on tx.Insert togethered user, got nil")
	}
}

type failingTxInsertTogdUserDB struct {
	dal.DB
}

func (d failingTxInsertTogdUserDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTxInsertTogdUserTx{ReadwriteTransaction: tx})
	}, options...)
}

type failingTxInsertTogdUserTx struct {
	dal.ReadwriteTransaction
}

func (tx failingTxInsertTogdUserTx) Insert(ctx context.Context, rec dalrecord.Record, options ...dal.InsertOption) error {
	if rec.Key().ID == "togethered" {
		return errors.New("failed to insert togethered user")
	}
	return tx.ReadwriteTransaction.Insert(ctx, rec, options...)
}
