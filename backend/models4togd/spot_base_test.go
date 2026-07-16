package models4togd

import (
	"testing"
)

func TestEmojiForVenueFromTitle(t *testing.T) {
	testCases := []struct {
		name     string
		title    string
		expected string
	}{
		{"Beach", "Sandy Beach", "🏖️"},
		{"Park", "Central Park", "🏞️"},
		{"Bar", "Local Pub", "🍺"},
		{"Cafe", "Coffee Shop", "☕"},
		{"Restaurant", "Italian Restaurant", "🍽️"},
		{"Club", "Night Club", "🎶"},
		{"Cinema", "Movie Theater", "🎬"},
		{"Museum", "Art Museum", "🏛️"},
		{"Gallery", "Photo Gallery", "🖼️"},
		{"Zoo", "City Zoo", "🦁"},
		{"Aquarium", "Marine Aquarium", "🐠"},
		{"Mall", "Shopping Center", "🛍️"},
		{"Stadium", "Sports Arena", "🏟️"},
		{"Gym", "Fitness Center", "🏋️"},
		{"Playground", "Kids Playground", "🛝"},
		{"Library", "City Library", "📚"},
		{"Church", "Catholic Church", "⛪"},
		{"School", "High School", "🏫"},
		{"Parking", "Car Parking", "🅿️"},
		{"Campground", "Camping Site", "🏕️"},
		{"Mountain", "Mountain Peak", "🏔️"},
		{"Lake", "Lake View", "🏞️"},
		{"Forest", "Pine Forest", "🌲"},
		{"Garden", "Botanical Garden", "🌸"},
		{"River", "River Walk", "🌊"},
		{"Airport", "International Airport", "✈️"},
		{"Train Station", "Central Railway Station", "🚉"},
		{"Bus", "Bus Terminal", "🚌"},
		{"Hotel", "Grand Hotel", "🏨"},
		{"Hospital", "Medical Center", "🏥"},
		{"Bakery", "French Bakery", "🥐"},
		{"Supermarket", "Grocery Store", "🛒"},
		{"Pharmacy", "Drugstore", "💊"},
		{"Waterfall", "Beautiful Waterfall", "💦"},
		{"Resort", "Vacation Resort", "🏝️"},
		{"Amusement Park", "Amusement Park", "🎡"},
		{"Spa", "Wellness Center", "💆"},
		{"Vineyard", "Wine Tasting Vineyard", "🍇"},
		{"Farm", "Animal Farm", "🚜"},
		{"Castle", "Medieval Castle", "🏰"},
		{"Lighthouse", "Coastal Lighthouse", "🗼"},

		// Test with non-matching title
		{"No Match", "Random Location", ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := emojiForVenueFromTitle(tc.title)
			if result != tc.expected {
				t.Errorf("emojiForVenueFromTitle(%q) = %q, want %q", tc.title, result, tc.expected)
			}
		})
	}
}

func TestGetEmoji(t *testing.T) {
	testCases := []struct {
		name       string
		emoji      string
		title      string
		activities []string
		expected   string
	}{
		{"With Emoji", "🌟", "Test", nil, "🌟"},
		{"With Activity", "", "Test", []string{"hiking"}, "🥾"},
		{"With Venue Title", "", "Airport", nil, "✈️"},
		{"With Multiple Activities", "", "Test", []string{"swimming", "hiking"}, "🏊"},
		{"No Match", "", "Random", nil, ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := getEmoji(tc.emoji, tc.title, tc.activities)
			if result != tc.expected {
				t.Errorf("getEmoji(%q, %q, %v) = %q, want %q", tc.emoji, tc.title, tc.activities, result, tc.expected)
			}
		})
	}
}
