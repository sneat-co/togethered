package models4togd

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/record"
	"github.com/strongo/strongoapp/with"
	"github.com/strongo/validation"
)

// DefaultFlexMinutes is the default flex window (≈8h) when StartFlexMinutes or EndFlexMinutes is nil.
const DefaultFlexMinutes = 480

type IntentBase struct {
	Likelihood Likelihood `json:"likelihood" firestore:"likelihood"`

	TimeArrival   string `json:"timeArrival,omitempty" firestore:"timeArrival,omitempty"`
	TimeDeparture string `json:"timeDeparture,omitempty" firestore:"timeDeparture,omitempty"`

	// StartFlexMinutes is the flexibility window (minutes) before arrival. nil means DefaultFlexMinutes.
	StartFlexMinutes *int `json:"startFlexMinutes,omitempty" firestore:"startFlexMinutes,omitempty"`
	// EndFlexMinutes is the flexibility window (minutes) after departure. nil means DefaultFlexMinutes.
	EndFlexMinutes *int `json:"endFlexMinutes,omitempty" firestore:"endFlexMinutes,omitempty"`

	// Visibility controls who sees this intent. Values: circle|spot-followers|public; empty = spot-followers.
	Visibility string `json:"visibility,omitempty" firestore:"visibility,omitempty"`

	RideNeeded    bool `json:"rideNeeded,omitempty" firestore:"rideNeeded,omitempty"`
	RideAvailable bool `json:"rideAvailable,omitempty" firestore:"rideAvailable,omitempty"`

	// LiftSeats is the number of seats offered for a lift (0 = no offer).
	LiftSeats int `json:"liftSeats,omitempty" firestore:"liftSeats,omitempty"`
	// LiftArea is the pickup/departure area for lift offers.
	LiftArea string `json:"liftArea,omitempty" firestore:"liftArea,omitempty"`

	// List of activities a user is going to do at the spot
	Activities []string `json:"activities,omitempty" firestore:"activities,omitempty"`

	// Clarification from a user for other participants
	Note string `json:"note,omitempty" firestore:"note,omitempty"`
}

// EffectiveStartFlex returns the effective start flex minutes (DefaultFlexMinutes if nil).
func (v *IntentBase) EffectiveStartFlex() int {
	if v.StartFlexMinutes == nil {
		return DefaultFlexMinutes
	}
	return *v.StartFlexMinutes
}

// EffectiveEndFlex returns the effective end flex minutes (DefaultFlexMinutes if nil).
func (v *IntentBase) EffectiveEndFlex() int {
	if v.EndFlexMinutes == nil {
		return DefaultFlexMinutes
	}
	return *v.EndFlexMinutes
}

func (v *IntentBase) Equal(other IntentBase) bool {
	if v.Likelihood != other.Likelihood || v.TimeArrival != other.TimeArrival || v.TimeDeparture != other.TimeDeparture || v.Note != other.Note {
		return false
	}
	if v.Visibility != other.Visibility {
		return false
	}
	if v.LiftSeats != other.LiftSeats || v.LiftArea != other.LiftArea {
		return false
	}
	// Compare StartFlexMinutes
	if (v.StartFlexMinutes == nil) != (other.StartFlexMinutes == nil) {
		return false
	}
	if v.StartFlexMinutes != nil && *v.StartFlexMinutes != *other.StartFlexMinutes {
		return false
	}
	// Compare EndFlexMinutes
	if (v.EndFlexMinutes == nil) != (other.EndFlexMinutes == nil) {
		return false
	}
	if v.EndFlexMinutes != nil && *v.EndFlexMinutes != *other.EndFlexMinutes {
		return false
	}
	if len(v.Activities) != len(other.Activities) {
		return false
	}
	for i, a := range v.Activities {
		if a != other.Activities[i] {
			return false
		}
	}
	return true
}

func (v *IntentBase) Validate() (err error) {
	switch v.Likelihood {
	case LikelihoodNo, LikelihoodUnlikely, LikelihoodMaybe, LikelihoodLikely, LikelihoodYes:
		break // OK
	case "":
		return validation.NewErrRecordIsMissingRequiredField("Likelihood")
	default:
		return validation.NewErrBadRecordFieldValue("Likelihood", v.Likelihood)
	}
	switch v.Visibility {
	case "circle", "spot-followers", "public", "":
		break // OK (empty = default spot-followers)
	default:
		return validation.NewErrBadRecordFieldValue("visibility", "must be one of: circle, spot-followers, public")
	}
	if v.StartFlexMinutes != nil && *v.StartFlexMinutes < 0 {
		return validation.NewErrBadRecordFieldValue("startFlexMinutes", "must be >= 0")
	}
	if v.EndFlexMinutes != nil && *v.EndFlexMinutes < 0 {
		return validation.NewErrBadRecordFieldValue("endFlexMinutes", "must be >= 0")
	}
	if v.LiftSeats < 0 {
		return validation.NewErrBadRecordFieldValue("liftSeats", "must be >= 0")
	}
	if s := strings.TrimSpace(v.LiftArea); s != v.LiftArea {
		return validation.NewErrBadRecordFieldValue("liftArea", "has leading or trailing spaces")
	}
	for i, a := range v.Activities {
		if s := strings.TrimSpace(a); s == "" {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("activities[%d]", i), "is empty or spaces only")
		} else if s != a {
			return validation.NewErrBadRecordFieldValue(fmt.Sprintf("activities[%d]", i), "has leading or trailing spaces")
		}
	}
	if v.TimeArrival == "" {
		return validation.NewErrRecordIsMissingRequiredField("timeArrival")
	}
	if _, err = time.Parse("15:04", v.TimeArrival); err != nil {
		return validation.NewErrBadRecordFieldValue("timeArrival", err.Error())
	}
	if v.TimeDeparture != "" {
		if _, err = time.Parse("15:04", v.TimeDeparture); err != nil {
			return validation.NewErrBadRecordFieldValue("timeDeparture", err.Error())
		}
	}
	if s := strings.TrimSpace(v.Note); s != v.Note {
		return validation.NewErrBadRecordFieldValue("note", "has leading or trailing spaces")
	}
	return nil
}

// IntentDbo is the persisted intent record. It is stored inside the spot's
// own space (/spaces/spot~{spotID}/ext/togethered/intents/{id}).
//
// Co-attendee relationship edges are NOT embedded here: the host records them
// on its own relationship projection via the facade4togd.EdgeWriter port
// (extension-backend-architecture.md — the domain rule stays in this module,
// only write mechanics cross the port).
type IntentDbo struct {
	Date   string `json:"date" firestore:"date"`
	UserID string `json:"userID" firestore:"userID"`
	SpotID string `json:"spotID" firestore:"spotID"`

	with.CreatedAtField

	// CreatedOn format is either "<BOT_ID>@<PLATFORM_ID>" or "https://domain"
	CreatedOn string `json:"createdOn" firestore:"createdOn"`

	IntentBase
	// Should be populated only if IntentBase.RideNeeded or IntentBase.RideAvailable is true
	RideNote string `json:"rideNote,omitempty" firestore:"rideNote,omitempty"`

	WithLocationFields
	GeoPoint *GeoPoint `json:"geoPoint,omitempty" firestore:"geoPoint,omitempty"`
}

func (v *IntentDbo) GetDate() (date time.Time, err error) {
	return time.Parse(time.DateOnly, v.Date)
}

func (v *IntentDbo) Equal(other *IntentDbo) bool {
	if v.Date != other.Date || v.UserID != other.UserID || v.SpotID != other.SpotID {
		return false
	}
	if !v.IntentBase.Equal(other.IntentBase) {
		return false
	}
	if !v.WithLocationFields.Equal(&other.WithLocationFields) {
		return false
	}
	if v.GeoPoint != other.GeoPoint {
		return false
	}
	return true
}

var oldestIntentDatePossible = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func (v *IntentDbo) Validate() error {
	if v.Date == "" {
		return validation.NewErrRecordIsMissingRequiredField("date")
	} else if date, err := v.GetDate(); err != nil {
		return validation.NewErrBadRecordFieldValue("date", err.Error())
	} else if date.IsZero() {
		return validation.NewErrRecordIsMissingRequiredField("date")
	} else {
		now := time.Now()
		if date.After(now.Add(time.Hour * 24 * 365 * 100)) {
			return validation.NewErrBadRecordFieldValue("date", "date is too far into future")
		}
		if date.Before(oldestIntentDatePossible) {
			return validation.NewErrBadRecordFieldValue("date", "date is too far into past")
		}
	}
	if v.SpotID == "" {
		return validation.NewErrRecordIsMissingRequiredField("spotID")
	}
	if v.UserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	if err := v.IntentBase.Validate(); err != nil {
		return err
	}
	if v.CreatedOn == "" {
		return validation.NewErrRecordIsMissingRequiredField("createdOn")
	}
	if err := v.WithLocationFields.Validate(); err != nil {
		return err
	}
	if v.GeoPoint != nil && !v.GeoPoint.Valid() {
		return validation.NewErrBadRecordFieldValue("geoPoint", fmt.Sprintf("is invalid: %+v", v.GeoPoint))
	}
	if v.RideNote != "" && !v.RideAvailable && !v.RideNeeded {
		return validation.NewErrBadRecordFieldValue("rideNote", "should be empty if RideNeeded==false && RideAvailable==false")
	}
	return v.CreatedAtField.Validate()
}

const IntentsCollection = "intents"

type IntentEntry = record.DataWithID[string, *IntentDbo]

// NewIntentKey returns the key of an intent record inside the spot's space:
// /spaces/spot~{spotID}/ext/togethered/intents/{id}.
func NewIntentKey(spotID, id string) *dal.Key {
	return dal.NewKeyWithParentAndID(NewSpotExtKey(spotID), IntentsCollection, id)
}

func NewIntentEntry(spotID, id string) IntentEntry {
	key := NewIntentKey(spotID, id)
	return record.NewDataWithID(id, key, new(IntentDbo))
}

func NewIntentEntryWithIncompleteKey(spotID string) IntentEntry {
	key := dal.NewIncompleteKey(IntentsCollection, reflect.String, NewSpotExtKey(spotID))
	return record.NewDataWithID("", key, new(IntentDbo))
}
