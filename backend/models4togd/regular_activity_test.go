package models4togd

import (
	"testing"
)

func TestClampDefaultLikelihood(t *testing.T) {
	cases := []struct {
		in, want Likelihood
	}{
		{"", LikelihoodLikely},
		{LikelihoodYes, LikelihoodLikely}, // §2.1: never exceeds likely
		{LikelihoodLikely, LikelihoodLikely},
		{LikelihoodMaybe, LikelihoodMaybe},
		{LikelihoodUnlikely, LikelihoodUnlikely},
		{LikelihoodNo, LikelihoodNo},
		{"bogus", LikelihoodLikely},
	}
	for _, c := range cases {
		if got := ClampDefaultLikelihood(c.in); got != c.want {
			t.Errorf("ClampDefaultLikelihood(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestRegularMember_IsActiveOn(t *testing.T) {
	if !(RegularMember{}).IsActiveOn("2026-07-16") {
		t.Error("no pause → always active")
	}
	m := RegularMember{PausedUntil: "2026-09-01"}
	if m.IsActiveOn("2026-08-31") {
		t.Error("date before pausedUntil → paused")
	}
	if !m.IsActiveOn("2026-09-01") {
		t.Error("date == pausedUntil → active again")
	}
	if !m.IsActiveOn("2026-10-01") {
		t.Error("date after pausedUntil → active")
	}
}

func TestRegularMember_Validate(t *testing.T) {
	if err := (RegularMember{DefaultLikelihood: LikelihoodLikely}).Validate(); err != nil {
		t.Errorf("valid member: %v", err)
	}
	if err := (RegularMember{DefaultLikelihood: LikelihoodYes}).Validate(); err == nil {
		t.Error("yes default should be rejected (§2.1)")
	}
	if err := (RegularMember{}).Validate(); err == nil {
		t.Error("empty default likelihood should be rejected")
	}
	if err := (RegularMember{DefaultLikelihood: "bogus"}).Validate(); err == nil {
		t.Error("bogus likelihood should be rejected")
	}
	if err := (RegularMember{DefaultLikelihood: LikelihoodMaybe, PausedUntil: "not-a-date"}).Validate(); err == nil {
		t.Error("bad pausedUntil should be rejected")
	}
	if err := (RegularMember{DefaultLikelihood: LikelihoodMaybe, VisibilityDefault: "bogus"}).Validate(); err == nil {
		t.Error("bad visibilityDefault should be rejected")
	}
	if err := (RegularMember{DefaultLikelihood: LikelihoodMaybe, PausedUntil: "2026-09-01", VisibilityDefault: "public"}).Validate(); err != nil {
		t.Errorf("valid full member: %v", err)
	}
}

func TestRegularOverlay_EffectiveNotifyHorizonHours(t *testing.T) {
	if got := (RegularOverlay{}).EffectiveNotifyHorizonHours(); got != NotifyHorizonHoursDefault {
		t.Errorf("zero → default, got %d", got)
	}
	if got := (RegularOverlay{NotifyHorizonHours: 24}).EffectiveNotifyHorizonHours(); got != 24 {
		t.Errorf("explicit horizon, got %d", got)
	}
}

func TestRegularOverlay_Validate(t *testing.T) {
	base := RegularOverlay{SpotID: "spot1", Activities: []string{"run"}}
	if err := base.Validate(); err != nil {
		t.Errorf("valid overlay: %v", err)
	}
	if err := (RegularOverlay{}).Validate(); err == nil {
		t.Error("missing spotID should fail")
	}
	if err := (RegularOverlay{SpotID: "s", Activities: []string{""}}).Validate(); err == nil {
		t.Error("empty activity should fail")
	}
	bad := RegularOverlay{SpotID: "s", Members: map[string]RegularMember{"": {DefaultLikelihood: LikelihoodLikely}}}
	if err := bad.Validate(); err == nil {
		t.Error("empty member key should fail")
	}
	badMember := RegularOverlay{SpotID: "s", Members: map[string]RegularMember{"u1": {DefaultLikelihood: LikelihoodYes}}}
	if err := badMember.Validate(); err == nil {
		t.Error("invalid member should fail")
	}
	if err := (RegularOverlay{SpotID: "s", NotifyHorizonHours: -1}).Validate(); err == nil {
		t.Error("negative horizon should fail")
	}
}

func TestRegularOverlay_WithMemberClampsAndCopies(t *testing.T) {
	o1 := RegularOverlay{SpotID: "s", Members: map[string]RegularMember{"u1": {DefaultLikelihood: LikelihoodMaybe}}}
	o2 := o1.WithMember("u2", RegularMember{DefaultLikelihood: LikelihoodYes})
	if _, ok := o1.Members["u2"]; ok {
		t.Error("WithMember must not mutate the original overlay")
	}
	if o2.Members["u2"].DefaultLikelihood != LikelihoodLikely {
		t.Errorf("WithMember must clamp yes→likely, got %q", o2.Members["u2"].DefaultLikelihood)
	}
	if o2.Members["u1"].DefaultLikelihood != LikelihoodMaybe {
		t.Error("existing member preserved")
	}
}

func TestRegularOverlay_WithoutMember(t *testing.T) {
	o1 := RegularOverlay{SpotID: "s", Members: map[string]RegularMember{"u1": {DefaultLikelihood: LikelihoodMaybe}, "u2": {DefaultLikelihood: LikelihoodLikely}}}
	o2 := o1.WithoutMember("u1")
	if _, ok := o2.Members["u1"]; ok {
		t.Error("member should be removed")
	}
	if _, ok := o1.Members["u1"]; !ok {
		t.Error("original overlay must be unchanged")
	}
	// Removing an absent member is a no-op returning the same overlay.
	o3 := o1.WithoutMember("nobody")
	if len(o3.Members) != 2 {
		t.Error("removing absent member should be a no-op")
	}
}

func TestRegularOverlay_ActiveMembersOn(t *testing.T) {
	o := RegularOverlay{SpotID: "s", Members: map[string]RegularMember{
		"active":  {DefaultLikelihood: LikelihoodLikely},
		"paused":  {DefaultLikelihood: LikelihoodLikely, PausedUntil: "2026-12-01"},
		"resumed": {DefaultLikelihood: LikelihoodLikely, PausedUntil: "2026-01-01"},
	}}
	active := o.ActiveMembersOn("2026-07-16")
	has := func(id string) bool {
		for _, a := range active {
			if a == id {
				return true
			}
		}
		return false
	}
	if !has("active") || has("paused") || !has("resumed") {
		t.Errorf("ActiveMembersOn wrong: %v", active)
	}
}

func TestRegularWeeklySlot_Validate(t *testing.T) {
	if err := (RegularWeeklySlot{Weekday: "thursday", Start: "18:00", End: "20:00"}).Validate(); err != nil {
		t.Errorf("valid slot: %v", err)
	}
	if err := (RegularWeeklySlot{Weekday: "Thu", Start: "18:00"}).Validate(); err == nil {
		t.Error("non-lowercase weekday should fail")
	}
	if err := (RegularWeeklySlot{Weekday: "thursday"}).Validate(); err == nil {
		t.Error("missing start should fail")
	}
	if err := (RegularWeeklySlot{Weekday: "thursday", Start: "25:00"}).Validate(); err == nil {
		t.Error("bad start time should fail")
	}
	if err := (RegularWeeklySlot{Weekday: "thursday", Start: "18:00", End: "99:00"}).Validate(); err == nil {
		t.Error("bad end time should fail")
	}
}

func TestOccurrenceRefAndMember(t *testing.T) {
	if OccurrenceRef("h1", "2026-07-16") != "h1@2026-07-16" {
		t.Error("OccurrenceRef format")
	}
	a := RegularActivity{Overlay: RegularOverlay{Members: map[string]RegularMember{"u1": {DefaultLikelihood: LikelihoodMaybe}}}}
	if _, ok := a.Member("u1"); !ok {
		t.Error("Member should find u1")
	}
	if _, ok := a.Member("nobody"); ok {
		t.Error("Member should not find unknown user")
	}
}
