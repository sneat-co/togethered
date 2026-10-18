package models4togd

import (
	"testing"
)

func TestUserTogetheredDbo_Validate(t *testing.T) {
	validSpot := &SpotBrief{SpotBase: SpotBase{Title: "Some spot"}}
	for _, tc := range []struct {
		name    string
		dbo     UserTogetheredDbo
		wantErr bool
	}{
		{"valid", UserTogetheredDbo{Spots: map[string]*SpotBrief{"spot1": validSpot}}, false},
		{"nil spot brief", UserTogetheredDbo{Spots: map[string]*SpotBrief{"spot1": nil}}, false},
		{"empty spot id", UserTogetheredDbo{Spots: map[string]*SpotBrief{"": validSpot}}, true},
		{"invalid spot", UserTogetheredDbo{Spots: map[string]*SpotBrief{"spot1": {}}}, true},
		{"bad activities", UserTogetheredDbo{WithActivities: WithActivities{Activities: []string{" hiking "}}}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.dbo.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestNewUserTogetheredKey(t *testing.T) {
	key := NewUserTogetheredKey("user1")
	if key.Collection() != "ext" {
		t.Errorf("collection = %q, want 'ext'", key.Collection())
	}
	if key.Parent() == nil {
		t.Error("expected parent key")
	}
}

func TestNewUserTogetheredEntry(t *testing.T) {
	entry := NewUserTogetheredEntry("user1")
	if entry.ID != "user1" {
		t.Errorf("entry.ID = %q, want 'user1'", entry.ID)
	}
	if entry.Data == nil {
		t.Error("expected non-nil data")
	}
}

func TestNewUserTogetheredWithoutData(t *testing.T) {
	entry := NewUserTogetheredWithoutData("user1")
	if entry.ID != "user1" {
		t.Errorf("entry.ID = %q, want 'user1'", entry.ID)
	}
	if entry.Record == nil {
		t.Error("expected non-nil record")
	}
}

func TestWithActivities_Validate(t *testing.T) {
	for _, tc := range []struct {
		name       string
		activities []string
		wantErr    bool
	}{
		{"valid", []string{"hiking", "yoga"}, false},
		{"empty", nil, false},
		{"leading spaces", []string{" hiking"}, true},
		{"duplicate", []string{"hiking", "hiking"}, true},
		{"duplicate normalized", []string{"футбол", "soccer"}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := WithActivities{Activities: tc.activities}
			if err := v.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestWithLocationFields_Equal(t *testing.T) {
	for _, tc := range []struct {
		name     string
		a, b     *WithLocationFields
		expected bool
	}{
		{"both nil", nil, nil, true},
		{"nil vs non-nil", nil, &WithLocationFields{}, false},
		{"equal", &WithLocationFields{Country: "IE", City: "Dublin"}, &WithLocationFields{Country: "IE", City: "Dublin"}, true},
		{"different", &WithLocationFields{Country: "IE"}, &WithLocationFields{Country: "GB"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := tc.a.Equal(tc.b); actual != tc.expected {
				t.Errorf("Equal() = %v, want %v", actual, tc.expected)
			}
		})
	}
}

func TestWithLocationFields_String(t *testing.T) {
	for _, tc := range []struct {
		name     string
		fields   WithLocationFields
		expected string
	}{
		{"empty", WithLocationFields{}, ""},
		{"all short codes", WithLocationFields{Country: "ie", State: "co", City: "Dublin"}, "Dublin, CO, IE"},
		{"long names", WithLocationFields{Country: "Ireland", State: "Leinster", City: "Dublin"}, "Dublin, Leinster, Ireland"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if actual := tc.fields.String(); actual != tc.expected {
				t.Errorf("String() = %q, want %q", actual, tc.expected)
			}
		})
	}
}

func TestWithLocationFields_Validate(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fields  WithLocationFields
		wantErr bool
	}{
		{"valid", WithLocationFields{Country: "IE", State: "Leinster", City: "Dublin"}, false},
		{"empty", WithLocationFields{}, false},
		{"country with spaces", WithLocationFields{Country: " IE "}, true},
		{"state with spaces", WithLocationFields{State: " Leinster "}, true},
		{"city with spaces", WithLocationFields{City: " Dublin "}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.fields.Validate(); (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
