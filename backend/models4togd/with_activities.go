package models4togd

import (
	"fmt"
	"slices"
	"strings"

	"github.com/strongo/validation"
)

type WithActivities struct {
	Activities []string `json:"activities,omitempty" firestore:"activities,omitempty"`
}

func (v WithActivities) Validate() error {
	activityIDs := make([]string, 0, len(v.Activities))
	for i, a := range v.Activities {
		if s := strings.TrimSpace(a); s != a {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("activities[%d]", i),
				"has leading or trailing spaces")
		}
		if slices.Contains(v.Activities[:i], a) || slices.Contains(v.Activities[i+1:], a) {
			return validation.NewErrBadRecordFieldValue("activities", "duplicate value: "+a)
		}
		if activityID := GetActivityID(a); slices.Contains(activityIDs, activityID) {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("activities[%d]", i), "duplicate normalized value: "+activityID)
		} else {
			activityIDs = append(activityIDs, activityID)
		}
	}
	return nil
}
