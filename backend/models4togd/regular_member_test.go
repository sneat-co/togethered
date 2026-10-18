package models4togd

import (
	"strings"
	"testing"
)

func TestRegularMemberDbo_Validate(t *testing.T) {
	valid := &RegularMemberDbo{RegularMember: RegularMember{DefaultLikelihood: LikelihoodLikely}, UserID: "u1"}
	if err := valid.Validate(); err != nil {
		t.Errorf("valid member: %v", err)
	}
	if err := (&RegularMemberDbo{RegularMember: RegularMember{DefaultLikelihood: LikelihoodLikely}}).Validate(); err == nil {
		t.Error("missing userID should fail")
	}
	// A bad likelihood (yes exceeds the ceiling) propagates from RegularMember.Validate.
	if err := (&RegularMemberDbo{RegularMember: RegularMember{DefaultLikelihood: LikelihoodYes}, UserID: "u1"}).Validate(); err == nil {
		t.Error("default likelihood 'yes' should fail (exceeds likely)")
	}
}

func TestNewRegularMemberKey_Path(t *testing.T) {
	key := NewRegularMemberKey("spot1", "hap1", "u1")
	got := key.String()
	for _, want := range []string{"spot~spot1", RegularActivitiesCollection, "hap1", RegularMembersCollection, "u1"} {
		if !strings.Contains(got, want) {
			t.Errorf("member key %q missing segment %q", got, want)
		}
	}
	if id, _ := key.ID.(string); id != "u1" {
		t.Errorf("member key leaf id = %q, want u1", id)
	}
}

func TestNewRegularMemberEntry(t *testing.T) {
	entry := NewRegularMemberEntry("spot1", "hap1", "u1")
	if entry.ID != "u1" {
		t.Errorf("entry.ID = %q, want 'u1'", entry.ID)
	}
	if entry.Data == nil {
		t.Fatal("expected non-nil data")
	}
}

func TestRegularMembersCollectionRef(t *testing.T) {
	ref := RegularMembersCollectionRef("spot1", "hap1")
	if ref.Path() == "" {
		t.Error("expected non-empty collection path")
	}
}
