package models4togd

import (
	"testing"
	"time"
)

func TestTimezone_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		tz      *Timezone
		wantErr bool
	}{
		{"nil ok", nil, false},
		{"valid iana", &Timezone{Iana: "Europe/Dublin"}, false},
		{"valid UTC", &Timezone{Iana: "UTC"}, false},
		{"valid GMT", &Timezone{Iana: "GMT"}, false},
		{"empty iana", &Timezone{}, true},
		{"no slash not UTC/GMT", &Timezone{Iana: "Dublin"}, true},
		{"too many slashes", &Timezone{Iana: "Europe/Dublin/Center"}, true},
		{"offset not multiple of 15", &Timezone{Iana: "Europe/Dublin", OffsetMinutes: 7}, true},
		{"offset multiple of 15", &Timezone{Iana: "Europe/Dublin", OffsetMinutes: 60}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.tz.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestWithTimezone_Validate(t *testing.T) {
	v := WithTimezone{}
	if err := v.Validate(); err != nil {
		t.Errorf("nil timezone should be valid, got %v", err)
	}
	v.Timezone = &Timezone{}
	if err := v.Validate(); err == nil {
		t.Error("expected error for empty iana")
	}
}

func TestWithTimezone_SetTimezone(t *testing.T) {
	t.Run("sets timezone and returns update", func(t *testing.T) {
		v := WithTimezone{}
		loc, err := time.LoadLocation("Europe/Dublin")
		if err != nil {
			t.Fatal(err)
		}
		updates, err := v.SetTimezone(loc)
		if err != nil {
			t.Fatalf("SetTimezone() error = %v", err)
		}
		if len(updates) != 1 {
			t.Fatalf("expected 1 update, got %d", len(updates))
		}
		if v.Timezone == nil || v.Timezone.Iana != "Europe/Dublin" {
			t.Errorf("Timezone = %+v", v.Timezone)
		}
	})
	t.Run("no update when unchanged", func(t *testing.T) {
		v := WithTimezone{}
		loc := time.UTC
		if _, err := v.SetTimezone(loc); err != nil {
			t.Fatal(err)
		}
		updates, err := v.SetTimezone(loc)
		if err != nil {
			t.Fatalf("SetTimezone() error = %v", err)
		}
		if len(updates) != 0 {
			t.Errorf("expected no updates, got %d", len(updates))
		}
	})
	t.Run("panics on nil location", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic")
			}
		}()
		v := WithTimezone{}
		_, _ = v.SetTimezone(nil)
	})
}

func TestGeoPoint_Valid(t *testing.T) {
	for _, tc := range []struct {
		name     string
		point    GeoPoint
		expected bool
	}{
		{"zero", GeoPoint{}, true},
		{"valid", GeoPoint{Lat: 53.35, Lng: -6.26}, true},
		{"lat too high", GeoPoint{Lat: 91}, false},
		{"lat too low", GeoPoint{Lat: -91}, false},
		{"lng too high", GeoPoint{Lng: 181}, false},
		{"lng too low", GeoPoint{Lng: -181}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := tc.point.Valid(); actual != tc.expected {
				t.Errorf("Valid() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestSpotSpaceKeys(t *testing.T) {
	if id := SpotSpaceID("spot1"); id != "spot~spot1" {
		t.Errorf("SpotSpaceID = %q", id)
	}
	if s := NewSpotSpaceKey("spot1").String(); s != "spaces/spot~spot1" {
		t.Errorf("NewSpotSpaceKey = %q", s)
	}
	if s := NewSpotExtKey("spot1").String(); s != "spaces/spot~spot1/ext/togethered" {
		t.Errorf("NewSpotExtKey = %q", s)
	}
	if s := NewUserKey("user1").String(); s != "users/user1" {
		t.Errorf("NewUserKey = %q", s)
	}
	if s := NewSpotDayKey("spot1", time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)).String(); s != "spaces/spot~spot1/ext/togethered/days/2024-05-06" {
		t.Errorf("NewSpotDayKey = %q", s)
	}
	if s := NewUserTogetheredKey("user1").String(); s != "users/user1/ext/togethered" {
		t.Errorf("NewUserTogetheredKey = %q", s)
	}
}
