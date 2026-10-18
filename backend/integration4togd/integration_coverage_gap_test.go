// Copyright 2026 Sneat
package integration4togd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/crediterra/money"
	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	bookiuscontract "github.com/sneat-co/sneat-ext-contracts/bookius/facade4bookius"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	calendariuscontract "github.com/sneat-co/sneat-ext-contracts/calendarius/facade4calendarius"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/decimal"
)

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

type failingTxDB struct {
	dal.DB
	getErr    error
	setErr    error
	insertErr error
	deleteErr error
}

func (d failingTxDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTx{ReadwriteTransaction: tx, fDB: d})
	}, options...)
}

type failingTx struct {
	dal.ReadwriteTransaction
	fDB failingTxDB
}

func (tx failingTx) Get(ctx context.Context, record dalrecord.Record) error {
	if tx.fDB.getErr != nil {
		return tx.fDB.getErr
	}
	return tx.ReadwriteTransaction.Get(ctx, record)
}

func (tx failingTx) Set(ctx context.Context, record dalrecord.Record) error {
	if tx.fDB.setErr != nil {
		return tx.fDB.setErr
	}
	return tx.ReadwriteTransaction.Set(ctx, record)
}

func (tx failingTx) Insert(ctx context.Context, record dalrecord.Record, options ...dal.InsertOption) error {
	if tx.fDB.insertErr != nil {
		return tx.fDB.insertErr
	}
	return tx.ReadwriteTransaction.Insert(ctx, record, options...)
}

func (tx failingTx) Delete(ctx context.Context, key *dalrecord.Key) error {
	if tx.fDB.deleteErr != nil {
		return tx.fDB.deleteErr
	}
	return tx.ReadwriteTransaction.Delete(ctx, key)
}

// ---- adapters.go tests ----

func TestGetFacade(t *testing.T) {
	// 1. Error when DB not available
	ctxErr := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, errors.New("db error")
	})
	if _, err := GetFacade(ctxErr); err == nil {
		t.Fatal("GetFacade expected error when no DB in context, got nil")
	}

	// 2. Success
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDB(context.Background(), db)
	f, err := GetFacade(ctx)
	if err != nil {
		t.Fatalf("GetFacade unexpected error: %v", err)
	}
	if f.DB() != db {
		t.Errorf("GetFacade DB mismatch")
	}
}

func TestNewFacade_WithRecurringHappeningsFactory(t *testing.T) {
	calendar := testRecurringCalendar(t)
	ConfigureCrossExtensionFactories(
		func(dal.DB) calendariuscontract.RecurringHappeningsFacade { return calendar },
		nil,
		nil,
	)
	defer ConfigureCrossExtensionFactories(nil, nil, nil)

	db := sneatcoretesting.NewInMemoryTestDB()
	f := NewFacade(db)
	if f.DB() != db {
		t.Errorf("NewFacade DB mismatch")
	}
}

func TestNewUserBriefProvider(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	p := NewUserBriefProvider(db)
	if p == nil {
		t.Fatal("expected non-nil UserBriefProvider")
	}
}

func TestEdgeWriter_Errors(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()

	edge := facade4togd.CoAttendeeEdge{
		SpotID:        "sp1",
		Date:          "2026-07-20",
		IntentID:      "intA",
		UserID:        "u1",
		OtherIntentID: "intB",
		OtherUserID:   "u2",
	}

	// 1. WriteCoAttendeeEdge: tx.Get error (not ErrNotFound)
	wGetFail := edgeWriter{db: failingTxDB{DB: memDB, getErr: errors.New("tx get fail")}}
	if err := wGetFail.WriteCoAttendeeEdge(ctx, edge); err == nil {
		t.Fatal("WriteCoAttendeeEdge expected error on tx.Get, got nil")
	}

	// 2. WriteCoAttendeeEdge: tx.Set error
	wSetFail := edgeWriter{db: failingTxDB{DB: memDB, setErr: errors.New("tx set fail")}}
	if err := wSetFail.WriteCoAttendeeEdge(ctx, edge); err == nil {
		t.Fatal("WriteCoAttendeeEdge expected error on tx.Set, got nil")
	}

	// 3. RemoveCoAttendeeEdges: tx.Get error
	if err := wGetFail.RemoveCoAttendeeEdges(ctx, "sp1", "intA"); err == nil {
		t.Fatal("RemoveCoAttendeeEdges expected error on tx.Get, got nil")
	}

	// 4. RemoveCoAttendeeEdges: tx.Delete error
	// First seed a projection
	rec := dalrecord.NewRecordWithData(newIntentRelatedKey("sp1", "intA"), new(intentRelatedDbo))
	if err := dal.WithoutValidation(memDB.(dal.WriteSession)).Set(ctx, rec); err != nil {
		t.Fatalf("seed projection: %v", err)
	}
	wDelFail := edgeWriter{db: failingTxDB{DB: memDB, deleteErr: errors.New("tx delete fail")}}
	if err := wDelFail.RemoveCoAttendeeEdges(ctx, "sp1", "intA"); err == nil {
		t.Fatal("RemoveCoAttendeeEdges expected error on tx.Delete, got nil")
	}
}

func TestEnsureSpotSpace_ErrorsAndBranches(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()

	// 1. tx.Get on space fails with non-not-found error
	eGetSpaceFail := spotSpaceEnsurer{db: failingTxDB{DB: memDB, getErr: errors.New("tx get space fail")}}
	if _, err := eGetSpaceFail.EnsureSpotSpace(ctx, "sp1"); err == nil {
		t.Fatal("EnsureSpotSpace expected error on space get, got nil")
	}

	// 2. tx.Insert on space fails
	eInsertFail := spotSpaceEnsurer{db: failingTxDB{DB: memDB, insertErr: errors.New("tx insert space fail")}}
	if _, err := eInsertFail.EnsureSpotSpace(ctx, "sp1"); err == nil {
		t.Fatal("EnsureSpotSpace expected error on space insert, got nil")
	}

	// 3. Spot with title fallback to spotID when spot has empty title
	spot := models4togd.NewSpotEntry("sp2")
	spot.Data.Title = ""
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	if err := dal.WithoutValidation(memDB.(dal.WriteSession)).Set(ctx, spot.Record); err != nil {
		t.Fatalf("seed spot: %v", err)
	}

	eNormal := spotSpaceEnsurer{db: memDB}
	sid, err := eNormal.EnsureSpotSpace(ctx, "sp2")
	if err != nil {
		t.Fatalf("EnsureSpotSpace unexpected error: %v", err)
	}
	if sid != "spot~sp2" {
		t.Errorf("got spaceID %q, want 'spot~sp2'", sid)
	}

	// 4. Spot loading in tx.Get fails with non-not-found error (line 219)
	eSpotFail := spotSpaceEnsurer{db: failingTxGetSpotDB{DB: memDB}}
	if _, err := eSpotFail.EnsureSpotSpace(ctx, "spFail"); err == nil {
		t.Fatal("EnsureSpotSpace expected error on spot load, got nil")
	}
}

type failingTxGetSpotDB struct {
	dal.DB
}

func (d failingTxGetSpotDB) RunReadwriteTransaction(ctx context.Context, fTx dal.RWTxWorker, options ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return fTx(ctx, failingTxGetSpot{ReadwriteTransaction: tx})
	}, options...)
}

type failingTxGetSpot struct {
	dal.ReadwriteTransaction
}

func (tx failingTxGetSpot) Get(ctx context.Context, rec dalrecord.Record) error {
	if _, ok := rec.Data().(*models4togd.SpotDbo); ok {
		return errors.New("simulated error on loading spot")
	}
	return tx.ReadwriteTransaction.Get(ctx, rec)
}

func TestNotificationAdder(t *testing.T) {
	ctx := context.Background()
	sender := NewNotificationSender()

	// 1. Unconfigured
	ConfigureNotificationAdder(nil)
	req := delayed4togd.AddNotificationRequest{
		SpotID:    "sp1",
		SubjectID: "int1",
		UserID:    "u1",
	}
	if err := sender.AddNotification(ctx, req); err == nil {
		t.Fatal("AddNotification expected error when unconfigured, got nil")
	}

	// 2. Configured
	var called bool
	ConfigureNotificationAdder(func(ctx context.Context, request NotificationRequest) error {
		called = true
		if request.SubjectID != "sp1:int1" {
			t.Errorf("SubjectID = %q, want sp1:int1", request.SubjectID)
		}
		return nil
	})
	defer ConfigureNotificationAdder(nil)

	if err := sender.AddNotification(ctx, req); err != nil {
		t.Fatalf("AddNotification unexpected error: %v", err)
	}
	if !called {
		t.Error("expected notification adder to be called")
	}
}

// ---- cross_extension.go tests ----

func TestCrossExtension_CoverageGaps(t *testing.T) {
	ctxWithoutDB := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, errors.New("db error")
	})
	db := sneatcoretesting.NewInMemoryTestDB()
	ctxWithDB := facade.WithSneatDB(context.Background(), db)

	// 1. OfferPrepay GetSneatDB failure
	offerer := NewPrepayOfferer()
	if err := offerer.OfferPrepay(ctxWithoutDB, facade4togd.PrepayOfferRequest{}); err == nil {
		t.Fatal("OfferPrepay expected error without DB")
	}

	// 2. OfferPrepay configuredOutingPayments failure (payments == nil)
	ConfigureCrossExtensionFactories(nil, nil, nil)
	if err := offerer.OfferPrepay(ctxWithDB, facade4togd.PrepayOfferRequest{}); err == nil {
		t.Fatal("OfferPrepay expected error without payments factory")
	}

	// 3. withOutingPayments GetSneatDB failure
	if err := CommitToPayShare(ctxWithoutDB, "o", "opt", "u"); err == nil {
		t.Fatal("CommitToPayShare expected error without DB")
	}

	// 4. withOutingPayments configuredOutingPayments failure
	if err := CommitToPayShare(ctxWithDB, "o", "opt", "u"); err == nil {
		t.Fatal("CommitToPayShare expected error without payments factory")
	}

	// Wire fake payments
	payments := &fakeOutingPaymentsFull{}
	ConfigureCrossExtensionFactories(
		nil,
		func(dal.DB) OutingPayments { return payments },
		nil,
	)
	defer ConfigureCrossExtensionFactories(nil, nil, nil)

	// 5. CommitToPayShare success
	if err := CommitToPayShare(ctxWithDB, "outing1", "opt1", "u1"); err != nil {
		t.Fatalf("CommitToPayShare: %v", err)
	}
	if payments.lastOccasion != "outing1:opt1" || payments.lastUser != "u1" {
		t.Errorf("CommitToPayShare args mismatch: %s, %s", payments.lastOccasion, payments.lastUser)
	}

	// 6. ApplyGroupCover success
	share, err := ApplyGroupCover(ctxWithDB, "outing1", "opt1", "u1")
	if err != nil {
		t.Fatalf("ApplyGroupCover: %v", err)
	}
	if share.Currency != "EUR" {
		t.Errorf("share currency = %q, want EUR", share.Currency)
	}

	// 7. MoveToAwaitingProcessor success
	if err := MoveToAwaitingProcessor(ctxWithDB, "outing1", "opt1", "u1"); err != nil {
		t.Fatalf("MoveToAwaitingProcessor: %v", err)
	}

	// 8. SuggestGroupSplit error
	payments.splitErr = errors.New("simulated split error")
	if _, _, err := SuggestGroupSplit(ctxWithDB, "outing1", "opt1", "u1"); err == nil {
		t.Fatal("SuggestGroupSplit expected error, got nil")
	}
	payments.splitErr = nil

	// 9. ResolveVendorPaymentTarget branches
	// a. DB error
	if _, _, _, err := ResolveVendorPaymentTarget(ctxWithoutDB, "o", "opt", "u"); err == nil {
		t.Fatal("ResolveVendorPaymentTarget expected error without DB")
	}

	// b. Payments factory error
	ConfigureCrossExtensionFactories(nil, nil, nil)
	if _, _, _, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err == nil {
		t.Fatal("ResolveVendorPaymentTarget expected error without payments factory")
	}

	ConfigureCrossExtensionFactories(nil, func(dal.DB) OutingPayments { return payments }, nil)

	// c. VendorSpaceForOccasion returns error or empty
	payments.vendorSpace = ""
	payments.vendorSpaceErr = errors.New("vendor space fail")
	if _, _, _, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err == nil {
		t.Fatal("ResolveVendorPaymentTarget expected error on VendorSpaceForOccasion")
	}
	payments.vendorSpaceErr = nil

	payments.vendorSpace = ""
	if _, _, ok, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err != nil || ok {
		t.Fatalf("expected !ok without error for empty vendor space, got %v, %v", ok, err)
	}

	// d. vendorBotResolverFactory == nil
	payments.vendorSpace = "company~vendor"
	if _, _, _, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err == nil {
		t.Fatal("ResolveVendorPaymentTarget expected error when vendorBotResolverFactory == nil")
	}

	// e. ResolveVendorBotBySpace error & !ok
	vendorBots := &fakeVendorBotsFull{err: errors.New("bot error")}
	ConfigureCrossExtensionFactories(
		nil,
		func(dal.DB) OutingPayments { return payments },
		func(dal.DB) bookiuscontract.VendorBotResolver { return vendorBots },
	)
	if _, _, _, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err == nil {
		t.Fatal("ResolveVendorPaymentTarget expected error on ResolveVendorBotBySpace")
	}

	vendorBots.err = nil
	vendorBots.ok = false
	if _, _, ok, err := ResolveVendorPaymentTarget(ctxWithDB, "o", "opt", "u"); err != nil || ok {
		t.Fatalf("expected !ok for vendor bot not found, got %v, %v", ok, err)
	}
}

type fakeOutingPaymentsFull struct {
	lastOccasion   string
	lastUser       string
	splitErr       error
	vendorSpace    string
	vendorSpaceErr error
}

func (f *fakeOutingPaymentsFull) OfferPrepay(context.Context, string, string, []string) error {
	return nil
}

func (f *fakeOutingPaymentsFull) CommitToPayShare(_ context.Context, occasionID, userID string) error {
	f.lastOccasion = occasionID
	f.lastUser = userID
	return nil
}

func (f *fakeOutingPaymentsFull) SuggestGroupSplit(context.Context, string, string) (map[string]money.Amount, money.Amount, error) {
	if f.splitErr != nil {
		return nil, money.Amount{}, f.splitErr
	}
	return map[string]money.Amount{"u1": {Currency: "EUR", Value: decimal.Decimal64p2(100)}}, money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(100)}, nil
}

func (f *fakeOutingPaymentsFull) ApplyGroupCover(context.Context, string, string) (money.Amount, error) {
	return money.Amount{Currency: "EUR", Value: decimal.Decimal64p2(100)}, nil
}

func (f *fakeOutingPaymentsFull) MoveToAwaitingProcessor(_ context.Context, occasionID, userID string) error {
	f.lastOccasion = occasionID
	f.lastUser = userID
	return nil
}

func (f *fakeOutingPaymentsFull) VendorSpaceForOccasion(context.Context, string) (string, error) {
	return f.vendorSpace, f.vendorSpaceErr
}

func (f *fakeOutingPaymentsFull) CommitmentID(occasionID, userID string) string {
	return occasionID + ":" + userID
}

type fakeVendorBotsFull struct {
	err error
	ok  bool
}

func (f *fakeVendorBotsFull) ResolveVendorBotBySpace(context.Context, string) (bookiuscontract.VendorBot, bool, error) {
	return bookiuscontract.VendorBot{Code: "Bot1"}, f.ok, f.err
}

// ---- occurrence_expander.go tests ----

func TestOccurrenceExpander_Errors(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()

	// 1. ExpandOccurrences returns error
	calendar := &failingExpandCalendar{err: errors.New("expand fail")}
	expander := occurrenceExpander{db: db, calendar: calendar}
	now := time.Now()
	if _, err := expander.Occurrences(ctx, "sp1", "h1", now, now.Add(time.Hour)); err == nil {
		t.Fatal("Occurrences expected error from ExpandOccurrences")
	}

	// 2. spotLocation with invalid timezone string (falls back to UTC)
	spot := models4togd.NewSpotEntry("spBadTz")
	spot.Data.Title = "Bad Tz Spot"
	spot.Data.CreatedBy = "u1"
	spot.Data.CreatedAt = time.Now()
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Invalid/Timezone_Name"}
	seed(t, db, spot.Record)

	loc := expander.spotLocation(ctx, "spBadTz")
	if loc != time.UTC {
		t.Errorf("spotLocation got %v, want UTC", loc)
	}
}

type failingExpandCalendar struct {
	fakeRecurringCalendar
	err error
}

func (f *failingExpandCalendar) ExpandOccurrences(context.Context, string, string, string, time.Time, time.Time) ([]calendariusmodels.Occurrence, error) {
	return nil, f.err
}

// ---- rec_sweep.go tests ----

func TestRecSweep_Branches(t *testing.T) {
	now := time.Now()

	// 1. Error when DB not in context
	ctxErr := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, errors.New("db error")
	})
	if _, err := RecSweep(ctxErr, now); err == nil {
		t.Fatal("RecSweep expected error when no DB in context")
	}

	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDB(context.Background(), db)

	// 2. Error when recurringHappeningsFactory == nil
	ConfigureCrossExtensionFactories(nil, nil, nil)
	if _, err := RecSweep(ctx, now); err == nil {
		t.Fatal("RecSweep expected error when recurringHappeningsFactory == nil")
	}

	// 3. Success
	calendar := testRecurringCalendar(t)
	ConfigureCrossExtensionFactories(
		func(dal.DB) calendariuscontract.RecurringHappeningsFacade { return calendar },
		nil,
		nil,
	)
	defer ConfigureCrossExtensionFactories(nil, nil, nil)

	ConfigureNotificationAdder(func(context.Context, NotificationRequest) error { return nil })
	defer ConfigureNotificationAdder(nil)

	if _, err := RecSweep(ctx, now); err != nil {
		t.Fatalf("RecSweep unexpected error: %v", err)
	}
}

// ---- regular_schedule_store.go tests ----

func TestRegularScheduleStore_Mutations(t *testing.T) {
	store := regularScheduleStore{db: sneatcoretesting.NewInMemoryTestDB()}
	ctx := context.Background()

	if _, err := store.CreateRegular(ctx, facade4togd.RegularActivitySpec{}); err == nil {
		t.Fatal("CreateRegular should return error")
	}
	if err := store.EditPattern(ctx, "sp1", "h1", nil, ""); err == nil {
		t.Fatal("EditPattern should return error")
	}
	if err := store.AdjustOccurrence(ctx, "sp1", facade4togd.RegularOccurrenceAdjustment{}); err == nil {
		t.Fatal("AdjustOccurrence should return error")
	}
	if err := store.CancelRegular(ctx, "sp1", "h1"); err == nil {
		t.Fatal("CancelRegular should return error")
	}
}

func TestRegularScheduleStore_ListActiveRegulars_Branches(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()

	// 1. ListActiveRecurring returns error
	calendarFail := &failingListRecurringCalendar{err: errors.New("list fail")}
	storeFail := regularScheduleStore{db: db, calendar: calendarFail}
	if _, err := storeFail.ListActiveRegulars(ctx); err == nil {
		t.Fatal("ListActiveRegulars expected error, got nil")
	}

	// 2. ListActiveRecurring with empty happening.ID and empty overlay.SpotID
	validOverlay := models4togd.RegularOverlay{SpotID: "sp1"}
	rawValid, _ := json.Marshal(validOverlay)
	noSpotOverlay := models4togd.RegularOverlay{SpotID: ""}
	rawNoSpot, _ := json.Marshal(noSpotOverlay)

	calendarBranches := &fakeRecurringCalendar{
		happenings: map[string]calendariusmodels.RecurringHappening{
			"hNoOverlay": {ID: "hNoOverlay", Active: true},
			"hNoSpot":    {ID: "hNoSpot", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: rawNoSpot}},
			"hEmptyID":   {ID: "", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: rawValid}},
			"hValid":     {ID: "hValid", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: rawValid}},
		},
	}
	store := regularScheduleStore{db: db, calendar: calendarBranches}
	actives, err := store.ListActiveRegulars(ctx)
	if err != nil {
		t.Fatalf("ListActiveRegulars unexpected error: %v", err)
	}
	if len(actives) != 1 || actives[0].HappeningID != "hValid" {
		t.Errorf("actives count = %d, want 1 (hValid)", len(actives))
	}

	// 3. hydrateMembers error in ListActiveRegulars
	subOverlay := models4togd.RegularOverlay{SpotID: "sp1", RegularsInSubcollection: true}
	rawSub, _ := json.Marshal(subOverlay)
	calendarSub := &fakeRecurringCalendar{
		happenings: map[string]calendariusmodels.RecurringHappening{
			"hSub": {ID: "hSub", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: rawSub}},
		},
	}
	storeQueryFail := regularScheduleStore{db: failingQueryDB{DB: db, queryErr: errors.New("query fail")}, calendar: calendarSub}
	if _, err := storeQueryFail.ListActiveRegulars(ctx); err == nil {
		t.Fatal("ListActiveRegulars expected hydrateMembers error, got nil")
	}
}

type failingListRecurringCalendar struct {
	fakeRecurringCalendar
	err error
}

func (f *failingListRecurringCalendar) ListActiveRecurring(context.Context, string) ([]calendariusmodels.RecurringHappening, error) {
	return nil, f.err
}

func TestRegularScheduleStore_ReadRegular_Errors(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()

	// 1. GetRecurring error
	calendarFail := &failingGetRecurringCalendar{err: errors.New("get fail")}
	storeFail := regularScheduleStore{db: db, calendar: calendarFail}
	if _, err := storeFail.ReadRegular(ctx, "sp1", "h1"); err == nil {
		t.Fatal("ReadRegular expected error on GetRecurring")
	}

	// 2. hydrateMembers error
	subOverlay := models4togd.RegularOverlay{SpotID: "sp1", RegularsInSubcollection: true}
	rawSub, _ := json.Marshal(subOverlay)
	calendarSub := &fakeRecurringCalendar{
		happenings: map[string]calendariusmodels.RecurringHappening{
			"hSub": {ID: "hSub", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: rawSub}},
		},
	}
	storeQueryFail := regularScheduleStore{db: failingQueryDB{DB: db, queryErr: errors.New("query fail")}, calendar: calendarSub}
	if _, err := storeQueryFail.ReadRegular(ctx, "sp1", "hSub"); err == nil {
		t.Fatal("ReadRegular expected hydrateMembers error, got nil")
	}
}

type failingGetRecurringCalendar struct {
	fakeRecurringCalendar
	err error
}

func (f *failingGetRecurringCalendar) GetRecurring(context.Context, string, string) (calendariusmodels.RecurringHappening, error) {
	return calendariusmodels.RecurringHappening{}, f.err
}

func TestRegularScheduleStore_Overflow_RoundTrip(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	calendar := testRecurringCalendar(t)
	store := regularScheduleStore{db: db, calendar: calendar}

	// 1. Create overlay with 501 members (exceeding RegularMembersEmbeddedMax=500)
	overlay := models4togd.RegularOverlay{
		SpotID:  "sp1",
		Members: make(map[string]models4togd.RegularMember, 501),
	}
	for i := 0; i < 501; i++ {
		overlay.Members[fmt.Sprintf("u%d", i)] = models4togd.RegularMember{
			DefaultLikelihood: models4togd.LikelihoodLikely,
		}
	}

	if err := store.UpdateOverlay(ctx, "sp1", "h1", overlay); err != nil {
		t.Fatalf("UpdateOverlay overflow failed: %v", err)
	}

	// 2. Read back: hydrateMembers should load all 501 members from subcollection
	readAct, err := store.ReadRegular(ctx, "sp1", "h1")
	if err != nil {
		t.Fatalf("ReadRegular after overflow failed: %v", err)
	}
	if len(readAct.Overlay.Members) != 501 {
		t.Errorf("read members = %d, want 501", len(readAct.Overlay.Members))
	}
	if !readAct.Overlay.RegularsInSubcollection {
		t.Error("expected RegularsInSubcollection = true")
	}

	// 3. Reconcile with a member removed (deleteMember path)
	delete(overlay.Members, "u500")
	if err := store.UpdateOverlay(ctx, "sp1", "h1", overlay); err != nil {
		t.Fatalf("UpdateOverlay reconcile failed: %v", err)
	}
	readAct2, err := store.ReadRegular(ctx, "sp1", "h1")
	if err != nil {
		t.Fatalf("ReadRegular after member removal failed: %v", err)
	}
	if len(readAct2.Overlay.Members) != 500 {
		t.Errorf("read members after delete = %d, want 500", len(readAct2.Overlay.Members))
	}

	// 4. Shrink back to inline (clearOverflowMembers path)
	inlineOverlay := models4togd.RegularOverlay{
		SpotID: "sp1",
		Members: map[string]models4togd.RegularMember{
			"u1": {DefaultLikelihood: models4togd.LikelihoodLikely},
		},
	}
	if err := store.UpdateOverlay(ctx, "sp1", "h1", inlineOverlay); err != nil {
		t.Fatalf("UpdateOverlay shrink to inline failed: %v", err)
	}
	readAct3, err := store.ReadRegular(ctx, "sp1", "h1")
	if err != nil {
		t.Fatalf("ReadRegular after shrink failed: %v", err)
	}
	if len(readAct3.Overlay.Members) != 1 {
		t.Errorf("read members after shrink = %d, want 1", len(readAct3.Overlay.Members))
	}
	if readAct3.Overlay.RegularsInSubcollection {
		t.Error("expected RegularsInSubcollection = false")
	}
}

func TestRegularScheduleStore_Overflow_Errors(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	calendar := testRecurringCalendar(t)

	// 1. loadOverflowMembers query error in reconcile
	storeQueryFail := regularScheduleStore{
		db:       failingQueryDB{DB: db, queryErr: errors.New("subcollection query fail")},
		calendar: calendar,
	}
	bigOverlay := models4togd.RegularOverlay{
		SpotID:  "sp1",
		Members: make(map[string]models4togd.RegularMember, 501),
	}
	for i := 0; i < 501; i++ {
		bigOverlay.Members[fmt.Sprintf("u%d", i)] = models4togd.RegularMember{}
	}
	if err := storeQueryFail.UpdateOverlay(ctx, "sp1", "h1", bigOverlay); err == nil {
		t.Fatal("UpdateOverlay expected error when subcollection query fails")
	}

	// 2. setMemberRecord error
	storeSetFail := regularScheduleStore{
		db:       failingTxDB{DB: db, setErr: errors.New("set fail")},
		calendar: calendar,
	}
	if err := storeSetFail.UpdateOverlay(ctx, "sp1", "h1", bigOverlay); err == nil {
		t.Fatal("UpdateOverlay expected error when setMemberRecord fails")
	}

	// 3. deleteMember error in reconcile
	// First seed an overflow member in DB
	extraMember := models4togd.NewRegularMemberEntry("sp1", "h1", "uExtra")
	extraMember.Data.UserID = "uExtra"
	extraMember.Data.DefaultLikelihood = models4togd.LikelihoodLikely
	seed(t, db, extraMember.Record)
	storeDelFail := regularScheduleStore{
		db:       failingTxDB{DB: db, deleteErr: errors.New("delete fail")},
		calendar: calendar,
	}
	// bigOverlay doesn't have "uExtra", so reconcile tries to delete it
	if err := storeDelFail.UpdateOverlay(ctx, "sp1", "h1", bigOverlay); err == nil {
		t.Fatal("UpdateOverlay expected error when deleteMember fails in reconcile")
	}

	// 4. clearOverflowMembers error
	smallOverlay := models4togd.RegularOverlay{
		SpotID: "sp1",
		Members: map[string]models4togd.RegularMember{
			"u1": {},
		},
	}
	if err := storeDelFail.UpdateOverlay(ctx, "sp1", "h1", smallOverlay); err == nil {
		t.Fatal("UpdateOverlay expected error when deleteMember fails in clearOverflowMembers")
	}

	// 5. clearOverflowMembers error when loadOverflowMembers fails
	if err := storeQueryFail.UpdateOverlay(ctx, "sp1", "h1", smallOverlay); err == nil {
		t.Fatal("UpdateOverlay expected error when loadOverflowMembers fails in clearOverflowMembers")
	}
}

func TestWriteCoAttendeeEdge_AddRelationshipError(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	writer := edgeWriter{db: db}

	// An empty SpotID causes spotDayItemRef to have empty ItemID, which makes command.Validate fail
	edge := facade4togd.CoAttendeeEdge{
		SpotID:        "",
		IntentID:      "int1",
		UserID:        "u1",
		OtherIntentID: "int2",
		OtherUserID:   "u2",
	}
	if err := writer.WriteCoAttendeeEdge(ctx, edge); err == nil {
		t.Fatal("WriteCoAttendeeEdge expected error with empty SpotID, got nil")
	}
}

type customReaderDB struct {
	dal.DB
	records []dalrecord.Record
}

func (d customReaderDB) ExecuteQueryToRecordsReader(context.Context, dal.Query) (dal.RecordsReader, error) {
	return dal.NewRecordsReader(d.records), nil
}

func TestRegularScheduleStore_LoadOverflowMembers_EdgeCases(t *testing.T) {
	ctx := context.Background()

	// rec1 has Data that is not *models4togd.RegularMemberDbo (exercises dbo == nil -> continue)
	rec1 := dalrecord.NewRecordWithData(
		dalrecord.NewKeyWithID("reg", "k1"),
		"not a RegularMemberDbo",
	)

	// rec2 has incomplete key (ID == nil), so uid is empty from key and falls back to dbo.UserID
	rec2 := dalrecord.NewRecordWithData(
		dalrecord.NewIncompleteKey("reg", reflect.String, nil),
		&models4togd.RegularMemberDbo{
			UserID: "user_from_dbo",
			RegularMember: models4togd.RegularMember{
				DefaultLikelihood: models4togd.LikelihoodLikely,
			},
		},
	)

	store := regularScheduleStore{
		db: customReaderDB{
			DB:      sneatcoretesting.NewInMemoryTestDB(),
			records: []dalrecord.Record{rec1, rec2},
		},
	}

	members, err := store.loadOverflowMembers(ctx, "sp1", "h1")
	if err != nil {
		t.Fatalf("loadOverflowMembers failed: %v", err)
	}
	if len(members) != 1 {
		t.Fatalf("expected 1 member, got %d", len(members))
	}
	if m, ok := members["user_from_dbo"]; !ok || m.DefaultLikelihood != models4togd.LikelihoodLikely {
		t.Fatalf("unexpected member: %+v", m)
	}
}

func TestParseOverlay_InvalidJSON(t *testing.T) {
	happening := calendariusmodels.RecurringHappening{
		Extensions: map[string]json.RawMessage{
			overlayExtID: json.RawMessage("{invalid-json"),
		},
	}
	overlay, ok := parseOverlay(happening)
	if ok {
		t.Fatalf("parseOverlay expected ok=false on invalid JSON, got %+v", overlay)
	}
}
