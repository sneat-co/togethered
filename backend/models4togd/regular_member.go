package models4togd

import (
	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/strongo/validation"
)

const (
	// RegularActivitiesCollection groups per-activity ToGethered records under a
	// spot's ext subtree, keyed by the calendarius happeningID.
	RegularActivitiesCollection = "regularActivities"
	// RegularMembersCollection holds one regular-member record per user when an
	// activity's membership overflows the inline overlay (RegularsInSubcollection).
	RegularMembersCollection = "regularMembers"
)

// RegularMemberDbo is one regular's overflow record — the same per-member state
// carried inline in RegularOverlay.Members, stored as its own document when the
// activity has more than RegularMembersEmbeddedMax members.
type RegularMemberDbo struct {
	RegularMember
	UserID string `json:"userID" firestore:"userID"`
}

// Validate validates the member record.
func (v *RegularMemberDbo) Validate() error {
	if v.UserID == "" {
		return validation.NewErrRecordIsMissingRequiredField("userID")
	}
	return v.RegularMember.Validate()
}

// RegularMemberEntry is a regular-member record with its userID and key.
type RegularMemberEntry = dalrecord.DataWithID[string, *RegularMemberDbo]

// newRegularActivityKey is the virtual per-activity parent inside the spot's ext
// subtree: /spaces/spot~{spotID}/ext/togethered/regularActivities/{happeningID}.
func newRegularActivityKey(spotID, happeningID string) *dalrecord.Key {
	return dalrecord.NewKeyWithParentAndID(NewSpotExtKey(spotID), RegularActivitiesCollection, happeningID)
}

// NewRegularMemberKey returns the overflow member key
// /spaces/spot~{spotID}/ext/togethered/regularActivities/{happeningID}/regularMembers/{userID}.
func NewRegularMemberKey(spotID, happeningID, userID string) *dalrecord.Key {
	return dalrecord.NewKeyWithParentAndID(newRegularActivityKey(spotID, happeningID), RegularMembersCollection, userID)
}

// NewRegularMemberEntry builds an empty member record for (spot, happening, user).
func NewRegularMemberEntry(spotID, happeningID, userID string) RegularMemberEntry {
	return dalrecord.NewDataWithID(userID, NewRegularMemberKey(spotID, happeningID, userID), new(RegularMemberDbo))
}

// RegularMembersCollectionRef is the collection ref used to list every overflow
// member of one activity.
func RegularMembersCollectionRef(spotID, happeningID string) dal.CollectionRef {
	return dal.NewCollectionRef(RegularMembersCollection, "", newRegularActivityKey(spotID, happeningID))
}
