package models4togd

import (
	"strings"
)

// GetActivityID normalizes a user-entered activity name to a canonical
// activity ID. Localized activity titles are resolved to codes host-side
// (sneat-translations) before reaching this module; here we only apply the
// built-in normalization fallbacks.
func GetActivityID(activity string) string {
	activity = strings.TrimSpace(activity)
	activity = strings.ToLower(activity)
	switch activity {
	case "kite-surfing", "кайтсёрфинг", "кайт-сёрфинг", "кайтсерфинг", "кайт-серфинг":
		return "kitesurfing"
	case "kite-boarding", "кайтбординг", "кайт-бординг":
		return "kitesurfing"
	case "сёрфинг":
		return "surfing"
	case "баскетбол":
		return "basketball"
	case "футбол":
		return "soccer"
	}
	return activity
}

func normalizeActivity(activity string) string {
	return strings.ToLower(strings.TrimSpace(activity))
}

func GetActivityEmoji(activity string) string {
	switch activity {
	case "surf", "surfing":
		return "🏄"
	case "sail", "sailing", "windsurf", "windsurfing":
		return "⛵"
	case "swim", "swimming", "bathing", "sea bathing":
		return "🏊"
	case "canoe", "canoeing", "kayak", "kayaking":
		return "🛶"
	case "cycling", "cycle", "bike", "biking":
		return "🚴"
	case "karting":
		return "🏎️"
	case "racing", "race":
		return "🏁"
	case "kitesurfing", "kite-surfing", "kite", "kiting":
		return "🪁️"
	case "basketball":
		return "🏀"
	case "hiking":
		return "🥾"
	case "soccer":
		return "⚽"
	case "volleyball":
		return "🏐"
	case "american-football":
		return "🏈"
	case "rugby":
		return "🏉"
	case "run", "running", "marathon":
		return "🏃"
	case "triathlon":
		return "🏊‍♂️🏃️🚴"
	case "hockey":
		return "🏒🏑"
	case "ice hockey":
		return "🏒"
	case "field hockey":
		return "🏑"
	case "hurling":
		return "🏑🇮🇪"
	case "dance", "dancing", "salsa", "bachata", "ballroom":
		return "💃🕺"
	case "karaoke", "singing":
		return "🎤"
	case "choir", "music":
		return "🎶"
	case "study", "studying":
		return "📚"
	case "reading":
		return "📖"
	case "fly", "flying":
		return "✈️"
	case "skydiving", "parachute", "parachuting", "paragliding", "parasailing":
		return "🪂"
	case "snorkeling", "diving":
		return "🤿"
	case "yoga":
		return "🧘‍♂️"
	case "weightlifting", "powerlifting":
		return "🏋️‍♀️"
	case "gymnastics":
		return "🤸‍♀️"
	case "climbing":
		return "🧗‍"
	case "box", "boxing":
		return "🥊"
	case "wrestling":
		return "🤼"
	case "skiing":
		return "🎿"
	case "snowboarding":
		return "🏂"
	case "ice skating":
		return "⛸️"
	case "sledding":
		return "🛷"
	case "tennis":
		return "🎾"
	case "ping-pong", "table-tennis":
		return "🏓"
	case "golf":
		return "⛳"
	case "cricket":
		return "🏏"
	case "baseball":
		return "⚾"
	case "skateboarding":
		return "🛹"
	case "scooter":
		return "🛴"
	case "judo":
		return "🥋"
	case "karate":
		return "🥋"
	case "taekwondo":
		return "🥋"
	case "fencing":
		return "🤺"
	case "archery":
		return "🏹"
	case "darts":
		return "🎯"
	case "bowling":
		return "🎳"
	case "pool", "billiard", "billiards", "snooker":
		return "🎱"
	case "chess":
		return "♟️"
	case "board-games":
		return "🎲"
	case "cards":
		return "🃏"
	case "gambling":
		return "🎰"
	case "drinking":
		return "🍺"
	case "fishing":
		return "🎣"
	case "meditation":
		return "🧘"
	case "photography":
		return "📸"
	case "painting", "drawing", "art":
		return "🎨"
	case "camping":
		return "⛺"
	case "sewing":
		return "🧵"
	case "knitting":
		return "🧶"
	case "diy":
		return "✂️"
	case "video games":
		return "🎮"
	case "puzzles", "puzzling":
		return "🧩"
	case "bingo":
		return "🎱"
	case "drama", "theatre":
		return "🎭"
	case "tv":
		return "📺"
	}
	return ""
}

func GetTimeHourEmoji(s string) string {
	hour := s[:2]
	switch hour {
	case "00", "12":
		return "🕛"
	case "01", "13":
		return "🕐"
	case "02", "14":
		return "🕑"
	case "03", "15":
		return "🕒"
	case "04", "16":
		return "🕓"
	case "05", "17":
		return "🕔"
	case "06", "18":
		return "🕕"
	case "07", "19":
		return "🕖"
	case "08", "20":
		return "🕗"
	case "09", "21":
		return "🕘"
	case "10", "22":
		return "🕙"
	case "11", "23":
		return "🕚"
	default:
		return ""
	}
}

func GetTimeWithEmoji(time string) string {
	if emoji := GetTimeHourEmoji(time); emoji != "" {
		return emoji + " " + time
	}
	return time
}
