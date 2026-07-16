package models4togd

import (
	"testing"
	"time"

	"github.com/strongo/strongoapp/with"
)

func validCreatedFields() with.CreatedFields {
	return with.CreatedFields{
		CreatedAtField: with.CreatedAtField{CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)},
		CreatedByField: with.CreatedByField{CreatedBy: "user1"},
	}
}

func TestSpotBase_GetEmoji(t *testing.T) {
	v := &SpotBase{Emoji: "🌟", Title: "Some spot"}
	if actual := v.GetEmoji(); actual != "🌟" {
		t.Errorf("GetEmoji() = %q, want 🌟", actual)
	}
}

func TestSpotBase_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		spot    SpotBase
		wantErr bool
	}{
		{"valid", SpotBase{Title: "Some spot"}, false},
		{"empty title", SpotBase{}, true},
		{"title with spaces", SpotBase{Title: " Some spot "}, true},
		{"bad location", SpotBase{Title: "Some spot", WithLocationFields: WithLocationFields{Country: " IE "}}, true},
		{"bad activities", SpotBase{Title: "Some spot", WithActivities: WithActivities{Activities: []string{" hiking "}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.spot.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSpotBase_CloneBase(t *testing.T) {
	v := &SpotBase{
		Title:              "Some spot",
		WithLocationFields: WithLocationFields{Country: "IE", City: "Dublin"},
		WithActivities:     WithActivities{Activities: []string{"hiking", "swimming"}},
	}
	clone := v.CloneBase()
	if !v.Equal(clone) {
		t.Error("clone should be equal to original")
	}
	clone.Activities[0] = "changed"
	if v.Activities[0] != "hiking" {
		t.Error("clone should not share activities slice with original")
	}
}

func TestSpotBase_Equal(t *testing.T) {
	base := SpotBase{
		Title:              "Some spot",
		WithLocationFields: WithLocationFields{Country: "IE"},
		WithActivities:     WithActivities{Activities: []string{"hiking"}},
	}
	for _, tc := range []struct {
		name     string
		other    SpotBase
		expected bool
	}{
		{"equal", SpotBase{Title: "Some spot", WithLocationFields: WithLocationFields{Country: "IE"}, WithActivities: WithActivities{Activities: []string{"hiking"}}}, true},
		{"different title", SpotBase{Title: "Other", WithLocationFields: WithLocationFields{Country: "IE"}, WithActivities: WithActivities{Activities: []string{"hiking"}}}, false},
		{"different activities count", SpotBase{Title: "Some spot", WithLocationFields: WithLocationFields{Country: "IE"}}, false},
		{"different activity", SpotBase{Title: "Some spot", WithLocationFields: WithLocationFields{Country: "IE"}, WithActivities: WithActivities{Activities: []string{"yoga"}}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := base
			if actual := v.Equal(tc.other); actual != tc.expected {
				t.Errorf("Equal() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestSpotBrief(t *testing.T) {
	brief := &SpotBrief{
		SpotBase:   SpotBase{Title: "Some spot", WithActivities: WithActivities{Activities: []string{"hiking"}}},
		IsFavorite: true,
	}
	t.Run("CloneBrief", func(t *testing.T) {
		clone := brief.CloneBrief()
		if !clone.Equal(*brief) {
			t.Error("clone should be equal to original")
		}
	})
	t.Run("Equal", func(t *testing.T) {
		other := *brief.CloneBrief()
		other.IsFavorite = false
		if brief.Equal(other) {
			t.Error("expected not equal when IsFavorite differs")
		}
		other = *brief.CloneBrief()
		other.Title = "Other"
		if brief.Equal(other) {
			t.Error("expected not equal when SpotBase differs")
		}
	})
	t.Run("Validate", func(t *testing.T) {
		if err := brief.Validate(); err != nil {
			t.Errorf("expected valid, got %v", err)
		}
	})
}

func TestSpotCodeDbo_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		dbo     SpotCodeDbo
		wantErr bool
	}{
		{"valid", SpotCodeDbo{SpotID: "spot1"}, false},
		{"empty", SpotCodeDbo{}, true},
		{"spaces", SpotCodeDbo{SpotID: " spot1 "}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.dbo.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewSpotCodeEntry(t *testing.T) {
	entry := NewSpotCodeEntry("code1")
	if entry.ID != "code1" {
		t.Errorf("entry.ID = %q, want 'code1'", entry.ID)
	}
	if entry.Key.Collection() != SpotCodesCollection {
		t.Errorf("collection = %q, want %q", entry.Key.Collection(), SpotCodesCollection)
	}
}

func TestSpotDbo_Equal(t *testing.T) {
	newSpot := func() SpotDbo {
		return SpotDbo{
			SpotBase:      SpotBase{Title: "Some spot"},
			CreatedFields: validCreatedFields(),
			MapLinks:      map[string]string{"google": "https://maps.app.goo.gl/x"},
		}
	}
	v := newSpot()
	t.Run("equal", func(t *testing.T) {
		if !v.Equal(newSpot()) {
			t.Error("expected equal")
		}
	})
	t.Run("different base", func(t *testing.T) {
		other := newSpot()
		other.Title = "Other"
		if v.Equal(other) {
			t.Error("expected not equal")
		}
	})
	t.Run("different map link value", func(t *testing.T) {
		other := newSpot()
		other.MapLinks["google"] = "https://other"
		if v.Equal(other) {
			t.Error("expected not equal")
		}
	})
	t.Run("missing map link key", func(t *testing.T) {
		other := newSpot()
		other.MapLinks = map[string]string{}
		if v.Equal(other) {
			t.Error("expected not equal")
		}
	})
}

func TestSpotDbo_Validate(t *testing.T) {
	newValid := func() SpotDbo {
		return SpotDbo{
			SpotBase:      SpotBase{Title: "Some spot"},
			CreatedFields: validCreatedFields(),
		}
	}
	t.Run("valid", func(t *testing.T) {
		v := newValid()
		if err := v.Validate(); err != nil {
			t.Errorf("expected valid, got %v", err)
		}
	})
	t.Run("bad base", func(t *testing.T) {
		v := newValid()
		v.Title = ""
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("bad created fields", func(t *testing.T) {
		v := newValid()
		v.CreatedFields = with.CreatedFields{}
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("bad timezone", func(t *testing.T) {
		v := newValid()
		v.Timezone = &Timezone{}
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
}

func TestNewSpotEntry(t *testing.T) {
	entry := NewSpotEntry("spot1")
	if entry.ID != "spot1" {
		t.Errorf("entry.ID = %q, want 'spot1'", entry.ID)
	}
	// Spot-space layout: the spot DBO is the module doc of its own space.
	if s := entry.Key.String(); s != "spaces/spot~spot1/ext/togethered" {
		t.Errorf("key path = %q, want spot-space module doc", s)
	}
}

func TestNewSpotEntryFromBase(t *testing.T) {
	base := SpotBase{Title: "Some spot"}
	entry := NewSpotEntryFromBase("spot1", base)
	if entry.ID != "spot1" {
		t.Errorf("entry.ID = %q, want 'spot1'", entry.ID)
	}
	if entry.Data.Title != "Some spot" {
		t.Errorf("entry.Data.Title = %q, want 'Some spot'", entry.Data.Title)
	}
}

func TestSpotDayIntent_Validate(t *testing.T) {
	newValid := func() SpotDayIntent {
		return SpotDayIntent{
			UserID:    "user1",
			UserTitle: "User One",
			IntentBase: IntentBase{
				Likelihood:  LikelihoodYes,
				TimeArrival: "10:00",
			},
		}
	}
	t.Run("valid", func(t *testing.T) {
		v := newValid()
		if err := v.Validate(); err != nil {
			t.Errorf("expected valid, got %v", err)
		}
	})
	t.Run("missing userID", func(t *testing.T) {
		v := newValid()
		v.UserID = ""
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("missing userTitle", func(t *testing.T) {
		v := newValid()
		v.UserTitle = ""
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
}

func TestSpotDayDbo_GetIntentByUserID(t *testing.T) {
	dbo := &SpotDayDbo{Intents: map[string]*SpotDayIntent{
		"intent1": {UserID: "user1"},
	}}
	t.Run("found", func(t *testing.T) {
		intentID, intent := dbo.GetIntentByUserID("user1")
		if intentID != "intent1" || intent == nil {
			t.Errorf("GetIntentByUserID('user1') = %q, %v", intentID, intent)
		}
	})
	t.Run("not found", func(t *testing.T) {
		intentID, intent := dbo.GetIntentByUserID("user2")
		if intentID != "" || intent != nil {
			t.Errorf("GetIntentByUserID('user2') = %q, %v", intentID, intent)
		}
	})
	t.Run("panics on empty uid", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic")
			}
		}()
		dbo.GetIntentByUserID("")
	})
}

func TestSpotDayDbo_Validate(t *testing.T) {
	validIntent := &SpotDayIntent{
		UserID:    "user1",
		UserTitle: "User One",
		IntentBase: IntentBase{
			Likelihood:  LikelihoodYes,
			TimeArrival: "10:00",
		},
	}
	t.Run("valid", func(t *testing.T) {
		v := &SpotDayDbo{Intents: map[string]*SpotDayIntent{"intent1": validIntent}}
		if err := v.Validate(); err != nil {
			t.Errorf("expected valid, got %v", err)
		}
	})
	t.Run("no intents", func(t *testing.T) {
		v := &SpotDayDbo{}
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("empty key", func(t *testing.T) {
		v := &SpotDayDbo{Intents: map[string]*SpotDayIntent{" ": validIntent}}
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("invalid intent", func(t *testing.T) {
		v := &SpotDayDbo{Intents: map[string]*SpotDayIntent{"intent1": {}}}
		if err := v.Validate(); err == nil {
			t.Error("expected error")
		}
	})
}

func TestNewSpotDayEntry(t *testing.T) {
	date := time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)
	entry := NewSpotDayEntry("spot1", date)
	if entry.ID != "2024-05-06" {
		t.Errorf("entry.ID = %q, want '2024-05-06'", entry.ID)
	}
	if entry.Key.Collection() != DaysCollection {
		t.Errorf("collection = %q, want %q", entry.Key.Collection(), DaysCollection)
	}
}
