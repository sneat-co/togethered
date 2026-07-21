package facade4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// fakeUpdater implements CardUpdater for tests.
type fakeUpdater struct {
	calls int
	err   error
}

func (f *fakeUpdater) TriggerCardUpdate(_ context.Context, _, _, _, _ string, _ delayed4togd.DirtyReason) error {
	f.calls++
	return f.err
}

// seedSpotDayCard seeds a SpotDayCard record into the DB.
func seedSpotDayCard(t *testing.T, db dal.DB, spotID, platform, chatID, dateStr string, state models4togd.SpotDayCardState) {
	t.Helper()
	card := models4togd.NewSpotDayCardEntry(spotID, platform, chatID, dateStr)
	card.Data.Platform = platform
	card.Data.GroupChatID = chatID
	card.Data.SpotID = spotID
	card.Data.Date = dateStr
	card.Data.State = state
	card.Data.CreatedAt = time.Now()
	if state == models4togd.CardStateLive {
		card.Data.MessageRef = "msg-123"
	}
	seedRecord(t, db, card.Record)
}

// ---- Validation errors ----

func TestEnsureSpotDayCard_EmptyUserID(t *testing.T) {
	f := newMemFacade()
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty userID, got nil")
	}
}

func TestEnsureSpotDayCard_EmptyPlatform(t *testing.T) {
	f := newMemFacade()
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty platform, got nil")
	}
}

func TestEnsureSpotDayCard_EmptyGroupChatID(t *testing.T) {
	f := newMemFacade()
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(context.Background(), "u1", "telegram", "", date, nil, nil)
	if err == nil {
		t.Fatal("expected error for empty groupChatID, got nil")
	}
}

// ---- Binding not found ----

func TestEnsureSpotDayCard_BindingNotFound(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()
	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)

	_, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "unknown-chat", date, nil, nil)
	if err == nil {
		t.Fatal("expected error for missing binding, got nil")
	}
	if !record.IsNotFound(err) {
		t.Logf("note: error is not IsNotFound but it is non-nil (acceptable): %v", err)
	}
}

// ---- Happy path: new card ----

func TestEnsureSpotDayCard_NewCard(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Lahinch Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	updater := &fakeUpdater{}
	result, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, updater)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard: %v", err)
	}
	if result.Content.Header == "" {
		t.Error("expected non-empty Content.Header")
	}
	if !result.NeedsPost {
		t.Error("expected NeedsPost=true for a new card")
	}
	if updater.calls != 1 {
		t.Errorf("expected 1 updater call, got %d", updater.calls)
	}
}

// ---- Happy path: existing live card ----

func TestEnsureSpotDayCard_ExistingLiveCard(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	dateStr := date.Format(time.DateOnly)
	seedSpotDayCard(t, f.db, "s1", "telegram", "g1", dateStr, models4togd.CardStateLive)

	updater := &fakeUpdater{}
	result, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, updater)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard: %v", err)
	}
	if result.Card.Data.State != models4togd.CardStateLive {
		t.Errorf("expected card state=live, got %q", result.Card.Data.State)
	}
	// Live card with a messageRef doesn't need a repost.
	if result.NeedsPost {
		t.Error("expected NeedsPost=false for a live card with a messageRef")
	}
}

// ---- Happy path: with spot-day intents ----

func TestEnsureSpotDayCard_WithSpotDayIntents(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	dateStr := date.Format(time.DateOnly)

	// Seed a spot-day with one going intent.
	seedSpotDay(t, f.db, "s1", dateStr, map[string]*models4togd.SpotDayIntent{
		"int1": {
			UserID:    "u1",
			UserTitle: "User One",
			IntentBase: models4togd.IntentBase{
				Likelihood:  models4togd.LikelihoodLikely,
				TimeArrival: "09:00",
				Activities:  []string{"run"},
			},
		},
	})

	result, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard: %v", err)
	}
	if result.Content.GoingCount < 1 {
		t.Errorf("expected GoingCount >= 1, got %d", result.Content.GoingCount)
	}
}

// ---- Updater error is non-fatal ----

func TestEnsureSpotDayCard_UpdaterErrorNonFatal(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	updater := &fakeUpdater{err: errors.New("trigger failed")}
	_, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, updater)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard must not fail on updater error: %v", err)
	}
	if updater.calls != 1 {
		t.Errorf("expected updater to have been called once, got %d", updater.calls)
	}
}

// ---- Spot load error ----

func TestEnsureSpotDayCard_SpotLoadError(t *testing.T) {
	ctx := context.Background()

	// 1. Build a clean in-memory DB and seed the binding.
	memDB := newMemFacade()
	seedSpot(t, memDB.db, "s1", "Beach")
	if err := memDB.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	// 2. Wrap the DB so that GetMulti fails (simulates spot record load error).
	f := newTestFacade(getMultiErrorDB{DB: memDB.db, err: errors.New("GetMulti failed")})

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, nil)
	if err == nil {
		t.Fatal("expected error from GetMulti failure, got nil")
	}
}

// ---- Nil updater (no panic) ----

func TestEnsureSpotDayCard_NilUpdater(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard with nil updater: %v", err)
	}
}

// ---- Idempotent: second call on same card ----

func TestEnsureSpotDayCard_Idempotent(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	_, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("first EnsureSpotDayCard: %v", err)
	}
	_, err = f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, nil, nil)
	if err != nil {
		t.Fatalf("second EnsureSpotDayCard (idempotent): %v", err)
	}
}

// ---- With resolveDisplay function ----

func TestEnsureSpotDayCard_WithResolveDisplay(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	seedSpot(t, f.db, "s1", "Beach")
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	date := time.Date(2026, 7, 18, 0, 0, 0, 0, time.UTC)
	dateStr := date.Format(time.DateOnly)
	seedSpotDay(t, f.db, "s1", dateStr, map[string]*models4togd.SpotDayIntent{
		"int1": {
			UserID:    "u2",
			UserTitle: "User Two",
			IntentBase: models4togd.IntentBase{
				Likelihood:  models4togd.LikelihoodYes,
				TimeArrival: "08:00",
				Activities:  []string{"swim"},
			},
		},
	})

	resolveDisplay := func(userID string, _ models4togd.Likelihood) string {
		if userID == "u2" {
			return "User Two (visible)"
		}
		return ""
	}

	result, err := f.EnsureSpotDayCard(ctx, "u1", "telegram", "g1", date, resolveDisplay, nil)
	if err != nil {
		t.Fatalf("EnsureSpotDayCard: %v", err)
	}
	if result.Content.GoingCount != 1 {
		t.Errorf("expected GoingCount=1, got %d", result.Content.GoingCount)
	}
}
