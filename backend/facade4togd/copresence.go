package facade4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/logus"
)

// CoAttendeeRole is the relationship role recorded for co-presence edges.
const CoAttendeeRole = "co-attendee"

// LikelihoodIsCoPresenceEligible returns true for likely and yes (not maybe/unlikely/no).
func LikelihoodIsCoPresenceEligible(l models4togd.Likelihood) bool {
	return l == models4togd.LikelihoodLikely || l == models4togd.LikelihoodYes
}

// windowsOverlapWithFlex checks if two time windows overlap after applying flex.
// Window = [arrival - startFlex, departure + endFlex]
// When departure is unset (empty ""), the window is open-ended on the right;
// we treat an open right end as end-of-day (23:59).
func windowsOverlapWithFlex(
	arrivalA, departureA string, startFlexA, endFlexA int,
	arrivalB, departureB string, startFlexB, endFlexB int,
) bool {
	parseTime := func(s string, defaultMinutes int) int {
		if s == "" {
			return defaultMinutes
		}
		t, err := time.Parse("15:04", s)
		if err != nil {
			return defaultMinutes
		}
		return t.Hour()*60 + t.Minute()
	}

	startA := parseTime(arrivalA, 0) - startFlexA
	endA := parseTime(departureA, 23*60+59) + endFlexA
	startB := parseTime(arrivalB, 0) - startFlexB
	endB := parseTime(departureB, 23*60+59) + endFlexB

	// Clamp negatives to 0 (can't start before midnight)
	if startA < 0 {
		startA = 0
	}
	if startB < 0 {
		startB = 0
	}

	// Overlap: A starts before B ends AND B starts before A ends
	return startA < endB && startB < endA
}

// EvaluateCoPresence runs co-presence evaluation for a given intent against
// all other intents on the same spot-day. The DOMAIN RULE lives here: a
// symmetric co-attendee edge exists for a pair iff both intents are ≥ likely
// AND their flex-adjusted time windows overlap. Only the edge WRITE crosses
// the EdgeWriter port (the host owns the relationship-graph projection).
//
// It is idempotent: re-evaluation converges (the port's writes are
// idempotent by contract).
func (f Facade) EvaluateCoPresence(ctx context.Context, spotID, intentID string) (err error) {
	logus.Infof(ctx, "EvaluateCoPresence(spotID=%s, intentID=%s) started", spotID, intentID)

	var edges []CoAttendeeEdge
	if err = f.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		edges, err = evaluateCoPresenceTx(ctx, tx, spotID, intentID)
		return err
	}); err != nil {
		return err
	}

	for _, edge := range edges {
		if err = f.edges.WriteCoAttendeeEdge(ctx, edge); err != nil {
			return fmt.Errorf("failed to write co-attendee edge for intent %s: %w", edge.IntentID, err)
		}
	}
	return nil
}

// evaluateCoPresenceTx loads the trigger intent and its spot-day and returns
// the co-attendee edges that must exist per the domain rule.
func evaluateCoPresenceTx(ctx context.Context, tx dal.ReadTransaction, spotID, intentID string) (edges []CoAttendeeEdge, err error) {
	// Load the trigger intent
	intent := models4togd.NewIntentEntry(spotID, intentID)
	if err = tx.Get(ctx, intent.Record); err != nil {
		if record.IsNotFound(err) {
			logus.Infof(ctx, "intent %s not found, skipping co-presence eval", intentID)
			return nil, nil
		}
		return nil, fmt.Errorf("failed to load intent %s: %w", intentID, err)
	}

	if !LikelihoodIsCoPresenceEligible(intent.Data.Likelihood) {
		// Below likely — no edges for this intent; retraction is handled elsewhere
		return nil, nil
	}

	// Load the spot-day to iterate other intents
	intentDate, _ := time.Parse(time.DateOnly, intent.Data.Date)
	spotDay := models4togd.NewSpotDayEntry(intent.Data.SpotID, intentDate)
	if err = tx.Get(ctx, spotDay.Record); err != nil {
		if record.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to load spot day: %w", err)
	}

	userID := intent.Data.UserID

	// For each other intent on the spot-day, check co-presence eligibility
	for otherIntentID, otherDayIntent := range spotDay.Data.Intents {
		if otherIntentID == intentID {
			continue
		}
		if otherDayIntent.UserID == userID {
			continue // same user
		}
		if !LikelihoodIsCoPresenceEligible(otherDayIntent.Likelihood) {
			continue
		}

		// Check window overlap with flex
		overlap := windowsOverlapWithFlex(
			intent.Data.TimeArrival, intent.Data.TimeDeparture,
			intent.Data.EffectiveStartFlex(), intent.Data.EffectiveEndFlex(),
			otherDayIntent.TimeArrival, otherDayIntent.TimeDeparture,
			otherDayIntent.EffectiveStartFlex(), otherDayIntent.EffectiveEndFlex(),
		)
		if !overlap {
			continue
		}

		edges = append(edges, CoAttendeeEdge{
			SpotID:        intent.Data.SpotID,
			Date:          intent.Data.Date,
			IntentID:      intentID,
			UserID:        userID,
			OtherIntentID: otherIntentID,
			OtherUserID:   otherDayIntent.UserID,
		})
	}
	return edges, nil
}

// RetractCoPresence removes the co-attendee edges of a given intent.
// Called when likelihood drops below likely, the window diverges, or the
// intent is deleted. Removal is delegated to the EdgeWriter port (removing
// absent edges is a no-op by contract).
func (f Facade) RetractCoPresence(ctx context.Context, spotID, intentID string) error {
	logus.Infof(ctx, "RetractCoPresence(spotID=%s, intentID=%s)", spotID, intentID)
	if err := f.edges.RemoveCoAttendeeEdges(ctx, spotID, intentID); err != nil {
		return fmt.Errorf("failed to retract co-attendee edges of intent %s: %w", intentID, err)
	}
	return nil
}
