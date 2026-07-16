package models4togd

import (
	"testing"
)

func TestNewFollowTarget(t *testing.T) {
	target := NewFollowTarget(FollowUser, "user1")
	if target.Kind != FollowUser || target.ID != "user1" {
		t.Errorf("NewFollowTarget() = %+v", target)
	}
}

func TestFollowTarget_String(t *testing.T) {
	target := NewFollowTarget(FollowSpot, "spot1")
	if actual := target.String(); actual != "spot=spot1" {
		t.Errorf("String() = %q", actual)
	}
}

func TestFollowTarget_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		target  FollowTarget
		wantErr bool
	}{
		{"valid", FollowTarget{Kind: FollowSpot, ID: "spot1"}, false},
		{"empty id", FollowTarget{Kind: FollowSpot}, true},
		{"id with spaces", FollowTarget{Kind: FollowSpot, ID: " spot1 "}, true},
		{"empty kind", FollowTarget{ID: "spot1"}, true},
		{"kind with spaces", FollowTarget{Kind: " spot ", ID: "spot1"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.target.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseFollowTarget(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		target, err := ParseFollowTarget("spot=spot1")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if target.Kind != FollowSpot || target.ID != "spot1" {
			t.Errorf("ParseFollowTarget() = %+v", target)
		}
	})
	t.Run("no separator", func(t *testing.T) {
		if _, err := ParseFollowTarget("spot1"); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("invalid target", func(t *testing.T) {
		if _, err := ParseFollowTarget("spot="); err == nil {
			t.Error("expected error")
		}
	})
}

func TestFollowKey_String(t *testing.T) {
	key := FollowKey{FollowTarget: NewFollowTarget(FollowSpot, "spot1"), Activity: "hiking"}
	if actual := key.String(); actual != "spot=spot1" {
		t.Errorf("String() = %q", actual)
	}
}

func TestFollowKey_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		key     FollowKey
		wantErr bool
	}{
		{"valid", FollowKey{FollowTarget: FollowTarget{Kind: FollowSpot, ID: "spot1"}, Activity: "hiking"}, false},
		{"bad target", FollowKey{Activity: "hiking"}, true},
		{"empty activity", FollowKey{FollowTarget: FollowTarget{Kind: FollowSpot, ID: "spot1"}}, true},
		{"activity with spaces", FollowKey{FollowTarget: FollowTarget{Kind: FollowSpot, ID: "spot1"}, Activity: " hiking "}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.key.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestParseFollowKey(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		key, err := ParseFollowKey("spot=spot1:hiking")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if key.Kind != FollowSpot || key.ID != "spot1" || key.Activity != "hiking" {
			t.Errorf("ParseFollowKey() = %+v", key)
		}
	})
	t.Run("no separator", func(t *testing.T) {
		if _, err := ParseFollowKey("spot=spot1"); err == nil {
			t.Error("expected error")
		}
	})
	t.Run("bad target", func(t *testing.T) {
		if _, err := ParseFollowKey("spot1:hiking"); err == nil {
			t.Error("expected error")
		}
	})
}

func TestFollowValue_AllActivities(t *testing.T) {
	for _, tc := range []struct {
		name     string
		value    FollowValue
		expected bool
	}{
		{"empty", FollowValue{}, true},
		{"all", FollowValue{Activities: []string{All}}, true},
		{"specific", FollowValue{Activities: []string{"hiking"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := tc.value.AllActivities(); actual != tc.expected {
				t.Errorf("AllActivities() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestFollowValue_AllWeekdays(t *testing.T) {
	for _, tc := range []struct {
		name     string
		value    FollowValue
		expected bool
	}{
		{"empty", FollowValue{}, true},
		{"all", FollowValue{Weekdays: []string{All}}, true},
		{"specific", FollowValue{Weekdays: []string{"mo"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := tc.value.AllWeekdays(); actual != tc.expected {
				t.Errorf("AllWeekdays() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestFollowValue_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   FollowValue
		wantErr bool
	}{
		{"valid all", FollowValue{Activities: []string{All}, Weekdays: []string{All}}, false},
		{"valid multiple", FollowValue{Activities: []string{"hiking", "yoga"}, Weekdays: []string{"mo", "tu"}}, false},
		{"no activities", FollowValue{Weekdays: []string{All}}, true},
		{"single non-all activity", FollowValue{Activities: []string{"hiking"}, Weekdays: []string{All}}, true},
		{"empty activity in list", FollowValue{Activities: []string{"hiking", " "}, Weekdays: []string{All}}, true},
		{"activity with spaces in list", FollowValue{Activities: []string{"hiking", " yoga "}, Weekdays: []string{All}}, true},
		{"no weekdays", FollowValue{Activities: []string{All}}, true},
		{"single non-all weekday", FollowValue{Activities: []string{All}, Weekdays: []string{"mo"}}, true},
		{"empty weekday in list", FollowValue{Activities: []string{All}, Weekdays: []string{"mo", " "}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.value.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
