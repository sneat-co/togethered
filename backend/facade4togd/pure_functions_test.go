package facade4togd

import (
	"testing"
	"time"

	"github.com/sneat-co/togethered/backend/models4togd"
)

// Tests for pure functions: Validate methods, getCountryID, getState

func TestFollowingRequest_Validate(t *testing.T) {
	// Invalid target: empty kind
	r := FollowingRequest{
		Target:     models4togd.FollowTarget{},
		Activities: []string{"run"},
	}
	if err := r.Validate(); err == nil {
		t.Error("expected error for empty target, got nil")
	}

	// Invalid: no activities
	r2 := FollowingRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "spot1"},
		Activities: []string{},
	}
	if err := r2.Validate(); err == nil {
		t.Error("expected error for empty activities, got nil")
	}

	// Valid request
	r3 := FollowingRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "spot1"},
		Activities: []string{"run"},
	}
	if err := r3.Validate(); err != nil {
		t.Errorf("unexpected error for valid request: %v", err)
	}
}

func intPtrF(i int) *int { return &i }

func TestSetIntentRequest_Validate(t *testing.T) {
	baseValid := func() SetIntentRequest {
		return SetIntentRequest{
			SpotID:     "sp1",
			Activities: []string{"run"},
			Arrival:    time.Now().Add(time.Hour),
		}
	}
	tests := []struct {
		name    string
		mutate  func(*SetIntentRequest)
		wantErr bool
	}{
		{"empty spotID", func(r *SetIntentRequest) { r.SpotID = "" }, true},
		{"no activities", func(r *SetIntentRequest) { r.Activities = nil }, true},
		{"zero arrival", func(r *SetIntentRequest) { r.Arrival = time.Time{} }, true},
		{"valid", func(*SetIntentRequest) {}, false},
		// Visibility
		{"bad visibility", func(r *SetIntentRequest) { r.Visibility = "private" }, true},
		{"circle ok", func(r *SetIntentRequest) { r.Visibility = "circle" }, false},
		{"spot-followers ok", func(r *SetIntentRequest) { r.Visibility = "spot-followers" }, false},
		{"public ok", func(r *SetIntentRequest) { r.Visibility = "public" }, false},
		// Flex
		{"negative startFlex", func(r *SetIntentRequest) { r.StartFlexMinutes = intPtrF(-1) }, true},
		{"zero startFlex ok", func(r *SetIntentRequest) { r.StartFlexMinutes = intPtrF(0) }, false},
		{"negative endFlex", func(r *SetIntentRequest) { r.EndFlexMinutes = intPtrF(-1) }, true},
		{"zero endFlex ok", func(r *SetIntentRequest) { r.EndFlexMinutes = intPtrF(0) }, false},
		// Lift
		{"negative liftSeats", func(r *SetIntentRequest) { r.LiftSeats = -1 }, true},
		{"zero liftSeats ok", func(r *SetIntentRequest) { r.LiftSeats = 0 }, false},
		{"liftArea with spaces", func(r *SetIntentRequest) { r.LiftArea = " north " }, true},
		{"liftArea ok", func(r *SetIntentRequest) { r.LiftArea = "north gate" }, false},
		// Origin & OccurrenceRef
		{"unknown origin", func(r *SetIntentRequest) { r.Origin = "invalid" }, true},
		{"occurrence missing ref", func(r *SetIntentRequest) { r.Origin = models4togd.IntentOriginOccurrence }, true},
		{"occurrence with yes likelihood", func(r *SetIntentRequest) {
			r.Origin = models4togd.IntentOriginOccurrence
			r.OccurrenceRef = "h1@2026-08-01"
			r.Likelihood = models4togd.LikelihoodYes
		}, true},
		{"occurrence valid", func(r *SetIntentRequest) {
			r.Origin = models4togd.IntentOriginOccurrence
			r.OccurrenceRef = "h1@2026-08-01"
			r.Likelihood = models4togd.LikelihoodLikely
		}, false},
		{"manual with occurrenceRef", func(r *SetIntentRequest) {
			r.OccurrenceRef = "h1@2026-08-01"
		}, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := baseValid()
			tc.mutate(&r)
			err := r.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestCreateSpotRequest_Validate(t *testing.T) {
	v := &CreateSpotRequest{}
	if err := v.Validate(); err == nil {
		t.Error("expected error for empty title, got nil")
	}
	v2 := &CreateSpotRequest{}
	v2.Title = "My Spot"
	if err := v2.Validate(); err != nil {
		t.Errorf("unexpected error for valid title: %v", err)
	}
}

func TestAddActivitiesRequest_Validate(t *testing.T) {
	r := AddActivitiesRequest{}
	if err := r.Validate(); err != nil {
		t.Errorf("unexpected error from AddActivitiesRequest.Validate(): %v", err)
	}
}

func TestDeleteIntentRequest_Validate(t *testing.T) {
	if err := (DeleteIntentRequest{}).Validate(); err == nil {
		t.Error("expected error for empty spotID, got nil")
	}
	if err := (DeleteIntentRequest{SpotID: "sp1"}).Validate(); err == nil {
		t.Error("expected error for empty intentID, got nil")
	}
	if err := (DeleteIntentRequest{SpotID: "sp1", IntentID: "int1"}).Validate(); err != nil {
		t.Errorf("unexpected error for valid request: %v", err)
	}
}

func TestGetCountryID(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"IE", "ie"},
		{"ireland", "ie"},
		{"Republic of Ireland", "ie"},
		{"ireland, republic of", "ie"},
		{"usa", "usa"},
		{"United States", "usa"},
		{"United States of America", "usa"},
		{"United Kingdom", "uk"},
		{"Germany", "germany"},
	}
	for _, tc := range tests {
		got := getCountryID(tc.input)
		if got != tc.want {
			t.Errorf("getCountryID(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestGetState(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"ca", "CA"},
		{"ny", "NY"},
		{"co. Galway", "Galway"},
		{"co Galway", "Galway"},
		{"County Galway", "County Galway"},
	}
	for _, tc := range tests {
		got := getState(tc.input)
		if got != tc.want {
			t.Errorf("getState(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestSetIntentVisibilityRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     SetIntentVisibilityRequest
		wantErr bool
	}{
		{"empty intentID", SetIntentVisibilityRequest{}, true},
		{"empty spotID", SetIntentVisibilityRequest{IntentID: "int1", Visibility: "circle"}, true},
		{"empty visibility", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1"}, true},
		{"bad visibility", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "private"}, true},
		{"circle ok", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "circle"}, false},
		{"spot-followers ok", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "spot-followers"}, false},
		{"public ok", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "public"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSetLiftSignalRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     SetLiftSignalRequest
		wantErr bool
	}{
		{"empty intentID", SetLiftSignalRequest{}, true},
		{"empty spotID", SetLiftSignalRequest{IntentID: "int1"}, true},
		{"valid minimal", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1"}, false},
		{"negative liftSeats", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", LiftSeats: -1}, true},
		{"zero liftSeats ok", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", LiftSeats: 0}, false},
		{"positive liftSeats ok", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", LiftSeats: 3}, false},
		{"liftArea with spaces", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", LiftArea: " north "}, true},
		{"liftArea ok", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", LiftArea: "north gate"}, false},
		{"rideNote without flags", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", RideNote: "need lift"}, true},
		{"rideNote with rideNeeded", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", RideNote: "need lift", RideNeeded: true}, false},
		{"rideNote with rideAvailable", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", RideNote: "offering lift", RideAvailable: true}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestAddOutingOptionRequest_Validate(t *testing.T) {
	validOption := models4togd.OutingOption{
		Label: "Option 1",
	}
	tests := []struct {
		name    string
		req     AddOutingOptionRequest
		wantErr bool
	}{
		{"empty spotID", AddOutingOptionRequest{OutingID: "out1", Option: validOption}, true},
		{"empty outingID", AddOutingOptionRequest{SpotID: "sp1", Option: validOption}, true},
		{"invalid option", AddOutingOptionRequest{SpotID: "sp1", OutingID: "out1"}, true},
		{"valid", AddOutingOptionRequest{SpotID: "sp1", OutingID: "out1", Option: validOption}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestCastVoteRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     CastVoteRequest
		wantErr bool
	}{
		{"empty spotID", CastVoteRequest{OutingID: "out1", ParticipantID: "p1", OptionID: "opt1"}, true},
		{"empty outingID", CastVoteRequest{SpotID: "sp1", ParticipantID: "p1", OptionID: "opt1"}, true},
		{"empty participantID", CastVoteRequest{SpotID: "sp1", OutingID: "out1", OptionID: "opt1"}, true},
		{"empty optionID", CastVoteRequest{SpotID: "sp1", OutingID: "out1", ParticipantID: "p1"}, true},
		{"valid", CastVoteRequest{SpotID: "sp1", OutingID: "out1", ParticipantID: "p1", OptionID: "opt1"}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.req.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
