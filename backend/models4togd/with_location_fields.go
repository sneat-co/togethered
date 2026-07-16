package models4togd

import (
	"strings"

	"github.com/strongo/validation"
)

type WithLocationFields struct {
	Country string `json:"country,omitempty" firestore:"country,omitempty"`
	State   string `json:"state,omitempty" firestore:"state,omitempty"`
	City    string `json:"city,omitempty" firestore:"city,omitempty"`
}

func (v *WithLocationFields) Equal(other *WithLocationFields) bool {
	return v == nil && other == nil ||
		v != nil && other != nil &&
			v.Country == other.Country &&
			v.State == other.State &&
			v.City == other.City
}

func (v *WithLocationFields) String() string {
	var s []string
	if v.City != "" {
		s = append(s, v.City)
	}
	if v.State != "" {
		if len(v.State) == 2 {
			s = append(s, strings.ToUpper(v.State))
		} else {
			s = append(s, v.State)
		}
	}
	if v.Country != "" {
		if len(v.Country) == 2 {
			s = append(s, strings.ToUpper(v.Country))
		} else {
			s = append(s, v.Country)
		}

	}
	return strings.Join(s, ", ")
}

func (v *WithLocationFields) Validate() error {
	if s := strings.TrimSpace(v.Country); s != v.Country {
		return validation.NewErrBadRecordFieldValue("country", "has leading or trailing spaces")
	}
	if s := strings.TrimSpace(v.State); s != v.State {
		return validation.NewErrBadRecordFieldValue("state", "has leading or trailing spaces")
	}
	if s := strings.TrimSpace(v.City); s != v.City {
		return validation.NewErrBadRecordFieldValue("city", "has leading or trailing spaces")
	}
	return nil
}
