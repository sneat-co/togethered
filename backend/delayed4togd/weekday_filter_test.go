package delayed4togd

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// seedSubscription inserts a SubscriptionDbo for the given target/user into the in-memory DB.
func seedSubscription(t *testing.T, db dal.DB, target models4togd.FollowTarget, userID string, activities, weekdays []string) {
	t.Helper()
	ctx := context.Background()
	entry := models4togd.NewSubscriptionEntry(target, userID)
	entry.Data.Activities = activities
	entry.Data.Weekdays = weekdays
	entry.Data.CreatedAt = time.Now()
	entry.Data.UpdatedAt = time.Now()
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, entry.Record)
	}); err != nil {
		t.Fatalf("seedSubscription: %v", err)
	}
}

// TestWeekdayFilter_TuesdayIntentDoesNotNotifyWeekendsOnlySubscriber is the
// SYS-NTF-020 acceptance criterion: a Tuesday intent never notifies a
// weekends-only subscriber. The weekday predicate is applied in memory after
// the Firestore query (two-array-field limitation).
func TestWeekdayFilter_TuesdayIntentDoesNotNotifyWeekendsOnlySubscriber(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	sender := &fakeSender{}

	// 2026-07-14 is a Tuesday.
	seedIntent(t, db, "spot1", "intent-tue", &models4togd.IntentDbo{
		SpotID: "spot1",
		UserID: "author1",
		Date:   "2026-07-14",
		IntentBase: models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodYes,
			Activities: []string{"swimming"},
		},
	})
	spotTarget := models4togd.NewFollowTarget(models4togd.FollowSpot, "spot1")
	seedSubscription(t, db, spotTarget, "weekend-subscriber",
		[]string{"swimming"}, []string{"saturday", "sunday"})

	if err := ProcessIntentCreated(context.Background(), db, sender, "spot1", "intent-tue"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, r := range sender.got {
		if r.UserID == "weekend-subscriber" {
			t.Errorf("weekends-only subscriber was notified for a Tuesday intent: %+v", r)
		}
	}
}

// TestWeekdayFilter_MatchingWeekdayNotifies proves the positive path through the
// same seeded harness: a Tuesday subscriber and an all-weekdays subscriber are
// both notified for a Tuesday intent.
func TestWeekdayFilter_MatchingWeekdayNotifies(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	sender := &fakeSender{}

	seedIntent(t, db, "spot2", "intent-tue2", &models4togd.IntentDbo{
		SpotID: "spot2",
		UserID: "author1",
		Date:   "2026-07-14", // Tuesday
		IntentBase: models4togd.IntentBase{
			Likelihood: models4togd.LikelihoodLikely,
			Activities: []string{"swimming"},
		},
	})
	spotTarget := models4togd.NewFollowTarget(models4togd.FollowSpot, "spot2")
	seedSubscription(t, db, spotTarget, "tuesday-subscriber",
		[]string{"swimming"}, []string{"tuesday"})
	seedSubscription(t, db, spotTarget, "any-day-subscriber",
		[]string{"swimming"}, []string{models4togd.All})
	seedSubscription(t, db, spotTarget, "weekend-subscriber",
		[]string{"swimming"}, []string{"saturday", "sunday"})

	if err := ProcessIntentCreated(context.Background(), db, sender, "spot2", "intent-tue2"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	notified := map[string]int{}
	for _, r := range sender.got {
		notified[r.UserID]++
	}
	if notified["tuesday-subscriber"] != 1 {
		t.Errorf("tuesday-subscriber notifications = %d, want 1", notified["tuesday-subscriber"])
	}
	if notified["any-day-subscriber"] != 1 {
		t.Errorf("any-day-subscriber notifications = %d, want 1", notified["any-day-subscriber"])
	}
	if notified["weekend-subscriber"] != 0 {
		t.Errorf("weekend-subscriber notifications = %d, want 0", notified["weekend-subscriber"])
	}
	// The port request carries the spot scope for the integration adapter.
	for _, r := range sender.got {
		if r.SpotID != "spot2" {
			t.Errorf("request SpotID = %q, want 'spot2'", r.SpotID)
		}
		if r.SubjectKind != "intent" || r.SubjectID != "intent-tue2" || r.EventID != "published" {
			t.Errorf("unexpected request subject: %+v", r)
		}
	}
}
