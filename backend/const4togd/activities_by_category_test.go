package const4togd

import (
	"testing"
)

func TestDetectActivityCategory(t *testing.T) {
	tests := []struct {
		input    string
		expected ActivitiesCategory
	}{
		{"Bondi Beach", ActivitiesCategoryBeach},
		{"beach front", ActivitiesCategoryBeach},
		{"BEACH CLUB", ActivitiesCategoryBeach},
		{"City Park", ""},
		{"", ""},
		{"Indoor Sports Hall", ""},
	}
	for _, tc := range tests {
		got := DetectActivityCategory(tc.input)
		if got != tc.expected {
			t.Errorf("DetectActivityCategory(%q) = %q, want %q", tc.input, got, tc.expected)
		}
	}
}

func TestGetActivitiesByCategory(t *testing.T) {
	tests := []struct {
		category ActivitiesCategory
		wantAny  bool
	}{
		{ActivitiesCategoryBeach, true},
		{ActivitiesCategoryPark, true},
		{ActivitiesCategoryOutdoor, true},
		{ActivitiesCategoryIndoorSports, true},
		{ActivitiesCategorySocial, true},
		{"unknown", false},
		{"", false},
	}
	for _, tc := range tests {
		got := GetActivitiesByCategory(tc.category)
		if tc.wantAny && len(got) == 0 {
			t.Errorf("GetActivitiesByCategory(%q) returned empty slice, expected non-empty", tc.category)
		}
		if !tc.wantAny && len(got) != 0 {
			t.Errorf("GetActivitiesByCategory(%q) returned %v, expected empty", tc.category, got)
		}
	}
}
