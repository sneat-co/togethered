package models4togd

import (
	"testing"
	"time"

	"github.com/strongo/strongoapp/with"
)

func validIntentBase() IntentBase {
	return IntentBase{
		Likelihood:    LikelihoodYes,
		TimeArrival:   "10:00",
		TimeDeparture: "18:00",
		Activities:    []string{"hiking"},
		Note:          "see you there",
	}
}

func intPtr(i int) *int { return &i }

func TestIntentBase_EffectiveStartFlex(t *testing.T) {
	v := IntentBase{}
	if v.EffectiveStartFlex() != DefaultFlexMinutes {
		t.Errorf("nil StartFlexMinutes: got %d, want %d", v.EffectiveStartFlex(), DefaultFlexMinutes)
	}
	v.StartFlexMinutes = intPtr(0)
	if v.EffectiveStartFlex() != 0 {
		t.Errorf("*0 StartFlexMinutes: got %d, want 0", v.EffectiveStartFlex())
	}
	v.StartFlexMinutes = intPtr(60)
	if v.EffectiveStartFlex() != 60 {
		t.Errorf("*60 StartFlexMinutes: got %d, want 60", v.EffectiveStartFlex())
	}
}

func TestIntentBase_EffectiveEndFlex(t *testing.T) {
	v := IntentBase{}
	if v.EffectiveEndFlex() != DefaultFlexMinutes {
		t.Errorf("nil EndFlexMinutes: got %d, want %d", v.EffectiveEndFlex(), DefaultFlexMinutes)
	}
	v.EndFlexMinutes = intPtr(0)
	if v.EffectiveEndFlex() != 0 {
		t.Errorf("*0 EndFlexMinutes: got %d, want 0", v.EffectiveEndFlex())
	}
	v.EndFlexMinutes = intPtr(120)
	if v.EffectiveEndFlex() != 120 {
		t.Errorf("*120 EndFlexMinutes: got %d, want 120", v.EffectiveEndFlex())
	}
}

func TestIntentBase_Equal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mutate   func(*IntentBase)
		expected bool
	}{
		{"equal", func(*IntentBase) {}, true},
		{"different likelihood", func(v *IntentBase) { v.Likelihood = LikelihoodNo }, false},
		{"different activities count", func(v *IntentBase) { v.Activities = nil }, false},
		{"different activity", func(v *IntentBase) { v.Activities = []string{"yoga"} }, false},
		{"different visibility", func(v *IntentBase) { v.Visibility = "circle" }, false},
		{"different liftSeats", func(v *IntentBase) { v.LiftSeats = 2 }, false},
		{"different liftArea", func(v *IntentBase) { v.LiftArea = "north gate" }, false},
		{"different startFlex nil vs set", func(v *IntentBase) { v.StartFlexMinutes = intPtr(60) }, false},
		{"different endFlex nil vs set", func(v *IntentBase) { v.EndFlexMinutes = intPtr(60) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := validIntentBase()
			other := validIntentBase()
			tc.mutate(&other)
			if actual := v.Equal(other); actual != tc.expected {
				t.Errorf("Equal() = %v, want %v", actual, tc.expected)
			}
		})
	}
	// Cover the branch where both StartFlexMinutes/EndFlexMinutes are non-nil but differ
	t.Run("different startFlex both non-nil", func(t *testing.T) {
		v := validIntentBase()
		v.StartFlexMinutes = intPtr(30)
		other := validIntentBase()
		other.StartFlexMinutes = intPtr(60)
		if v.Equal(other) {
			t.Error("Equal() = true for different StartFlexMinutes, want false")
		}
	})
	t.Run("different endFlex both non-nil", func(t *testing.T) {
		v := validIntentBase()
		v.EndFlexMinutes = intPtr(30)
		other := validIntentBase()
		other.EndFlexMinutes = intPtr(60)
		if v.Equal(other) {
			t.Error("Equal() = true for different EndFlexMinutes, want false")
		}
	})
}

func TestIntentBase_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutate  func(*IntentBase)
		wantErr bool
	}{
		{"valid", func(*IntentBase) {}, false},
		{"empty likelihood", func(v *IntentBase) { v.Likelihood = "" }, true},
		{"bad likelihood", func(v *IntentBase) { v.Likelihood = "perhaps" }, true},
		{"empty activity", func(v *IntentBase) { v.Activities = []string{" "} }, true},
		{"activity with spaces", func(v *IntentBase) { v.Activities = []string{" hiking "} }, true},
		{"empty timeArrival", func(v *IntentBase) { v.TimeArrival = "" }, true},
		{"bad timeArrival", func(v *IntentBase) { v.TimeArrival = "25:99" }, true},
		{"bad timeDeparture", func(v *IntentBase) { v.TimeDeparture = "25:99" }, true},
		{"empty timeDeparture", func(v *IntentBase) { v.TimeDeparture = "" }, false},
		{"note with spaces", func(v *IntentBase) { v.Note = " note " }, true},
		// Visibility
		{"visibility circle", func(v *IntentBase) { v.Visibility = "circle" }, false},
		{"visibility spot-followers", func(v *IntentBase) { v.Visibility = "spot-followers" }, false},
		{"visibility public", func(v *IntentBase) { v.Visibility = "public" }, false},
		{"visibility empty ok", func(v *IntentBase) { v.Visibility = "" }, false},
		{"visibility bad value", func(v *IntentBase) { v.Visibility = "private" }, true},
		// StartFlexMinutes
		{"startFlexMinutes nil ok", func(v *IntentBase) { v.StartFlexMinutes = nil }, false},
		{"startFlexMinutes zero ok", func(v *IntentBase) { v.StartFlexMinutes = intPtr(0) }, false},
		{"startFlexMinutes positive ok", func(v *IntentBase) { v.StartFlexMinutes = intPtr(60) }, false},
		{"startFlexMinutes negative fails", func(v *IntentBase) { v.StartFlexMinutes = intPtr(-1) }, true},
		// EndFlexMinutes
		{"endFlexMinutes nil ok", func(v *IntentBase) { v.EndFlexMinutes = nil }, false},
		{"endFlexMinutes zero ok", func(v *IntentBase) { v.EndFlexMinutes = intPtr(0) }, false},
		{"endFlexMinutes positive ok", func(v *IntentBase) { v.EndFlexMinutes = intPtr(60) }, false},
		{"endFlexMinutes negative fails", func(v *IntentBase) { v.EndFlexMinutes = intPtr(-1) }, true},
		// LiftSeats
		{"liftSeats zero ok", func(v *IntentBase) { v.LiftSeats = 0 }, false},
		{"liftSeats positive ok", func(v *IntentBase) { v.LiftSeats = 3 }, false},
		{"liftSeats negative fails", func(v *IntentBase) { v.LiftSeats = -1 }, true},
		// LiftArea
		{"liftArea ok", func(v *IntentBase) { v.LiftArea = "north gate" }, false},
		{"liftArea with spaces fails", func(v *IntentBase) { v.LiftArea = " north gate " }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := validIntentBase()
			tc.mutate(&v)
			if err := v.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func validIntentDbo() *IntentDbo {
	return &IntentDbo{
		Date:           "2024-05-06",
		UserID:         "user1",
		SpotID:         "spot1",
		CreatedAtField: with.CreatedAtField{CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)},
		CreatedOn:      "bot1@telegram",
		IntentBase:     validIntentBase(),
	}
}

func TestIntentDbo_GetDate(t *testing.T) {
	v := validIntentDbo()
	date, err := v.GetDate()
	if err != nil {
		t.Fatalf("GetDate() error = %v", err)
	}
	if date.Format(time.DateOnly) != "2024-05-06" {
		t.Errorf("GetDate() = %v", date)
	}
}

func TestIntentDbo_Equal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		mutate   func(*IntentDbo)
		expected bool
	}{
		{"equal", func(*IntentDbo) {}, true},
		{"different date", func(v *IntentDbo) { v.Date = "2024-05-07" }, false},
		{"different base", func(v *IntentDbo) { v.Likelihood = LikelihoodNo }, false},
		{"different location", func(v *IntentDbo) { v.Country = "IE" }, false},
		{"different geo point", func(v *IntentDbo) { v.GeoPoint = &GeoPoint{Lat: 1} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := validIntentDbo()
			other := validIntentDbo()
			tc.mutate(other)
			if actual := v.Equal(other); actual != tc.expected {
				t.Errorf("Equal() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestIntentDbo_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		mutate  func(*IntentDbo)
		wantErr bool
	}{
		{"valid", func(*IntentDbo) {}, false},
		{"empty date", func(v *IntentDbo) { v.Date = "" }, true},
		{"bad date", func(v *IntentDbo) { v.Date = "not-a-date" }, true},
		{"zero date", func(v *IntentDbo) { v.Date = "0001-01-01" }, true},
		{"date too far in future", func(v *IntentDbo) { v.Date = "9999-12-31" }, true},
		{"date too far in past", func(v *IntentDbo) { v.Date = "1999-12-31" }, true},
		{"empty spotID", func(v *IntentDbo) { v.SpotID = "" }, true},
		{"empty userID", func(v *IntentDbo) { v.UserID = "" }, true},
		{"bad intent base", func(v *IntentDbo) { v.Likelihood = "" }, true},
		{"empty createdOn", func(v *IntentDbo) { v.CreatedOn = "" }, true},
		{"bad location", func(v *IntentDbo) { v.Country = " IE " }, true},
		{"bad geo point", func(v *IntentDbo) { v.GeoPoint = &GeoPoint{Lat: 91} }, true},
		{"valid geo point", func(v *IntentDbo) { v.GeoPoint = &GeoPoint{Lat: 1, Lng: 2} }, false},
		{"ride note without ride flags", func(v *IntentDbo) { v.RideNote = "need a lift" }, true},
		{"ride note with ride needed", func(v *IntentDbo) { v.RideNote = "need a lift"; v.RideNeeded = true }, false},
		{"missing createdAt", func(v *IntentDbo) { v.CreatedAt = time.Time{} }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := validIntentDbo()
			tc.mutate(v)
			if err := v.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewIntentKey(t *testing.T) {
	key := NewIntentKey("spot1", "intent1")
	if key.Collection() != IntentsCollection {
		t.Errorf("collection = %q, want %q", key.Collection(), IntentsCollection)
	}
	if key.ID != "intent1" {
		t.Errorf("id = %v, want 'intent1'", key.ID)
	}
	// Spot-space layout: /spaces/spot~spot1/ext/togethered/intents/intent1
	if s := key.String(); s != "spaces/spot~spot1/ext/togethered/intents/intent1" {
		t.Errorf("key path = %q", s)
	}
}

func TestNewIntentEntry(t *testing.T) {
	entry := NewIntentEntry("spot1", "intent1")
	if entry.ID != "intent1" {
		t.Errorf("entry.ID = %q, want 'intent1'", entry.ID)
	}
	if entry.Data == nil {
		t.Error("expected non-nil data")
	}
}

func TestNewIntentEntryWithIncompleteKey(t *testing.T) {
	entry := NewIntentEntryWithIncompleteKey("spot1")
	if entry.ID != "" {
		t.Errorf("entry.ID = %q, want ''", entry.ID)
	}
	if entry.Key.Collection() != IntentsCollection {
		t.Errorf("collection = %q, want %q", entry.Key.Collection(), IntentsCollection)
	}
	if p := entry.Key.Parent(); p == nil || p.String() != "spaces/spot~spot1/ext/togethered" {
		t.Errorf("parent = %v, want spot-space ext doc", p)
	}
}
