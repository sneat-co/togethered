package facade4togd

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// TestSetIntent_existingSpotDayIntentWithoutTogetheredUser is the regression
// test for the read-after-write violation in setIntentTxWorker
// (sneat-co/togethered#62).
//
// The failing shape is a LEGACY one, and it is why the defect survived: the
// user already has an intent recorded on the SPOT-DAY document, but has no
// togethered-user record. Those are two different documents, so the state is
// reachable — it is exactly what the "initialize its valid empty document in
// the same transaction as the first intent" branch exists to repair, meaning
// every user whose spot-day intent predates that initialisation hits it.
//
// On that path setIntentTxWorker inserted the togethered-user record and then
// read the intent record. Firestore requires every read in a transaction to
// precede every write, so the read was rejected and the client refused the
// commit: setting an intention saved nothing at all — no intent, no spot-day
// update, no user initialisation — deterministically, for that user.
//
// Note what makes this test bite: the intents map is keyed with a REAL intent
// id bound to the user, so GetIntentByUserID returns a non-empty id and the
// flow takes the read branch. Existing tests either seed no spot-day intent or
// seed one for another user, so none of them reach it.
func TestSetIntent_existingSpotDayIntentWithoutTogetheredUser(t *testing.T) {
	const (
		userID   = "u1"
		spotID   = "sp1"
		intentID = "int1"
	)
	f := newMemFacade()
	seedSpot(t, f.db, spotID, "Test spot")

	req := validSetIntentRequest()
	req.SpotID = spotID
	date := req.Arrival.Format(time.DateOnly)

	// The user already has an intent on the spot-day document...
	seedSpotDay(t, f.db, spotID, date, map[string]*models4togd.SpotDayIntent{
		intentID: {
			UserID:    userID,
			UserTitle: "User One",
			IntentBase: models4togd.IntentBase{
				Likelihood:  models4togd.LikelihoodMaybe,
				TimeArrival: "09:00",
				Activities:  []string{"walk"},
			},
		},
	})
	// ...and deliberately NO togethered-user record, which is the legacy shape.
	assertNoTogetheredUser(t, f.db, userID)

	intent, err := f.SetIntent(context.Background(), userID, req)
	if err != nil {
		t.Fatalf("SetIntent failed: %v", err)
	}
	if intent.ID != intentID {
		t.Errorf("intent.ID = %q, want the existing %q", intent.ID, intentID)
	}

	// The transaction must actually have COMMITTED. Asserting the effects
	// rather than just the absence of an error is the point: the rejected read
	// took the whole write set down with it, so all of this was previously lost.
	stored := models4togd.NewIntentEntry(spotID, intentID)
	if err := f.db.Get(context.Background(), stored.Record); err != nil {
		t.Fatalf("intent record was not persisted: %v", err)
	}
	if stored.Data.Likelihood != req.Likelihood {
		t.Errorf("stored likelihood = %q, want %q: the update did not commit",
			stored.Data.Likelihood, req.Likelihood)
	}

	// And the togethered-user record the branch exists to create is now there.
	togetheredUser := models4togd.NewUserTogetheredEntry(userID)
	if err := f.db.Get(context.Background(), togetheredUser.Record); err != nil {
		t.Errorf("togethered user record was not initialized: %v", err)
	}
}

func assertNoTogetheredUser(t *testing.T, db dal.DB, userID string) {
	t.Helper()
	rec := models4togd.NewUserTogetheredEntry(userID)
	if err := db.Get(context.Background(), rec.Record); err == nil {
		t.Fatalf("precondition: togethered user %s must not exist", userID)
	}
}
