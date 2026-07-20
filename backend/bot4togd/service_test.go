// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"errors"
	"testing"
	"time"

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
	date := time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC)
	spotDay := models4togd.NewSpotDayEntry("spot", date)
	for _, record := range []dal.Record{spot.Record, subscription.Record, user.Record, spotDay.Record} {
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
	loadedUser, err := NewService().GetUser(ctx, "user")
	if err != nil {
		t.Fatalf("GetUser() error = %v", err)
	}
	if loadedUser.ID != "user" {
		t.Fatalf("GetUser().ID = %q, want user", loadedUser.ID)
	}
	dayView, err := NewService().GetSpotDayView(ctx, "user", "spot", date)
	if err != nil {
		t.Fatalf("GetSpotDayView() error = %v", err)
	}
	if dayView.Spot.ID != "spot" || dayView.SpotDay.ID == "" || dayView.Subscription.ID == "" {
		t.Fatalf("GetSpotDayView() = %#v", dayView)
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

func TestServiceGetIntentNotificationView(t *testing.T) {
	db := dalgo2memory.NewDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter := db.(dal.Setter)
	spot := models4togd.NewSpotEntry("spot")
	intent := models4togd.NewIntentEntry("spot", "intent")
	user := NewUserEntry("user")
	for _, record := range []dal.Record{spot.Record, intent.Record, user.Record} {
		if err := setter.Set(ctx, record); err != nil {
			t.Fatalf("seed record: %v", err)
		}
	}

	view, err := NewService().GetIntentNotificationView(ctx, "user", "intent", "spot")
	if err != nil {
		t.Fatalf("GetIntentNotificationView() error = %v", err)
	}
	if view.Intent.ID != "intent" || view.Spot.ID != "spot" || view.User.ID != "user" {
		t.Fatalf("GetIntentNotificationView() = %#v", view)
	}
}

func TestServiceOutingUseCases(t *testing.T) {
	db := dalgo2memory.NewDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	service := NewService()
	entry, err := service.CreateOuting(ctx, CreateOutingRequest{SpotID: "spot", OrganizerUserID: "organizer"})
	if err != nil {
		t.Fatalf("CreateOuting() error = %v", err)
	}
	if err = service.AdvanceOutingPhase(ctx, AdvanceOutingPhaseRequest{
		SpotID: "spot", OutingID: entry.ID, OrganizerUserID: "organizer", TargetPhase: models4togd.OutingPhaseVoting,
	}); err != nil {
		t.Fatalf("AdvanceOutingPhase() error = %v", err)
	}
	if err = db.Get(ctx, entry.Record); err != nil {
		t.Fatalf("load advanced outing: %v", err)
	}
	entry.Data.Options = map[string]*models4togd.OutingOption{"option": {Label: "Option"}}
	if err = db.(dal.Setter).Set(ctx, entry.Record); err != nil {
		t.Fatalf("seed outing option: %v", err)
	}
	if err = service.CastOutingVote(ctx, CastOutingVoteRequest{
		SpotID: "spot", OutingID: entry.ID, ParticipantID: "participant", OptionID: "option",
	}); err != nil {
		t.Fatalf("CastOutingVote() error = %v", err)
	}
	if err = service.UpdateOutingParticipation(ctx, UpdateOutingParticipationRequest{
		SpotID: "spot", OutingID: entry.ID, Confirmed: true,
	}); err != nil {
		t.Fatalf("UpdateOutingParticipation() error = %v", err)
	}
	loaded := models4togd.NewOutingEntry("spot", entry.ID)
	if err = db.Get(ctx, loaded.Record); err != nil {
		t.Fatalf("load outing: %v", err)
	}
	if loaded.Data.Votes["participant"] != "option" || loaded.Data.ConfirmedCount != 1 {
		t.Fatalf("outing after service calls = %#v", loaded.Data)
	}
}

func TestServiceRejectsMissingSpotID(t *testing.T) {
	if _, err := NewService().GetIntentView(context.Background(), "user", "intent", ""); err == nil {
		t.Fatal("GetIntentView() error = nil, want required spot error")
	}
	if _, err := NewService().GetUser(context.Background(), ""); err == nil {
		t.Fatal("GetUser() error = nil, want required user error")
	}
	if _, err := NewService().GetSpotView(context.Background(), "user", ""); err == nil {
		t.Fatal("GetSpotView() error = nil, want required spot error")
	}
	if _, err := NewService().GetSpotDayView(context.Background(), "user", "", time.Now()); err == nil {
		t.Fatal("GetSpotDayView() error = nil, want required spot error")
	}
}

func TestServicePropagatesDatabaseResolverError(t *testing.T) {
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, errors.New("database unavailable")
	})
	s := NewService()
	if _, err := s.GetIntentView(ctx, "user", "intent", "spot"); err == nil {
		t.Fatal("GetIntentView() error = nil")
	}
	if _, err := s.GetSpotView(ctx, "user", "spot"); err == nil {
		t.Fatal("GetSpotView() error = nil")
	}
	if _, err := s.GetSpotDayView(ctx, "user", "spot", time.Now()); err == nil {
		t.Fatal("GetSpotDayView() error = nil")
	}
}
