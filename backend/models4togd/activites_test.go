package models4togd

import (
	"testing"
)

func TestGetActivityID(t *testing.T) {
	for _, tc := range []struct {
		activity string
		expected string
	}{
		{"hiking", "hiking"},               // fallback: returns normalized input
		{"кайт-сёрфинг", "kitesurfing"},    // switch: kite-surfing group
		{"kite-surfing", "kitesurfing"},    // switch: kite-surfing group
		{"кайтсёрфинг", "kitesurfing"},     // switch: kite-surfing group
		{"кайтсерфинг", "kitesurfing"},     // switch: kite-surfing group
		{"кайт-серфинг", "kitesurfing"},    // switch: kite-surfing group
		{"kite-boarding", "kitesurfing"},   // switch: kite-boarding group
		{"кайтбординг", "kitesurfing"},     // switch: kite-boarding group
		{"кайт-бординг", "kitesurfing"},    // switch: kite-boarding group
		{" Kite-Boarding ", "kitesurfing"}, // trims & lowercases before switch
		{"randomstuff", "randomstuff"},     // fallback: returns normalized input
		{" RandomStuff ", "randomstuff"},   // fallback with normalization
		{"сёрфинг", "surfing"},             // switch: RU surfing
		{"баскетбол", "basketball"},        // switch: RU basketball
		{"футбол", "soccer"},               // switch: RU soccer
	} {
		t.Run(tc.activity, func(t *testing.T) {
			if actual := GetActivityID(tc.activity); actual != tc.expected {
				t.Errorf("GetActivityID(%q) = %q, want %q", tc.activity, actual, tc.expected)
			}
		})
	}
}

func TestNormalizeActivity(t *testing.T) {
	if actual := normalizeActivity(" Hiking "); actual != "hiking" {
		t.Errorf("normalizeActivity(' Hiking ') = %q, want 'hiking'", actual)
	}
}

func TestGetActivityEmoji(t *testing.T) {
	for _, tc := range []struct {
		activity string
		expected string
	}{
		{"surfing", "🏄"},
		{"sailing", "⛵"},
		{"swimming", "🏊"},
		{"kayaking", "🛶"},
		{"cycling", "🚴"},
		{"karting", "🏎️"},
		{"racing", "🏁"},
		{"kitesurfing", "🪁️"},
		{"basketball", "🏀"},
		{"hiking", "🥾"},
		{"soccer", "⚽"},
		{"volleyball", "🏐"},
		{"american-football", "🏈"},
		{"rugby", "🏉"},
		{"running", "🏃"},
		{"triathlon", "🏊‍♂️🏃️🚴"},
		{"hockey", "🏒🏑"},
		{"ice hockey", "🏒"},
		{"field hockey", "🏑"},
		{"hurling", "🏑🇮🇪"},
		{"dancing", "💃🕺"},
		{"karaoke", "🎤"},
		{"music", "🎶"},
		{"studying", "📚"},
		{"reading", "📖"},
		{"flying", "✈️"},
		{"skydiving", "🪂"},
		{"diving", "🤿"},
		{"yoga", "🧘‍♂️"},
		{"weightlifting", "🏋️‍♀️"},
		{"gymnastics", "🤸‍♀️"},
		{"climbing", "🧗‍"},
		{"boxing", "🥊"},
		{"wrestling", "🤼"},
		{"skiing", "🎿"},
		{"snowboarding", "🏂"},
		{"ice skating", "⛸️"},
		{"sledding", "🛷"},
		{"tennis", "🎾"},
		{"ping-pong", "🏓"},
		{"golf", "⛳"},
		{"cricket", "🏏"},
		{"baseball", "⚾"},
		{"skateboarding", "🛹"},
		{"scooter", "🛴"},
		{"judo", "🥋"},
		{"karate", "🥋"},
		{"taekwondo", "🥋"},
		{"fencing", "🤺"},
		{"archery", "🏹"},
		{"darts", "🎯"},
		{"bowling", "🎳"},
		{"billiards", "🎱"},
		{"chess", "♟️"},
		{"board-games", "🎲"},
		{"cards", "🃏"},
		{"gambling", "🎰"},
		{"drinking", "🍺"},
		{"fishing", "🎣"},
		{"meditation", "🧘"},
		{"photography", "📸"},
		{"painting", "🎨"},
		{"camping", "⛺"},
		{"sewing", "🧵"},
		{"knitting", "🧶"},
		{"diy", "✂️"},
		{"video games", "🎮"},
		{"puzzles", "🧩"},
		{"bingo", "🎱"},
		{"drama", "🎭"},
		{"tv", "📺"},
		{"unknown-activity", ""},
	} {
		t.Run(tc.activity, func(t *testing.T) {
			if actual := GetActivityEmoji(tc.activity); actual != tc.expected {
				t.Errorf("GetActivityEmoji(%q) = %q, want %q", tc.activity, actual, tc.expected)
			}
		})
	}
}

func TestGetTimeHourEmoji(t *testing.T) {
	for _, tc := range []struct {
		time     string
		expected string
	}{
		{"00:00", "🕛"},
		{"12:30", "🕛"},
		{"01:00", "🕐"},
		{"13:00", "🕐"},
		{"02:00", "🕑"},
		{"03:00", "🕒"},
		{"04:00", "🕓"},
		{"05:00", "🕔"},
		{"06:00", "🕕"},
		{"07:00", "🕖"},
		{"08:00", "🕗"},
		{"09:00", "🕘"},
		{"10:00", "🕙"},
		{"11:00", "🕚"},
		{"14:00", "🕑"},
		{"15:00", "🕒"},
		{"16:00", "🕓"},
		{"17:00", "🕔"},
		{"18:00", "🕕"},
		{"19:00", "🕖"},
		{"20:00", "🕗"},
		{"21:00", "🕘"},
		{"22:00", "🕙"},
		{"23:00", "🕚"},
		{"99:00", ""},
	} {
		t.Run(tc.time, func(t *testing.T) {
			if actual := GetTimeHourEmoji(tc.time); actual != tc.expected {
				t.Errorf("GetTimeHourEmoji(%q) = %q, want %q", tc.time, actual, tc.expected)
			}
		})
	}
}

func TestGetTimeWithEmoji(t *testing.T) {
	if actual := GetTimeWithEmoji("13:00"); actual != "🕐 13:00" {
		t.Errorf("GetTimeWithEmoji('13:00') = %q", actual)
	}
	if actual := GetTimeWithEmoji("99:00"); actual != "99:00" {
		t.Errorf("GetTimeWithEmoji('99:00') = %q", actual)
	}
}
