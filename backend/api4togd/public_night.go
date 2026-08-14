// Copyright 2026 Sneat
// Package api4togd exposes ToGethered's channel-neutral public night surface.
package api4togd

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/validation"
)

const PublicNightPath = "/v0/api4togd/nights/"

// Identity resolves a verified bearer token. Invalid and absent tokens are
// deliberately equivalent for reads; mutations require a non-empty user ID.
type Identity interface {
	UserID(context.Context, string) (string, bool)
}

// FacadeProvider supplies the request-scoped Togethered application facade.
// Keeping host database and auth concerns behind ports makes this API usable by
// every channel while retaining the backend as the sole domain writer.
type FacadeProvider func(context.Context) (facade4togd.Facade, error)

type Handler struct {
	getFacade FacadeProvider
	identity  Identity
}

func NewHandler(getFacade FacadeProvider, identity Identity) http.Handler {
	return Handler{getFacade: getFacade, identity: identity}
}

func (h Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, PublicNightPath) {
		http.NotFound(w, r)
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, PublicNightPath), "/")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		writeError(w, http.StatusNotFound, "night not found")
		return
	}
	date, err := time.Parse(time.DateOnly, parts[1])
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	var userID string
	if h.identity != nil {
		if verifiedUserID, ok := h.identity.UserID(r.Context(), bearerToken(r)); ok {
			userID = verifiedUserID
		}
	}
	if r.Method == http.MethodGet {
		h.getNight(w, r, parts[0], date, userID)
		return
	}
	if r.Method == http.MethodPost {
		h.setIntent(w, r, parts[0], date, userID)
		return
	}
	w.Header().Set("Allow", "GET, POST")
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}

type NightView struct {
	SpotID     string   `json:"spotID"`
	Title      string   `json:"title"`
	Location   string   `json:"location,omitempty"`
	Date       string   `json:"date"`
	Activities []string `json:"activities"`
	// AttendanceCount includes only explicit public intents. Never use this
	// public view to infer circle or spot-follower attendance.
	AttendanceCount int         `json:"attendanceCount"`
	CurrentIntent   *IntentView `json:"currentIntent,omitempty"`
}

type IntentView struct {
	ID          string `json:"id"`
	Likelihood  string `json:"likelihood"`
	ArrivalTime string `json:"arrivalTime"`
	Note        string `json:"note,omitempty"`
}

func (h Handler) getNight(w http.ResponseWriter, r *http.Request, spotID string, date time.Time, userID string) {
	f, err := h.getFacade(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to load night")
		return
	}
	view, err := nightView(r.Context(), f, spotID, date, userID)
	if err != nil {
		writeFacadeError(w, err, "unable to load night")
		return
	}
	writeJSON(w, http.StatusOK, view)
}

type SetNightIntentRequest struct {
	Activities  []string `json:"activities"`
	Likelihood  string   `json:"likelihood"`
	ArrivalTime string   `json:"arrivalTime"`
	Note        string   `json:"note,omitempty"`
	Visibility  string   `json:"visibility"`
}

func (h Handler) setIntent(w http.ResponseWriter, r *http.Request, spotID string, date time.Time, userID string) {
	if userID == "" {
		writeError(w, http.StatusUnauthorized, "sign in to submit your attendance")
		return
	}
	var body SetNightIntentRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid intent draft")
		return
	}
	if body.Visibility != "public" {
		writeError(w, http.StatusBadRequest, "public-night submissions require visibility public")
		return
	}
	f, err := h.getFacade(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "unable to submit attendance")
		return
	}
	spot, err := f.GetSpot(r.Context(), spotID)
	if err != nil {
		writeFacadeError(w, err, "unable to load night")
		return
	}
	arrival, err := arrivalForSpotDate(date, body.ArrivalTime, spot)
	if err != nil {
		writeError(w, http.StatusBadRequest, "arrivalTime must be HH:MM in the spot timezone")
		return
	}
	intent, err := f.SetIntent(r.Context(), userID, facade4togd.SetIntentRequest{
		SpotID: spotID, Activities: body.Activities,
		Likelihood: models4togd.Likelihood(body.Likelihood),
		Arrival:    arrival,
		Note:       body.Note, Visibility: body.Visibility, CreatedOn: "togethered.app",
	})
	if err != nil {
		writeFacadeError(w, err, "unable to submit attendance")
		return
	}
	view, err := nightView(r.Context(), f, spotID, date, userID)
	if err != nil {
		writeFacadeError(w, err, "attendance saved but unable to reload the night")
		return
	}
	view.CurrentIntent = intentView(intent.ID, intent.Data.IntentBase)
	writeJSON(w, http.StatusCreated, view)
}

func arrivalForSpotDate(date time.Time, arrivalTime string, spot models4togd.SpotEntry) (time.Time, error) {
	location := time.UTC
	if spot.Data.Timezone != nil {
		var err error
		if location, err = time.LoadLocation(spot.Data.Timezone.Iana); err != nil {
			return time.Time{}, err
		}
	}
	arrival, err := time.ParseInLocation("15:04", arrivalTime, location)
	if err != nil {
		return time.Time{}, err
	}
	localArrival := time.Date(date.Year(), date.Month(), date.Day(), arrival.Hour(), arrival.Minute(), 0, 0, location)
	// time.Date silently normalizes a wall-clock time that falls inside a DST
	// spring-forward gap. A shared-night arrival is an explicit venue-local
	// choice, so reject a normalized value instead of persisting a different
	// hour from the one the participant submitted.
	if localArrival.Year() != date.Year() || localArrival.Month() != date.Month() || localArrival.Day() != date.Day() ||
		localArrival.Hour() != arrival.Hour() || localArrival.Minute() != arrival.Minute() {
		return time.Time{}, errors.New("arrival time does not exist in the spot timezone")
	}
	return localArrival, nil
}

func nightView(ctx context.Context, f facade4togd.Facade, spotID string, date time.Time, userID string) (NightView, error) {
	spot, err := f.GetSpot(ctx, spotID)
	if err != nil {
		return NightView{}, err
	}
	day, err := f.GetSpotDay(ctx, spotID, date)
	if err != nil {
		return NightView{}, err
	}
	view := NightView{SpotID: spotID, Title: spot.Data.Title, Location: spot.Data.String(), Date: date.Format(time.DateOnly), Activities: spot.Data.Activities}
	if day.Record.Exists() {
		for id, intent := range day.Data.Intents {
			if intent.Visibility == "public" && isAffirmative(intent.Likelihood) {
				view.AttendanceCount++
			}
			if userID != "" && intent.UserID == userID {
				view.CurrentIntent = intentView(id, intent.IntentBase)
			}
		}
	}
	return view, nil
}

func isAffirmative(likelihood models4togd.Likelihood) bool {
	return likelihood == models4togd.LikelihoodYes || likelihood == models4togd.LikelihoodLikely || likelihood == models4togd.LikelihoodMaybe
}

func intentView(id string, intent models4togd.IntentBase) *IntentView {
	if id == "" {
		return nil
	}
	return &IntentView{ID: id, Likelihood: string(intent.Likelihood), ArrivalTime: intent.TimeArrival, Note: intent.Note}
}

func bearerToken(r *http.Request) string {
	return strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
}

func writeFacadeError(w http.ResponseWriter, err error, internalMessage string) {
	if errors.Is(err, record.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, "night not found")
		return
	}
	if validation.IsValidationError(err) {
		writeError(w, http.StatusBadRequest, "invalid attendance request")
		return
	}
	writeError(w, http.StatusInternalServerError, internalMessage)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
