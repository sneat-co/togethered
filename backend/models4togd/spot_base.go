package models4togd

import (
	"strings"

	"github.com/strongo/validation"
)

// SpotBase is a base struct for SpotBrief and SpotDbo.
// It's necessary as SpotBrief.IsFavorite is not supposed to be in SpotDbo.
type SpotBase struct {
	Title string `json:"title" firestore:"title"`
	Emoji string `json:"emoji,omitempty" firestore:"emoji,omitempty"`
	WithLocationFields
	WithActivities
}

// GetEmoji returns assigned emoji or activity emoji
func (v *SpotBase) GetEmoji() string {
	return getEmoji(v.Emoji, v.Title, v.Activities)
}

func getEmoji(emoji, title string, activities []string) string {
	if emoji != "" {
		return emoji
	}
	if len(activities) == 1 {
		if emoji = GetActivityEmoji(activities[0]); emoji != "" {
			return emoji
		}
	}

	if emoji = emojiForVenueFromTitle(title); emoji != "" {
		return emoji
	}

	for _, a := range activities {
		if emoji = GetActivityEmoji(a); emoji != "" {
			return emoji
		}
	}
	return ""
}

func emojiForVenueFromTitle(title string) string {
	title = strings.ToLower(title)

	switch {
	case containsAny(title, "beach", "пляж", "plage", "strand", "playa", "spiaggia", "praia", "plaża", "пляж", "ساحل", "sohil"):
		return "🏖️"
	case containsAny(title, "parking", "парковка", "parking", "aparcamiento", "parcheggio", "estacionamento", "паркінг", "پارکینگ", "avtoturargoh"):
		return "🅿️"
	case containsAny(title, "amusement", "theme park", "парк развлечений", "parc d'attractions", "vergnügungspark", "parque de atracciones", "parco divertimenti", "park rozrywki", "парк розваг", "پارک تفریحی", "attraksion parki"):
		return "🎡"
	case containsAny(title, "park", "парк", "parc", "park", "parque", "parco", "پارک", "bog‘", "сад", "ogród", "садок"):
		return "🏞️"
	case containsAny(title, "bar", "pub", "бар", "bar", "cervecería", "biergarten", "birreria", "бар", "بار", "bar"):
		return "🍺"
	case containsAny(title, "cafe", "coffee", "кафе", "café", "kaffee", "cafetería", "caffè", "kawiarnia", "кава", "قهوه", "qahva"):
		return "☕"
	case containsAny(title, "restaurant", "ресторан", "restaurant", "restaurant", "restaurante", "ristorante", "restauracja", "ресторан", "رستوران", "restoran"):
		return "🍽️"
	case containsAny(title, "club", "клуб", "club", "club", "klub", "klub", "клуб", "کلوب", "klub"):
		return "🎶"
	case containsAny(title, "cinema", "movie", "theater", "кино", "cinéma", "kino", "cine", "cinema", "kino", "кіно", "سینما", "kino"):
		return "🎬"
	case containsAny(title, "museum", "музей", "musée", "museum", "museo", "музей", "музей", "موزه", "muzey"):
		return "🏛️"
	case containsAny(title, "gallery", "галерея", "galerie", "galería", "galleria", "galeria", "галерея", "галерея", "نگارخانه", "galereya"):
		return "🖼️"
	case containsAny(title, "zoo", "зоопарк", "zoo", "zoológico", "zoologischer", "zoológico", "zoo", "ogród zoologiczny", "зоопарк"):
		return "🦁"
	case containsAny(title, "aquarium", "аквариум", "aquarium", "acuario", "acquario", "akwarium", "акваріум", "آکواریوم", "akvarium"):
		return "🐠"
	case containsAny(title, "mall", "shopping", "торговый", "centre commercial", "einkaufszentrum", "centro comercial", "centro commerciale", "centrum handlowe", "торговий", "مرکز خرید", "savdo markazi"):
		return "🛍️"
	case containsAny(title, "stadium", "arena", "стадион", "stade", "stadion", "estadio", "stadio", "stadion", "стадіон", "ورزشگاه", "stadion"):
		return "🏟️"
	case containsAny(title, "gym", "fitness", "тренажерный", "salle de sport", "fitnessstudio", "gimnasio", "palestra", "siłownia", "спортзал", "باشگاه", "sport zali"):
		return "🏋️"
	case containsAny(title, "playground", "игровая", "aire de jeux", "spielplatz", "área de juegos", "parco giochi", "plac zabaw", "дитячий майданчик", "زمین بازی", "bolalar maydonchasi"):
		return "🛝"
	case containsAny(title, "library", "библиотека", "bibliothèque", "bibliothek", "biblioteca", "biblioteka", "бібліотека", "کتابخانه", "kutubxona"):
		return "📚"
	case containsAny(title, "church", "mosque", "temple", "церковь", "église", "kirche", "iglesia", "chiesa", "kościół", "церква", "مسجد", "masjid"):
		return "⛪"
	case containsAny(title, "school", "college", "university", "школа", "école", "schule", "escuela", "scuola", "szkoła", "школа", "مدرسه", "maktab"):
		return "🏫"
	case containsAny(title, "parking", "парковка", "parking", "aparcamiento", "parcheggio", "estacionamento", "паркінг", "پارکینگ", "avtoturargoh"):
		return "🅿️"
	case containsAny(title, "campground", "camping", "кемпинг", "camping", "zeltplatz", "campamento", "campeggio", "pole namiotowe", "кемпінг", "کمپینگ", "lager joyi"):
		return "🏕️"
	case containsAny(title, "mountain", "hill", "гора", "montagne", "berg", "montaña", "montagna", "góra", "гора", "کوه", "tog‘"):
		return "🏔️"
	case containsAny(title, "lake", "озеро", "lac", "see", "lago", "jezioro", "озеро", "دریاچه", "ko‘l"):
		return "🏞️"
	case containsAny(title, "forest", "лес", "forêt", "wald", "bosque", "foresta", "las", "ліс", "جنگل", "o‘rmon"):
		return "🌲"
	case containsAny(title, "garden", "сад", "jardin", "garten", "jardín", "giardino", "ogród", "садок", "باغ", "bog‘"):
		return "🌸"
	case containsAny(title, "river", "река", "rivière", "fluss", "río", "fiume", "rzeka", "річка", "رود", "daryo"):
		return "🌊"
	case containsAny(title, "airport", "airfield", "аэропорт", "aéroport", "flughafen", "aeropuerto", "aeroporto", "lotnisko", "аеропорт", "فرودگاه", "aeroport"):
		return "✈️"
	case containsAny(title, "train", "railway", "station", "вокзал", "gare", "bahnhof", "estación", "stazione", "dworzec", "вокзал", "ایستگاه", "stantsiya"):
		return "🚉"
	case containsAny(title, "bus", "автобус", "autobus", "bus", "autobús", "autobus", "autobus", "автобус", "اتوبوس", "avtobus"):
		return "🚌"
	case containsAny(title, "hotel", "hostel", "motel", "отель", "hôtel", "hotel", "hotel", "albergo", "hotel", "готель", "هتل", "mehmonxona"):
		return "🏨"
	case containsAny(title, "hospital", "clinic", "medical", "больница", "hôpital", "krankenhaus", "hospital", "ospedale", "szpital", "лікарня", "بیمارستان", "kasalxona"):
		return "🏥"
	case containsAny(title, "bakery", "пекарня", "boulangerie", "bäckerei", "panadería", "panetteria", "piekarnia", "пекарня", "نانوایی", "nonvoyxona"):
		return "🥐"
	case containsAny(title, "supermarket", "grocery", "супермаркет", "supermarché", "supermarkt", "supermercado", "supermercato", "supermarket", "супермаркет", "سوپرمارکت", "supermarket"):
		return "🛒"
	case containsAny(title, "pharmacy", "drugstore", "аптека", "pharmacie", "apotheke", "farmacia", "farmacia", "apteka", "аптека", "داروخانه", "dorixona"):
		return "💊"
	case containsAny(title, "waterfall", "водопад", "cascade", "wasserfall", "cascada", "cascata", "wodospad", "водоспад", "آبشار", "sharshara"):
		return "💦"
	case containsAny(title, "resort", "курорт", "station", "resort", "resort", "resort", "kurort", "курорт", "تفرجگاه", "kurort"):
		return "🏝️"
	case containsAny(title, "amusement", "theme park", "парк развлечений", "parc d'attractions", "vergnügungspark", "parque de atracciones", "parco divertimenti", "park rozrywki", "парк розваг", "پارک تفریحی", "attraksion parki"):
		return "🎡"
	case containsAny(title, "spa", "wellness", "спа", "spa", "spa", "spa", "spa", "spa", "спа", "اسپا", "spa"):
		return "💆"
	case containsAny(title, "vineyard", "winery", "виноградник", "vignoble", "weingut", "viñedo", "vigneto", "winnica", "виноградник", "تاکستان", "uzumzor"):
		return "🍇"
	case containsAny(title, "farm", "ферма", "ferme", "bauernhof", "granja", "fattoria", "gospodarstwo", "ферма", "مزرعه", "ferma"):
		return "🚜"
	case containsAny(title, "castle", "palace", "замок", "château", "schloss", "castillo", "castello", "zamek", "замок", "قلعه", "qasr"):
		return "🏰"
	case containsAny(title, "lighthouse", "маяк", "phare", "leuchtturm", "faro", "faro", "latarnia morska", "маяк", "فانوس دریایی", "mayoq"):
		return "🗼"
	}

	return ""
}

// helper: check if title contains any of the listed words
func containsAny(text string, keywords ...string) bool {
	for _, word := range keywords {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func (v *SpotBase) Validate() error {
	if s := strings.TrimSpace(v.Title); s == "" {
		return validation.NewErrRecordIsMissingRequiredField("title")
	} else if s != v.Title {
		return validation.NewErrBadRecordFieldValue("title", "has leading or trailing spaces")
	}
	if err := v.WithLocationFields.Validate(); err != nil {
		return err
	}
	if err := v.WithActivities.Validate(); err != nil {
		return err
	}
	return nil
}

func (v *SpotBase) CloneBase() SpotBase {
	spotBase := SpotBase{
		Title:              v.Title,
		WithLocationFields: v.WithLocationFields,
		WithActivities: WithActivities{
			Activities: make([]string, len(v.Activities)),
		},
	}
	copy(spotBase.Activities, v.Activities)
	return spotBase
}

func (v *SpotBase) Equal(other SpotBase) bool {
	if v.Title != other.Title || v.WithLocationFields != other.WithLocationFields || len(v.Activities) != len(other.Activities) {
		return false
	}
	for i := range v.Activities {
		if v.Activities[i] != other.Activities[i] {
			return false
		}
	}
	return true
}
