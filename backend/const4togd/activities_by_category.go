package const4togd

import "strings"

func DetectActivityCategory(spotTitle string) ActivitiesCategory {
	spotTitle = strings.ToLower(spotTitle)
	if strings.Contains(spotTitle, "beach") {
		return ActivitiesCategoryBeach
	}
	return ""
}

func GetActivitiesByCategory(category ActivitiesCategory) (activities []string) {
	switch category {
	case ActivitiesCategoryBeach:
		return beachActivities
	case ActivitiesCategoryPark:
		return parkActivities
	case ActivitiesCategoryOutdoor:
		return outdoorActivities
	case ActivitiesCategoryIndoorSports:
		return indoorSportActivities
	case ActivitiesCategorySocial:
		return socialActivities
	}
	return
}

var beachActivities = []string{
	"swimming",
	"snorkeling",
	"surfing",
	"kitesurfing",
	"windsurfing",
}

var parkActivities = []string{
	"basketball",
	"mini-football",
	"ping-pong",
	"running",
	"soccer",
	"volleyball",
}

var outdoorActivities = []string{
	"climbing",
	"hiking",
	"playing",
	"running",
	"swimming",
	"walking",
}

var indoorSportActivities = []string{
	"basketball",
	"climbing",
	"gym",
	"mini-football",
	"ping-pong",
	"playing",
	"volleyball",
}

var socialActivities = []string{
	"bingo",
	"board-games",
	"playing",
	"reading",
	"debating",
	"drinking",
}
