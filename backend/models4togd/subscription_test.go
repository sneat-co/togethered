package models4togd

import (
	"reflect"
	"testing"
	"time"

	"github.com/strongo/strongoapp/with"
)

func TestSubscriptionID(t *testing.T) {
	target := NewFollowTarget(FollowSpot, "spot 1")
	if actual := SubscriptionID(target, "user 1"); actual != "spot=spot+1&uid=user+1" {
		t.Errorf("SubscriptionID() = %q", actual)
	}
}

func TestSubscriptionDbo_RemoveActivities(t *testing.T) {
	t.Run("remove all when empty", func(t *testing.T) {
		v := &SubscriptionDbo{}
		if updates := v.RemoveActivities([]string{All}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
	t.Run("remove all when non-empty", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking"}}
		if updates := v.RemoveActivities([]string{All}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
		if len(v.Activities) != 0 {
			t.Errorf("expected empty activities, got %v", v.Activities)
		}
	})
	t.Run("remove existing", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking", "yoga"}}
		updates := v.RemoveActivities([]string{"hiking"})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Activities, []string{"yoga"}) {
			t.Errorf("activities = %v, want [yoga]", v.Activities)
		}
	})
	t.Run("remove missing", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking"}}
		if updates := v.RemoveActivities([]string{"yoga"}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
}

func TestSubscriptionDbo_AddActivities(t *testing.T) {
	t.Run("add all when already all", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{All}}
		if updates := v.AddActivities([]string{All}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
	t.Run("add all", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking"}}
		updates := v.AddActivities([]string{All})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Activities, []string{All}) {
			t.Errorf("activities = %v, want [*]", v.Activities)
		}
	})
	t.Run("add new", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking"}}
		updates := v.AddActivities([]string{"yoga"})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Activities, []string{"hiking", "yoga"}) {
			t.Errorf("activities = %v", v.Activities)
		}
	})
	t.Run("add existing", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{"hiking"}}
		if updates := v.AddActivities([]string{"hiking"}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
	t.Run("add to all drops the all marker", func(t *testing.T) {
		v := &SubscriptionDbo{Activities: []string{All}}
		updates := v.AddActivities([]string{"yoga"})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Activities, []string{"yoga"}) {
			t.Errorf("activities = %v, want [yoga]", v.Activities)
		}
	})
}

func TestSubscriptionDbo_AddWeekdays(t *testing.T) {
	t.Run("add all when already all", func(t *testing.T) {
		v := &SubscriptionDbo{Weekdays: []string{All}}
		if updates := v.AddWeekdays([]string{All}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
	t.Run("add all", func(t *testing.T) {
		v := &SubscriptionDbo{Weekdays: []string{"mo"}}
		updates := v.AddWeekdays([]string{All})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Weekdays, []string{All}) {
			t.Errorf("weekdays = %v, want [*]", v.Weekdays)
		}
	})
	t.Run("add new", func(t *testing.T) {
		v := &SubscriptionDbo{Weekdays: []string{"mo"}}
		updates := v.AddWeekdays([]string{"tu"})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
	})
	t.Run("add existing", func(t *testing.T) {
		v := &SubscriptionDbo{Weekdays: []string{"mo"}}
		if updates := v.AddWeekdays([]string{"mo"}); updates != nil {
			t.Errorf("expected nil updates, got %v", updates)
		}
	})
	t.Run("all marker trimmed when extra weekdays", func(t *testing.T) {
		v := &SubscriptionDbo{Weekdays: []string{All, "mo"}}
		updates := v.AddWeekdays([]string{"mo"})
		if len(updates) != 1 {
			t.Errorf("expected 1 update, got %v", updates)
		}
		if !reflect.DeepEqual(v.Weekdays, []string{"mo"}) {
			t.Errorf("weekdays = %v, want [mo]", v.Weekdays)
		}
	})
}

func TestSubscriptionDbo_AllActivitiesAllWeekdays(t *testing.T) {
	v := &SubscriptionDbo{Activities: []string{All}, Weekdays: []string{"mo"}}
	if !v.AllActivities() {
		t.Error("expected AllActivities() == true")
	}
	if v.AllWeekdays() {
		t.Error("expected AllWeekdays() == false")
	}
}

func TestSubscriptionDbo_Validate(t *testing.T) {
	newValid := func() *SubscriptionDbo {
		return &SubscriptionDbo{
			CreatedAtField: with.CreatedAtField{CreatedAt: time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC)},
			UserID:         "user1",
			Target:         "spot=spot1",
			Activities:     []string{"hiking"},
			Weekdays:       []string{"mo"},
			UpdatedAt:      time.Date(2024, 1, 2, 3, 4, 5, 0, time.UTC),
		}
	}
	for _, tc := range []struct {
		name    string
		mutate  func(*SubscriptionDbo)
		wantErr bool
	}{
		{"valid", func(*SubscriptionDbo) {}, false},
		{"all activities and weekdays", func(v *SubscriptionDbo) { v.Activities = []string{All}; v.Weekdays = []string{All} }, false},
		{"empty userID", func(v *SubscriptionDbo) { v.UserID = "" }, true},
		{"empty target", func(v *SubscriptionDbo) { v.Target = "" }, true},
		{"no activities", func(v *SubscriptionDbo) { v.Activities = nil }, true},
		{"all activities with extra", func(v *SubscriptionDbo) { v.Activities = []string{All, "hiking"} }, true},
		{"all activity not at index 0", func(v *SubscriptionDbo) { v.Activities = []string{"hiking", All} }, true},
		{"empty activity", func(v *SubscriptionDbo) { v.Activities = []string{" "} }, true},
		{"activity with spaces", func(v *SubscriptionDbo) { v.Activities = []string{" hiking "} }, true},
		{"no weekdays", func(v *SubscriptionDbo) { v.Weekdays = nil }, true},
		{"all weekdays with extra", func(v *SubscriptionDbo) { v.Weekdays = []string{All, "mo"} }, true},
		{"weekday with spaces", func(v *SubscriptionDbo) { v.Weekdays = []string{" mo "} }, true},
		{"zero updatedAt", func(v *SubscriptionDbo) { v.UpdatedAt = time.Time{} }, true},
		{"zero createdAt", func(v *SubscriptionDbo) { v.CreatedAt = time.Time{} }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := newValid()
			tc.mutate(v)
			if err := v.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewSubscriptionEntry(t *testing.T) {
	t.Run("spot target lives in the spot space", func(t *testing.T) {
		target := NewFollowTarget(FollowSpot, "spot1")
		entry := NewSubscriptionEntry(target, "user1")
		if entry.ID != "spot=spot1&uid=user1" {
			t.Errorf("entry.ID = %q", entry.ID)
		}
		if entry.Data.UserID != "user1" {
			t.Errorf("entry.Data.UserID = %q", entry.Data.UserID)
		}
		if entry.Data.Target != "spot=spot1" {
			t.Errorf("entry.Data.Target = %q", entry.Data.Target)
		}
		if s := entry.Key.String(); s != "spaces/spot~spot1/ext/togethered/subscriptions/spot=spot1&uid=user1" {
			t.Errorf("key path = %q", s)
		}
	})
	t.Run("user target lives under the followed user", func(t *testing.T) {
		target := NewFollowTarget(FollowUser, "user2")
		entry := NewSubscriptionEntry(target, "user1")
		if s := entry.Key.String(); s != "users/user2/ext/togethered/subscriptions/user=user2&uid=user1" {
			t.Errorf("key path = %q", s)
		}
	})
	t.Run("unsupported target kind panics", func(t *testing.T) {
		defer func() {
			if r := recover(); r == nil {
				t.Error("expected panic")
			}
		}()
		NewSubscriptionEntry(NewFollowTarget(FollowLocation, "loc1"), "user1")
	})
}

func TestNewSubscriptionsCollectionRef(t *testing.T) {
	ref := NewSubscriptionsCollectionRef(NewFollowTarget(FollowSpot, "spot1"), "subs")
	if ref.Name() != SubscriptionsCollection {
		t.Errorf("name = %q, want %q", ref.Name(), SubscriptionsCollection)
	}
	if ref.Alias() != "subs" {
		t.Errorf("alias = %q, want 'subs'", ref.Alias())
	}
}
