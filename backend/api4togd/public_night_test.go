// Copyright 2026 Sneat
package api4togd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
	"go.uber.org/mock/gomock"
)

type testUsers struct{}

func (testUsers) GetUserBrief(context.Context, string) (facade4togd.UserBrief, error) {
	return facade4togd.UserBrief{FullName: "User"}, nil
}

type testEdges struct{}

func (testEdges) WriteCoAttendeeEdge(context.Context, facade4togd.CoAttendeeEdge) error { return nil }
func (testEdges) RemoveCoAttendeeEdges(context.Context, string, string) error           { return nil }

type testSpaces struct{}

func (testSpaces) EnsureSpotSpace(context.Context, string) (string, error) { return "spot", nil }

type testScheduler struct{}

func (testScheduler) ScheduleIntentCreated(context.Context, string, string) error { return nil }
func (testScheduler) ScheduleIntentChanged(context.Context, string, string) error { return nil }

type testIdentity string

func (i testIdentity) UserID(context.Context, string) (string, bool) {
	return string(i), i != ""
}

type recordingIdentity struct {
	userID string
	token  string
}

type fixedIdentity struct {
	userID   string
	verified bool
}

func (i fixedIdentity) UserID(context.Context, string) (string, bool) {
	return i.userID, i.verified
}

func (i *recordingIdentity) UserID(_ context.Context, token string) (string, bool) {
	i.token = token
	return i.userID, i.userID != ""
}

type failingReloadDB struct {
	dal.DB
	getCount int
}

func (db *failingReloadDB) Get(ctx context.Context, r record.Record) error {
	db.getCount++
	if db.getCount >= 2 {
		return errors.New("private datastore detail")
	}
	return db.DB.Get(ctx, r)
}

func TestNightViewCountsOnlyExplicitPublicIntents(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	date := time.Date(2026, time.August, 15, 0, 0, 0, 0, time.UTC)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "The Gathering"
	spot.Data.Activities = []string{"board games"}
	day := models4togd.NewSpotDayEntry("spot", date)
	day.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"public":  {UserID: "public-user", UserTitle: "Public Person", IntentBase: models4togd.IntentBase{Visibility: "public", Likelihood: models4togd.LikelihoodLikely, Activities: []string{"board games"}, TimeArrival: "19:00", TimeDeparture: "20:00"}},
		"private": {UserID: "private-user", UserTitle: "Private Person", IntentBase: models4togd.IntentBase{Visibility: "spot-followers", Likelihood: models4togd.LikelihoodYes, Activities: []string{"board games"}, TimeArrival: "19:00", TimeDeparture: "20:00"}},
	}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := dal.WithoutValidation(tx).Set(ctx, spot.Record); err != nil {
			return err
		}
		return dal.WithoutValidation(tx).Set(ctx, day.Record)
	}); err != nil {
		t.Fatalf("seed night: %v", err)
	}
	f := facade4togd.NewFacade(db, testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
	view, err := nightView(context.Background(), f, "spot", date, "private-user")
	if err != nil {
		t.Fatalf("nightView: %v", err)
	}
	if view.AttendanceCount != 1 {
		t.Fatalf("public attendance = %d, want 1", view.AttendanceCount)
	}
	if view.CurrentIntent == nil || view.CurrentIntent.Likelihood != string(models4togd.LikelihoodYes) {
		t.Fatalf("current user should see their own intent: %+v", view.CurrentIntent)
	}
	payload, err := json.Marshal(view)
	if err != nil {
		t.Fatalf("marshal view: %v", err)
	}
	if strings.Contains(string(payload), "Private Person") || strings.Contains(string(payload), "Public Person") || strings.Contains(string(payload), "spot-followers") {
		t.Fatalf("public payload leaked attendance identity or non-public visibility: %s", payload)
	}
}

func TestArrivalForSpotDateUsesTheVenueTimezone(t *testing.T) {
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Europe/Dublin"}
	arrival, err := arrivalForSpotDate(time.Date(2026, time.August, 15, 0, 0, 0, 0, time.UTC), "00:30", spot)
	if err != nil {
		t.Fatalf("arrivalForSpotDate: %v", err)
	}
	if got, want := arrival.Format(time.RFC3339), "2026-08-15T00:30:00+01:00"; got != want {
		t.Fatalf("arrival = %s, want %s", got, want)
	}
}

func TestArrivalForSpotDateRejectsDublinSpringDSTGap(t *testing.T) {
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Europe/Dublin"}
	date := time.Date(2026, time.March, 29, 0, 0, 0, 0, time.UTC)
	if _, err := arrivalForSpotDate(date, "01:30", spot); err == nil {
		t.Fatal("01:30 does not exist during Dublin's 2026 spring-forward gap")
	}
	for _, valid := range []string{"00:30", "02:30"} {
		if _, err := arrivalForSpotDate(date, valid, spot); err != nil {
			t.Fatalf("adjacent valid Dublin time %s rejected: %v", valid, err)
		}
	}
}

func TestIsAffirmativeExcludesPublicNo(t *testing.T) {
	if isAffirmative(models4togd.LikelihoodNo) {
		t.Fatal("public no must not increase attendance")
	}
	if !isAffirmative(models4togd.LikelihoodLikely) {
		t.Fatal("likely must increase attendance")
	}
}

func TestPublicNightHandlerRejectsAnonymousAndRequiresPublicVisibility(t *testing.T) {
	body := []byte(`{"activities":["board games"],"likelihood":"likely","arrivalTime":"00:30","visibility":"public"}`)
	anonymous := NewHandler(nil, testIdentity(""))
	request := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", bytes.NewReader(body))
	response := httptest.NewRecorder()
	anonymous.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("anonymous POST = %d, want %d", response.Code, http.StatusUnauthorized)
	}

	db := sneatcoretesting.NewMemoryDB()
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "The Gathering"
	spot.Data.Activities = []string{"board games"}
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Europe/Dublin"}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(ctx, spot.Record)
	}); err != nil {
		t.Fatalf("seed spot: %v", err)
	}
	f := facade4togd.NewFacade(db, testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
	authenticated := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("fresh-user"))
	nonPublic := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", bytes.NewBufferString(`{"activities":["board games"],"likelihood":"likely","arrivalTime":"00:30","visibility":"circle"}`))
	response = httptest.NewRecorder()
	authenticated.ServeHTTP(response, nonPublic)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("non-public POST = %d, want %d", response.Code, http.StatusBadRequest)
	}

	request = httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", bytes.NewReader(body))
	response = httptest.NewRecorder()
	authenticated.ServeHTTP(response, request)
	if response.Code != http.StatusCreated {
		t.Fatalf("fresh authenticated public POST = %d: %s", response.Code, response.Body.String())
	}
	var view NightView
	if err := json.NewDecoder(response.Body).Decode(&view); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if view.AttendanceCount != 1 || view.CurrentIntent == nil {
		t.Fatalf("created public intent view = %+v", view)
	}
	location, err := time.LoadLocation("Europe/Dublin")
	if err != nil {
		t.Fatal(err)
	}
	spotDay := models4togd.NewSpotDayEntry("spot", time.Date(2026, time.August, 15, 0, 30, 0, 0, location))
	if err := db.Get(context.Background(), spotDay.Record); err != nil {
		t.Fatalf("load venue-local spot day: %v", err)
	}
	if got := spotDay.Data.Intents[view.CurrentIntent.ID].TimeArrival; got != "00:30" {
		t.Fatalf("venue-local arrival = %q, want 00:30", got)
	}
}

func TestPublicNightHandlerServesColdGetAndValidatesRoute(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	date := time.Date(2026, time.August, 15, 0, 0, 0, 0, time.UTC)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "The Gathering"
	spot.Data.Activities = []string{"board games"}
	day := models4togd.NewSpotDayEntry("spot", date)
	day.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"mine": {
			UserID:    "signed-in-user",
			UserTitle: "Signed In User",
			IntentBase: models4togd.IntentBase{
				Visibility: "public", Likelihood: models4togd.LikelihoodLikely,
				Activities: []string{"board games"}, TimeArrival: "19:00", TimeDeparture: "20:00",
			},
		},
		"legacy-empty-user": {
			UserID:    "",
			UserTitle: "Legacy Empty User",
			IntentBase: models4togd.IntentBase{
				Visibility: "spot-followers", Likelihood: models4togd.LikelihoodYes,
				Activities: []string{"board games"}, TimeArrival: "20:00", TimeDeparture: "21:00",
				Note: "legacy-empty-user-secret",
			},
		},
	}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		if err := dal.WithoutValidation(tx).Set(ctx, spot.Record); err != nil {
			return err
		}
		return dal.WithoutValidation(tx).Set(ctx, day.Record)
	}); err != nil {
		t.Fatalf("seed night: %v", err)
	}
	f := facade4togd.NewFacade(db, testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
	identity := &recordingIdentity{userID: "signed-in-user"}
	handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, identity)

	request := httptest.NewRequest(http.MethodGet, PublicNightPath+"spot/2026-08-15", nil)
	request.Header.Set("Authorization", "Bearer verified-token")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET night = %d: %s", response.Code, response.Body.String())
	}
	if identity.token != "verified-token" {
		t.Fatalf("identity token = %q, want verified-token", identity.token)
	}
	var view NightView
	if err := json.NewDecoder(response.Body).Decode(&view); err != nil {
		t.Fatalf("decode GET: %v", err)
	}
	if view.AttendanceCount != 1 || view.CurrentIntent == nil || view.CurrentIntent.ID != "mine" {
		t.Fatalf("GET view = %+v", view)
	}

	for name, identity := range map[string]Identity{
		"unverified nonempty identity": fixedIdentity{userID: "signed-in-user", verified: false},
		"anonymous identity":           testIdentity(""),
	} {
		t.Run(name, func(t *testing.T) {
			handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, identity)
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, PublicNightPath+"spot/2026-08-15", nil))
			if response.Code != http.StatusOK {
				t.Fatalf("GET = %d: %s", response.Code, response.Body.String())
			}
			var publicView NightView
			if err := json.NewDecoder(response.Body).Decode(&publicView); err != nil {
				t.Fatalf("decode GET: %v", err)
			}
			if publicView.CurrentIntent != nil {
				t.Fatalf("untrusted caller received current intent: %+v", publicView.CurrentIntent)
			}
			if strings.Contains(response.Body.String(), "legacy-empty-user-secret") {
				t.Fatalf("anonymous GET leaked empty-user legacy intent: %s", response.Body.String())
			}

			post := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", strings.NewReader(`{"activities":["board games"],"likelihood":"likely","arrivalTime":"19:00","visibility":"public"}`))
			response = httptest.NewRecorder()
			handler.ServeHTTP(response, post)
			if response.Code != http.StatusUnauthorized {
				t.Fatalf("untrusted POST = %d, want 401: %s", response.Code, response.Body.String())
			}
		})
	}

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "outside provider route", method: http.MethodGet, path: "/v0/elsewhere", wantStatus: http.StatusNotFound},
		{name: "missing date", method: http.MethodGet, path: PublicNightPath + "spot", wantStatus: http.StatusNotFound},
		{name: "invalid date", method: http.MethodGet, path: PublicNightPath + "spot/not-a-date", wantStatus: http.StatusBadRequest},
		{name: "unsupported method", method: http.MethodDelete, path: PublicNightPath + "spot/2026-08-15", wantStatus: http.StatusMethodNotAllowed},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, httptest.NewRequest(test.method, test.path, nil))
			if response.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d: %s", response.Code, test.wantStatus, response.Body.String())
			}
			if test.wantStatus == http.StatusMethodNotAllowed && response.Header().Get("Allow") != "GET, POST" {
				t.Fatalf("Allow = %q, want GET, POST", response.Header().Get("Allow"))
			}
		})
	}
}

func TestPublicNightHandlerMapsProviderAndDraftFailures(t *testing.T) {
	providerFailure := NewHandler(func(context.Context) (facade4togd.Facade, error) {
		return facade4togd.Facade{}, errors.New("database unavailable")
	}, testIdentity("signed-in-user"))

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		request := httptest.NewRequest(method, PublicNightPath+"spot/2026-08-15", bytes.NewBufferString(`{"activities":["board games"],"likelihood":"likely","arrivalTime":"19:00","visibility":"public"}`))
		response := httptest.NewRecorder()
		providerFailure.ServeHTTP(response, request)
		if response.Code != http.StatusInternalServerError {
			t.Fatalf("%s provider failure = %d, want 500: %s", method, response.Code, response.Body.String())
		}
		if strings.Contains(response.Body.String(), "database unavailable") {
			t.Fatalf("%s leaked provider failure: %s", method, response.Body.String())
		}
	}

	db := sneatcoretesting.NewMemoryDB()
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "The Gathering"
	spot.Data.Activities = []string{"board games"}
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return dal.WithoutValidation(tx).Set(ctx, spot.Record)
	}); err != nil {
		t.Fatalf("seed spot: %v", err)
	}
	f := facade4togd.NewFacade(db, testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
	handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("signed-in-user"))

	tests := []struct {
		name string
		body string
	}{
		{name: "malformed json", body: `{"activities":`},
		{name: "unknown field", body: `{"activities":["board games"],"likelihood":"likely","arrivalTime":"19:00","visibility":"public","unexpected":true}`},
		{name: "invalid local arrival", body: `{"activities":["board games"],"likelihood":"likely","arrivalTime":"25:00","visibility":"public"}`},
		{name: "invalid likelihood", body: `{"activities":["board games"],"likelihood":"certainly","arrivalTime":"19:00","visibility":"public"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", strings.NewReader(test.body))
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400: %s", response.Code, response.Body.String())
			}
		})
	}

	missingSpot := httptest.NewRequest(http.MethodPost, PublicNightPath+"missing/2026-08-15", strings.NewReader(`{"activities":["board games"],"likelihood":"likely","arrivalTime":"19:00","visibility":"public"}`))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, missingSpot)
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing spot POST = %d, want 404: %s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, PublicNightPath+"missing/2026-08-15", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing spot GET = %d, want 404: %s", response.Code, response.Body.String())
	}
}

func TestPublicNightHelpersMapSafeBoundaryCases(t *testing.T) {
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Not/A_Real_Timezone"}
	if _, err := arrivalForSpotDate(time.Now(), "19:00", spot); err == nil {
		t.Fatal("invalid spot timezone should fail")
	}
	spot.Data.Timezone = nil
	if _, err := arrivalForSpotDate(time.Now(), "not-a-time", spot); err == nil {
		t.Fatal("invalid arrival wall-clock should fail")
	}
	if got := intentView("", models4togd.IntentBase{}); got != nil {
		t.Fatalf("empty intent ID = %+v, want nil", got)
	}

	response := httptest.NewRecorder()
	writeFacadeError(response, record.ErrRecordNotFound, "unable to load night")
	if response.Code != http.StatusNotFound {
		t.Fatalf("not-found facade error = %d, want 404", response.Code)
	}
	response = httptest.NewRecorder()
	writeFacadeError(response, validation.NewErrBadRequestFieldValue("arrivalTime", "invalid"), "unable to submit attendance")
	if response.Code != http.StatusBadRequest {
		t.Fatalf("validation facade error = %d, want 400", response.Code)
	}
	response = httptest.NewRecorder()
	writeFacadeError(response, errors.New("private persistence detail"), "unable to load night")
	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "unable to load night") || strings.Contains(response.Body.String(), "private persistence detail") {
		t.Fatalf("generic facade error = %d %q", response.Code, response.Body.String())
	}
}

func TestPublicNightHandlerMapsDatastoreFailuresToSafeOperationErrors(t *testing.T) {
	const privateError = "private datastore detail"
	requestBody := `{"activities":["board games"],"likelihood":"likely","arrivalTime":"19:00","visibility":"public"}`
	newFacade := func(backend dal.Backend) facade4togd.Facade {
		return facade4togd.NewFacade(dal.NewDB(backend), testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
	}
	fillSpot := func(_ context.Context, r record.Record) error {
		r.SetError(nil)
		spot, ok := r.Data().(*models4togd.SpotDbo)
		if !ok {
			return errors.New("test expected spot record")
		}
		spot.Title = "The Gathering"
		spot.Activities = []string{"board games"}
		return nil
	}
	assertSafe500 := func(t *testing.T, handler http.Handler, request *http.Request, wantMessage string) {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), wantMessage) {
			t.Fatalf("response = %d %q, want safe 500 containing %q", response.Code, response.Body.String(), wantMessage)
		}
		if strings.Contains(response.Body.String(), privateError) {
			t.Fatalf("response leaked datastore error: %s", response.Body.String())
		}
	}

	t.Run("GetSpot", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		backend := mock_dal.NewMockBackend(ctrl)
		backend.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
		backend.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New(privateError))
		f := newFacade(backend)
		handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("signed-in-user"))
		assertSafe500(t, handler, httptest.NewRequest(http.MethodGet, PublicNightPath+"spot/2026-08-15", nil), "unable to load night")
	})

	t.Run("GetSpotDay", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		backend := mock_dal.NewMockBackend(ctrl)
		backend.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
		gomock.InOrder(
			backend.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(fillSpot),
			backend.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New(privateError)),
		)
		f := newFacade(backend)
		handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("signed-in-user"))
		assertSafe500(t, handler, httptest.NewRequest(http.MethodGet, PublicNightPath+"spot/2026-08-15", nil), "unable to load night")
	})

	t.Run("SetIntent", func(t *testing.T) {
		ctrl := gomock.NewController(t)
		backend := mock_dal.NewMockBackend(ctrl)
		backend.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
		backend.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(fillSpot)
		backend.EXPECT().RunReadwriteTransaction(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New(privateError))
		f := newFacade(backend)
		handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("signed-in-user"))
		request := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", strings.NewReader(requestBody))
		assertSafe500(t, handler, request, "unable to submit attendance")
	})

	t.Run("SetIntentReloadFails", func(t *testing.T) {
		memDB := sneatcoretesting.NewMemoryDB()
		spot := models4togd.NewSpotEntry("spot")
		spot.Data.Title = "The Gathering"
		spot.Data.Activities = []string{"board games"}
		if err := memDB.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return dal.WithoutValidation(tx).Set(ctx, spot.Record)
		}); err != nil {
			t.Fatalf("seed spot: %v", err)
		}
		failDB := &failingReloadDB{DB: memDB}
		f := facade4togd.NewFacade(failDB, testUsers{}, testEdges{}, testSpaces{}, testScheduler{})
		handler := NewHandler(func(context.Context) (facade4togd.Facade, error) { return f, nil }, testIdentity("signed-in-user"))
		request := httptest.NewRequest(http.MethodPost, PublicNightPath+"spot/2026-08-15", strings.NewReader(requestBody))
		assertSafe500(t, handler, request, "attendance saved but unable to reload the night")
	})
}
