package models4togd

import (
	"errors"
	"fmt"
	"strings"

	"github.com/strongo/validation"
)

//const FollowsCollection = "follows"

const FollowTargetKindIDSeparator = "="
const FollowTargetActivitySeparator = ":"

type FollowTarget struct {
	Kind FollowKind `json:"kind" firestore:"kind"`
	ID   string     `json:"id" firestore:"id"`
}

func NewFollowTarget(kind FollowKind, id string) FollowTarget {
	return FollowTarget{Kind: kind, ID: id}
}

func (v FollowTarget) String() string {
	return string(v.Kind) + FollowTargetKindIDSeparator + v.ID
}

func (v FollowTarget) Validate() error {
	if s := strings.TrimSpace(v.ID); s == "" {
		return validation.NewErrRecordIsMissingRequiredField("id")
	} else if s != v.ID {
		return validation.NewErrBadRecordFieldValue("id", "has leading or trailing spaces")
	}
	if s := strings.TrimSpace(string(v.Kind)); s == "" {
		return validation.NewErrRecordIsMissingRequiredField("target")
	} else if s != string(v.Kind) {
		return validation.NewErrBadRecordFieldValue("kind", "has leading or trailing spaces")
	}
	return nil
}

func ParseFollowTarget(s string) (target FollowTarget, err error) {
	ss := strings.Split(s, FollowTargetKindIDSeparator)
	if len(ss) != 2 {
		err = errors.New("follow target string expected to have single separator: " + FollowTargetKindIDSeparator)
		return
	}
	target.Kind = FollowKind(ss[0])
	target.ID = ss[1]
	return target, target.Validate()
}

type FollowKey struct {
	FollowTarget
	Activity string `json:"activity" firestore:"activity"`
}

func (v FollowKey) String() string {
	return v.FollowTarget.String()
}

func (v FollowKey) Validate() error {
	if err := v.FollowTarget.Validate(); err != nil {
		return err
	}
	if s := strings.TrimSpace(v.Activity); s == "" {
		return validation.NewErrRecordIsMissingRequiredField("activity")
	} else if s != v.Activity {
		return validation.NewErrBadRecordFieldValue("activity", "has leading or trailing spaces")
	}
	return nil
}

func ParseFollowKey(s string) (key FollowKey, err error) {
	ss := strings.Split(s, FollowTargetActivitySeparator)
	if len(ss) != 2 {
		err = fmt.Errorf("follow key string expected to have single separator: %s", FollowTargetActivitySeparator)
		return
	}
	if key.FollowTarget, err = ParseFollowTarget(ss[0]); err != nil {
		return
	}
	key.Activity = ss[1]
	return
}

// Deprecated
type FollowValue struct {
	// If no values follow all activities
	Activities []string `json:"activities,omitempty" firestore:"activities,omitempty"`

	// If no values follow all weekdays
	Weekdays []string `json:"weekdays,omitempty" firestore:"weekdays,omitempty"`

	//Country  string   `json:"country,omitempty" firestore:"country,omitempty"`
	//State    string   `json:"state,omitempty" firestore:"state,omitempty"`
	//City     string   `json:"city,omitempty" firestore:"city,omitempty"`
}

func (v FollowValue) AllActivities() bool {
	count := len(v.Activities)
	return count == 0 || count == 1 && v.Activities[0] == All
}

func (v FollowValue) AllWeekdays() bool {
	count := len(v.Weekdays)
	return count == 0 || count == 1 && v.Weekdays[0] == All
}

func (v FollowValue) Validate() error {
	validateValue := func(value, field string) error {
		if s := strings.TrimSpace(value); s == "" {
			return validation.NewErrRecordIsMissingRequiredField(field)
		} else if s != value {
			return validation.NewErrBadRecordFieldValue(field,
				fmt.Sprintf("leading or trainling spaces: '%s'", value))
		}
		return nil
	}
	switch len(v.Activities) {
	case 0:
		return validation.NewErrRequestIsMissingRequiredField("activities")
	case 1:
		if v.Activities[0] != All {
			return validation.NewErrBadRecordFieldValue("activities[0]",
				fmt.Sprintf("should be '%s', got '%s'", All, v.Activities[0]))
		}
	default:
		for i, activity := range v.Activities {
			if err := validateValue(activity, fmt.Sprintf("activities[%d]", i)); err != nil {
				return err
			}
		}
	}
	switch len(v.Weekdays) {
	case 0:
		return validation.NewErrRequestIsMissingRequiredField("weekdays")
	case 1:
		if v.Weekdays[0] != All {
			return validation.NewErrBadRecordFieldValue("weekdays[0]",
				fmt.Sprintf("should be '%s', got '%s'", All, v.Weekdays[0]))
		}
	default:
		for i, wd := range v.Weekdays {
			if err := validateValue(wd, fmt.Sprintf("weekdays[%d]", i)); err != nil {
				return err
			}
		}
	}
	return nil
}
