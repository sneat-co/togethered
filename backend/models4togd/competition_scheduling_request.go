package models4togd

import (
	"time"

	dalrecord "github.com/dal-go/record"
)

// CompetitionSchedulingRequestsCollection is root-scoped because requests are
// owned by a Competios command, rather than a Togethered spot or user.
const CompetitionSchedulingRequestsCollection = "competitionSchedulingRequests"

// CompetitionSchedulingRequestDbo is the durable, immutable request binding
// used to make Competios scheduling calls idempotent. Confirmation is present
// only after Togethered has verified server-side agreement evidence.
type CompetitionSchedulingRequestDbo struct {
	RequestID         string     `json:"requestID" firestore:"requestID"`
	CommandID         string     `json:"commandID" firestore:"commandID"`
	CompetitionID     string     `json:"competitionID" firestore:"competitionID"`
	ContestID         string     `json:"contestID" firestore:"contestID"`
	WindowStartsAt    time.Time  `json:"windowStartsAt" firestore:"windowStartsAt"`
	WindowEndsAt      time.Time  `json:"windowEndsAt" firestore:"windowEndsAt"`
	DeadlineAt        time.Time  `json:"deadlineAt" firestore:"deadlineAt"`
	ConfirmedStartsAt *time.Time `json:"confirmedStartsAt,omitempty" firestore:"confirmedStartsAt,omitempty"`
}

type CompetitionSchedulingRequestEntry = dalrecord.DataWithID[string, *CompetitionSchedulingRequestDbo]

// NewCompetitionSchedulingRequestKey makes command identity the storage key.
// The command ID is hashed first so arbitrary external command strings never
// become Firestore path components.
func NewCompetitionSchedulingRequestKey(commandID string) *dalrecord.Key {
	return dalrecord.NewKeyWithParentAndID(NewTogetheredExtKey(), CompetitionSchedulingRequestsCollection, schedulingCommandKey(commandID))
}

func NewCompetitionSchedulingRequestEntry(commandID string) CompetitionSchedulingRequestEntry {
	key := NewCompetitionSchedulingRequestKey(commandID)
	return dalrecord.NewDataWithID(schedulingCommandKey(commandID), key, new(CompetitionSchedulingRequestDbo))
}
