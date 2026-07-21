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
	"github.com/strongo/strongoapp/with"
	"go.uber.org/mock/gomock"
)

// seedIntentForCoPresence seeds an intent with the given likelihood, arrival, and departure.
func seedIntentForCoPresence(t *testing.T, db dal.DB, intentID, userID, spotID, date, arrival, departure string, likelihood models4togd.Likelihood) {
	t.Helper()
	intent := models4togd.NewIntentEntry(spotID, intentID)
	intent.Data.Date = date
	intent.Data.UserID = userID
	intent.Data.SpotID = spotID
	intent.Data.CreatedOn = "test"
	intent.Data.CreatedAtField = with.CreatedAtField{CreatedAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)}
	intent.Data.Likelihood = likelihood
	intent.Data.Activities = []string{"run"}
	intent.Data.TimeArrival = arrival
	intent.Data.TimeDeparture = departure
	seedRecord(t, db, intent.Record)
}

// seedSpotDay seeds a spot-day record with the given intents.
func seedSpotDay(t *testing.T, db dal.DB, spotID, date string, intents map[string]*models4togd.SpotDayIntent) {
	t.Helper()
	d, _ := time.Parse(time.DateOnly, date)
	spotDay := models4togd.NewSpotDayEntry(spotID, d)
	spotDay.Data.Intents = intents
	seedRecord(t, db, spotDay.Record)
}

// ---- windowsOverlapWithFlex pure-function tests ----

func TestWindowsOverlapWithFlex_Overlap(t *testing.T) {
	// 08:00-09:00 vs 08:30-10:00 — obvious overlap
	if !windowsOverlapWithFlex("08:00", "09:00", 0, 0, "08:30", "10:00", 0, 0) {
		t.Error("expected overlap")
	}
}

func TestWindowsOverlapWithFlex_NoOverlap(t *testing.T) {
	// 08:00-09:00 vs 20:00-21:00 — no overlap (zero flex)
	if windowsOverlapWithFlex("08:00", "09:00", 0, 0, "20:00", "21:00", 0, 0) {
		t.Error("expected no overlap")
	}
}

func TestWindowsOverlapWithFlex_FlexMakesOverlap(t *testing.T) {
	// 08:00-09:00 + endFlex=720min (12h) vs 20:00-21:00 — endA = 540+720=1260, startB=1200 → overlap
	if !windowsOverlapWithFlex("08:00", "09:00", 0, 720, "20:00", "21:00", 0, 0) {
		t.Error("expected overlap with flex")
	}
}

func TestWindowsOverlapWithFlex_EmptyDeparture(t *testing.T) {
	// Empty departure → treated as end of day 23:59
	if !windowsOverlapWithFlex("08:00", "", 0, 0, "20:00", "21:00", 0, 0) {
		t.Error("expected overlap when departure is empty (treated as end-of-day)")
	}
}

func TestWindowsOverlapWithFlex_NegativeStartClamped(t *testing.T) {
	// startFlex pushes start before midnight: startA = 0 - 100 = -100 → clamped to 0
	if !windowsOverlapWithFlex("00:00", "09:00", 100, 0, "08:00", "10:00", 0, 0) {
		t.Error("expected overlap with negative start clamped to 0")
	}
}

func TestWindowsOverlapWithFlex_NegativeStartBClamped(t *testing.T) {
	// startFlex on B pushes B start before midnight: startB = 0 - 100 = -100 → clamped to 0
	if !windowsOverlapWithFlex("08:00", "09:00", 0, 0, "00:00", "10:00", 100, 0) {
		t.Error("expected overlap with negative B start clamped to 0")
	}
}

func TestWindowsOverlapWithFlex_InvalidTimeDefaultsUsed(t *testing.T) {
	// Invalid arrival strings should default (arrival=0, departure=23:59)
	if !windowsOverlapWithFlex("bad", "bad", 0, 0, "08:00", "09:00", 0, 0) {
		t.Error("expected overlap when invalid time defaults are used")
	}
}

// ---- LikelihoodIsCoPresenceEligible tests ----

func TestLikelihoodIsCoPresenceEligible(t *testing.T) {
	tests := []struct {
		l    models4togd.Likelihood
		want bool
	}{
		{models4togd.LikelihoodYes, true},
		{models4togd.LikelihoodLikely, true},
		{models4togd.LikelihoodMaybe, false},
		{models4togd.LikelihoodUnlikely, false},
		{models4togd.LikelihoodNo, false},
	}
	for _, tc := range tests {
		got := LikelihoodIsCoPresenceEligible(tc.l)
		if got != tc.want {
			t.Errorf("LikelihoodIsCoPresenceEligible(%q) = %v, want %v", tc.l, got, tc.want)
		}
	}
}

// ---- EvaluateCoPresence tests ----

func TestEvaluateCoPresence_IntentNotFound(t *testing.T) {
	f := newMemFacade()
	// No intent seeded — should return nil (not-found is graceful)
	if err := f.EvaluateCoPresence(context.Background(), "sp1", "missing"); err != nil {
		t.Fatalf("expected nil for missing intent, got: %v", err)
	}
	if len(f.edges.written) != 0 {
		t.Errorf("expected no edges, got %d", len(f.edges.written))
	}
}

func TestEvaluateCoPresence_LikelihoodBelowLikely(t *testing.T) {
	f := newMemFacade()
	seedIntentForCoPresence(t, f.db, "int1", "u1", "sp1", "2025-08-01", "10:00", "11:00", models4togd.LikelihoodMaybe)
	// maybe < likely → no edges, no error
	if err := f.EvaluateCoPresence(context.Background(), "sp1", "int1"); err != nil {
		t.Fatalf("expected nil for below-likely intent, got: %v", err)
	}
	if len(f.edges.written) != 0 {
		t.Errorf("expected no edges, got %d", len(f.edges.written))
	}
}

func TestEvaluateCoPresence_SpotDayNotFound(t *testing.T) {
	f := newMemFacade()
	// Seed intent but no spot-day
	seedIntentForCoPresence(t, f.db, "int1", "u1", "sp1", "2025-08-01", "10:00", "11:00", models4togd.LikelihoodLikely)
	if err := f.EvaluateCoPresence(context.Background(), "sp1", "int1"); err != nil {
		t.Fatalf("expected nil when spot-day not found, got: %v", err)
	}
}

func TestEvaluateCoPresence_EdgeCreated(t *testing.T) {
	// A likely + B likely, windows overlap → ONE symmetric edge crosses the port
	f := newMemFacade()
	date := "2025-08-05"

	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "10:00", "12:00", models4togd.LikelihoodLikely)
	seedIntentForCoPresence(t, f.db, "intB", "u2", "sp1", date, "11:00", "13:00", models4togd.LikelihoodLikely)

	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", TimeDeparture: "12:00", Activities: []string{"run"}}},
		"intB": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "11:00", TimeDeparture: "13:00", Activities: []string{"run"}}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err != nil {
		t.Fatalf("EvaluateCoPresence: %v", err)
	}
	if len(f.edges.written) != 1 {
		t.Fatalf("expected 1 edge, got %d", len(f.edges.written))
	}
	edge := f.edges.written[0]
	want := CoAttendeeEdge{SpotID: "sp1", Date: date, IntentID: "intA", UserID: "u1", OtherIntentID: "intB", OtherUserID: "u2"}
	if edge != want {
		t.Errorf("edge = %+v, want %+v", edge, want)
	}
}

func TestEvaluateCoPresence_NoEdgeBelowLikelihood(t *testing.T) {
	// A likely + B maybe → no edge
	f := newMemFacade()
	date := "2025-08-06"

	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "10:00", "12:00", models4togd.LikelihoodLikely)
	seedIntentForCoPresence(t, f.db, "intB", "u2", "sp1", date, "11:00", "13:00", models4togd.LikelihoodMaybe)

	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", TimeDeparture: "12:00", Activities: []string{"run"}}},
		"intB": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodMaybe, TimeArrival: "11:00", TimeDeparture: "13:00", Activities: []string{"run"}}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err != nil {
		t.Fatalf("EvaluateCoPresence (no edge below likelihood): %v", err)
	}
	if len(f.edges.written) != 0 {
		t.Errorf("expected no edges, got %d", len(f.edges.written))
	}
}

func TestEvaluateCoPresence_NoEdgeWithoutOverlap(t *testing.T) {
	// A 08:00-09:00 zero flex + B 20:00-21:00 → no edge (no overlap)
	f := newMemFacade()
	date := "2025-08-07"

	sfm := 0
	efm := 0
	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "08:00", "09:00", models4togd.LikelihoodLikely)
	seedIntentForCoPresence(t, f.db, "intB", "u2", "sp1", date, "20:00", "21:00", models4togd.LikelihoodLikely)

	// Patch flex on intA
	if err := f.db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		intent := models4togd.NewIntentEntry("sp1", "intA")
		if err := tx.Get(ctx, intent.Record); err != nil {
			return err
		}
		intent.Data.StartFlexMinutes = &sfm
		intent.Data.EndFlexMinutes = &efm
		return tx.Set(ctx, intent.Record)
	}); err != nil {
		t.Fatalf("patch intent: %v", err)
	}

	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "08:00", TimeDeparture: "09:00", Activities: []string{"run"}, StartFlexMinutes: &sfm, EndFlexMinutes: &efm}},
		"intB": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "20:00", TimeDeparture: "21:00", Activities: []string{"run"}, StartFlexMinutes: &sfm, EndFlexMinutes: &efm}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err != nil {
		t.Fatalf("EvaluateCoPresence (no overlap): %v", err)
	}
	if len(f.edges.written) != 0 {
		t.Errorf("expected no edges, got %d", len(f.edges.written))
	}
}

func TestEvaluateCoPresence_FlexMakesOverlap(t *testing.T) {
	// A 08:00-09:00 endFlex=720 (12h) + B 20:00-21:00 → overlap → edge written
	f := newMemFacade()
	date := "2025-08-08"

	zeroFlex := 0
	bigFlex := 720 // 12 hours

	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "08:00", "09:00", models4togd.LikelihoodLikely)
	seedIntentForCoPresence(t, f.db, "intB", "u2", "sp1", date, "20:00", "21:00", models4togd.LikelihoodLikely)

	// Patch flex on intA
	if err := f.db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		intent := models4togd.NewIntentEntry("sp1", "intA")
		if err := tx.Get(ctx, intent.Record); err != nil {
			return err
		}
		intent.Data.StartFlexMinutes = &zeroFlex
		intent.Data.EndFlexMinutes = &bigFlex
		return tx.Set(ctx, intent.Record)
	}); err != nil {
		t.Fatalf("patch intent: %v", err)
	}

	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "08:00", TimeDeparture: "09:00", Activities: []string{"run"}, StartFlexMinutes: &zeroFlex, EndFlexMinutes: &bigFlex}},
		"intB": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "20:00", TimeDeparture: "21:00", Activities: []string{"run"}, StartFlexMinutes: &zeroFlex, EndFlexMinutes: &zeroFlex}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err != nil {
		t.Fatalf("EvaluateCoPresence (flex makes overlap): %v", err)
	}
	if len(f.edges.written) != 1 {
		t.Errorf("expected 1 edge, got %d", len(f.edges.written))
	}
}

func TestEvaluateCoPresence_SameUser(t *testing.T) {
	// Same user's two intents on same spot-day → no edge (skipped)
	f := newMemFacade()
	date := "2025-08-09"

	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "10:00", "12:00", models4togd.LikelihoodLikely)
	seedIntentForCoPresence(t, f.db, "intB", "u1", "sp1", date, "11:00", "13:00", models4togd.LikelihoodLikely)

	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", TimeDeparture: "12:00", Activities: []string{"run"}}},
		"intB": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "11:00", TimeDeparture: "13:00", Activities: []string{"run"}}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err != nil {
		t.Fatalf("EvaluateCoPresence (same user): %v", err)
	}
	if len(f.edges.written) != 0 {
		t.Errorf("expected no edges, got %d", len(f.edges.written))
	}
}

// ---- error branches (mock read tx + failing port) ----

func TestEvaluateCoPresence_GetIntentError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db error"))

	f := newMockReadFacade(t, mockTx)
	if err := f.EvaluateCoPresence(context.Background(), "sp1", "int1"); err == nil {
		t.Error("expected error from Get(intent), got nil")
	}
}

func TestEvaluateCoPresence_SpotDayGetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				// intent: found with likely
				markFound(r)
				if dbo, ok := r.Data().(*models4togd.IntentDbo); ok {
					dbo.Date = "2025-08-20"
					dbo.SpotID = "sp1"
					dbo.UserID = "u1"
					dbo.Likelihood = models4togd.LikelihoodLikely
					dbo.TimeArrival = "10:00"
					dbo.Activities = []string{"run"}
				}
				return nil
			}
			// spot-day: error
			return errors.New("spotday db error")
		}).Times(2)

	f := newMockReadFacade(t, mockTx)
	if err := f.EvaluateCoPresence(context.Background(), "sp1", "int1"); err == nil {
		t.Error("expected error from spot-day Get, got nil")
	}
}

func TestEvaluateCoPresence_EdgeWriteError(t *testing.T) {
	// The port's write failure surfaces from EvaluateCoPresence.
	f := newMemFacade()
	f.edges.writeErr = errors.New("edge write failed")
	date := "2025-08-05"

	seedIntentForCoPresence(t, f.db, "intA", "u1", "sp1", date, "10:00", "12:00", models4togd.LikelihoodLikely)
	seedSpotDay(t, f.db, "sp1", date, map[string]*models4togd.SpotDayIntent{
		"intA": {UserID: "u1", UserTitle: "Alice", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "10:00", TimeDeparture: "12:00", Activities: []string{"run"}}},
		"intB": {UserID: "u2", UserTitle: "Bob", IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodLikely, TimeArrival: "11:00", TimeDeparture: "13:00", Activities: []string{"run"}}},
	})

	if err := f.EvaluateCoPresence(context.Background(), "sp1", "intA"); err == nil {
		t.Error("expected error from failing EdgeWriter, got nil")
	}
}

// ---- RetractCoPresence tests ----

func TestRetractCoPresence_Success(t *testing.T) {
	f := newMemFacade()
	if err := f.RetractCoPresence(context.Background(), "sp1", "int1"); err != nil {
		t.Fatalf("RetractCoPresence: %v", err)
	}
	if len(f.edges.removed) != 1 || f.edges.removed[0] != [2]string{"sp1", "int1"} {
		t.Errorf("removed = %v, want [(sp1 int1)]", f.edges.removed)
	}
}

func TestRetractCoPresence_PortError(t *testing.T) {
	f := newMemFacade()
	f.edges.removeErr = errors.New("remove failed")
	if err := f.RetractCoPresence(context.Background(), "sp1", "int1"); err == nil {
		t.Error("expected error from failing EdgeWriter, got nil")
	}
}
