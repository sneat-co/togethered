package models4togd

import (
	"fmt"
	"strings"
	"time"

	"github.com/dal-go/dalgo/update"
	"github.com/strongo/validation"
)

// Timezone is an IANA timezone reference stored on spot records.
// It is an extension-owned copy of the small platform type so this module
// stays dalgo-only (extension-backend-architecture.md decision ladder).
type Timezone struct { // https://www.iana.org/time-zones
	Iana          string `json:"iana,omitempty" firestore:"iana,omitempty"`
	OffsetMinutes int    `json:"offsetMinutes,omitempty" firestore:"offsetMinutes,omitempty"`
}

// Validate validates a Timezone value.
func (v *Timezone) Validate() error {
	if v == nil {
		return nil
	}
	if v.Iana == "" {
		return validation.NewErrRecordIsMissingRequiredField("iana")
	}
	if !strings.Contains(v.Iana, "/") {
		switch v.Iana {
		case "UTC", "GMT": // OK
		default:
			return validation.NewErrBadRecordFieldValue("iana", "should be UTC or GMT or have / separator")
		}
	} else if slashes := strings.Count(v.Iana, "/"); slashes > 1 {
		return validation.NewErrBadRecordFieldValue("iana", fmt.Sprintf("should be at most 1 '/' separator, got %d", slashes))
	}
	if v.OffsetMinutes%15 != 0 {
		return validation.NewErrBadRecordFieldValue("offsetMinutes",
			fmt.Sprintf("should be divided by 15, got: %d", v.OffsetMinutes))
	}
	return nil
}

// WithTimezone adds an optional Timezone field to a DBO.
type WithTimezone struct {
	Timezone *Timezone `json:"timezone,omitempty" firestore:"timezone,omitempty"`
}

// Validate validates the timezone field when set.
func (v *WithTimezone) Validate() error {
	return v.Timezone.Validate()
}

// SetTimezone sets the timezone from a location and returns the field updates.
func (v *WithTimezone) SetTimezone(loc *time.Location) (updates []update.Update, err error) {
	if loc == nil {
		panic("required argument is nil: WithTimezone.SetTimezone(loc==nil)")
	}
	_, offsetSeconds := time.Now().In(loc).Zone()
	offsetMinutes := offsetSeconds / 60
	tzName := loc.String()
	if v.Timezone == nil || v.Timezone.Iana != tzName || v.Timezone.OffsetMinutes != offsetMinutes {
		v.Timezone = &Timezone{
			Iana:          tzName,
			OffsetMinutes: offsetMinutes,
		}
		updates = append(updates, update.ByFieldName("timezone", v.Timezone))
	}
	return
}
