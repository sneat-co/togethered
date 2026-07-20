// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// The delivery boundary must fail explicitly when executable composition has
// not supplied a database context. This also keeps the no-persistence-in-bot
// guarantee testable without a Telegram adapter.
func TestServiceUsesConfiguredDatabase(t *testing.T) {
	s := NewService()
	db := dalgo2memory.NewDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	resolveDisplay, err := s.ResolveDisplay(ctx)
	if err != nil {
		t.Fatalf("ResolveDisplay() error = %v", err)
	}
	if name := resolveDisplay("missing-user", "yes"); name != "" {
		t.Fatalf("ResolveDisplay() = %q, want empty name for missing user", name)
	}
	if err := s.ProcessCardUpdate(ctx, nil, "spot", "telegram", "chat", "not-a-date", delayed4togd.ReasonIntentCreated); err == nil {
		t.Fatal("ProcessCardUpdate() error = nil, want invalid date error")
	}
	if err := s.ProcessIntentCreated(ctx, "spot", "intent"); err != nil {
		t.Fatalf("ProcessIntentCreated() error = %v, want nil for an already-deleted intent", err)
	}
}

func TestServiceGetIntentView(t *testing.T) {
	db := dalgo2memory.NewDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter, ok := db.(dal.Setter)
	if !ok {
		t.Fatal("memory DB does not implement dal.Setter")
	}
	spot := models4togd.NewSpotEntry("spot")
	intent := models4togd.NewIntentEntry("spot", "intent")
	subscription := models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, "spot"), "user")
	for _, record := range []dal.Record{spot.Record, intent.Record, subscription.Record} {
		if err := setter.Set(ctx, record); err != nil {
			t.Fatalf("seed record: %v", err)
		}
	}

	view, err := NewService().GetIntentView(ctx, "user", "intent", "spot")
	if err != nil {
		t.Fatalf("GetIntentView() error = %v", err)
	}
	if view.Intent.ID != "intent" || view.Spot.ID != "spot" || view.Subscription.ID == "" {
		t.Fatalf("GetIntentView() = %#v", view)
	}
}

func TestServiceGetSpotView(t *testing.T) {
	db := dalgo2memory.NewDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter := db.(dal.Setter)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test spot"
	subscription := models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, "spot"), "user")
	user := models4togd.NewUserTogetheredEntry("user")
	for _, record := range []dal.Record{spot.Record, subscription.Record, user.Record} {
		if err := setter.Set(ctx, record); err != nil {
			t.Fatalf("seed record: %v", err)
		}
	}

	view, err := NewService().GetSpotView(ctx, "user", "spot")
	if err != nil {
		t.Fatalf("GetSpotView() error = %v", err)
	}
	if view.Spot.ID != "spot" || view.Subscription.ID == "" || view.User == nil || view.User.ID != "user" {
		t.Fatalf("GetSpotView() = %#v", view)
	}
	intents, err := NewService().LoadUserIntents(ctx, "user", "spot")
	if err != nil {
		t.Fatalf("LoadUserIntents() error = %v", err)
	}
	if len(intents) != 0 {
		t.Fatalf("LoadUserIntents() = %#v, want no plans", intents)
	}
	if _, err = NewService().SetSpotTimezone(ctx, "spot", nil); err == nil {
		t.Fatal("SetSpotTimezone() error = nil, want validation error for nil timezone")
	}
}

func TestServiceRejectsMissingSpotID(t *testing.T) {
	if _, err := NewService().GetSpotView(context.Background(), "user", ""); err == nil {
		t.Fatal("GetSpotView() error = nil, want required spot error")
	}
}
