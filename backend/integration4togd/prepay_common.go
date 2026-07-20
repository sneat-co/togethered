package integration4togd

// prepay_common.go — shared constants/helpers for the paymentus adapters.

import (
	"sort"
	"time"

	"github.com/sneat-co/paymentus/backend/paymentus"
)

// participantKindUser is the ParticipantRef.Kind for a Sneat app user. ToGethered
// prepay participants are always users (PrepayParticipant carries only UserID).
const participantKindUser = "user"

// nowUTC returns the current time in UTC. Wrapped so tests can reason about the
// timestamps on created commitments without importing time everywhere.
func nowUTC() time.Time { return time.Now().UTC() }

// sortCommitmentsByID returns commitments sorted by ID. Deterministic order is
// required so the two-part split's remainder-cent allocation (SuggestDebts /
// TwoPartShares by index) is stable across calls. Commitment IDs are
// {occasionID}:{userID}, so sorting by ID sorts by participant deterministically.
func sortCommitmentsByID(commitments []paymentus.PrepayCommitment) []paymentus.PrepayCommitment {
	out := make([]paymentus.PrepayCommitment, len(commitments))
	copy(out, commitments)
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// indexOfCommitment returns the index of the commitment with the given ID, or -1.
func indexOfCommitment(commitments []paymentus.PrepayCommitment, id string) int {
	for i, c := range commitments {
		if c.ID == id {
			return i
		}
	}
	return -1
}
