package delayed4togd

import "github.com/sneat-co/togethered/backend/models4togd"

// ChangedFields describes what changed between two intents.
type ChangedFields struct {
	LikelihoodRaised  bool
	DateChanged       bool
	ArrivalChanged    bool
	ActivitiesChanged bool
	SpotChanged       bool
	// Visibility change is NOT material for re-notification (scenario-catalogue §3.1)
}

// IsMaterialChange returns true if the change warrants re-notification per SYS-NTF-030.
func IsMaterialChange(old, new models4togd.IntentBase, oldDate, newDate string, oldSpotID, newSpotID string) (ChangedFields, bool) {
	var cf ChangedFields
	// Likelihood raised = higher ordinal
	if LikelihoodOrdinal(new.Likelihood) > LikelihoodOrdinal(old.Likelihood) {
		cf.LikelihoodRaised = true
	}
	if oldDate != newDate {
		cf.DateChanged = true
	}
	if old.TimeArrival != new.TimeArrival {
		cf.ArrivalChanged = true
	}
	if !activitiesEqual(old.Activities, new.Activities) {
		cf.ActivitiesChanged = true
	}
	if oldSpotID != newSpotID {
		cf.SpotChanged = true
	}
	material := cf.LikelihoodRaised || cf.DateChanged || cf.ArrivalChanged || cf.ActivitiesChanged || cf.SpotChanged
	return cf, material
}

// LikelihoodOrdinal maps a Likelihood string to an integer ordinal for comparison.
func LikelihoodOrdinal(l models4togd.Likelihood) int {
	switch l {
	case models4togd.LikelihoodNo:
		return 0
	case models4togd.LikelihoodUnlikely:
		return 1
	case models4togd.LikelihoodMaybe:
		return 2
	case models4togd.LikelihoodLikely:
		return 3
	case models4togd.LikelihoodYes:
		return 4
	default:
		return -1
	}
}

func activitiesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
