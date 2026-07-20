// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/integration4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// Service owns Togethered persistence-facing bot operations.  Bot delivery
// receives this interface from executable composition and never resolves a
// Sneat database itself.
type Service interface {
	GetIntentView(context.Context, string, string, string) (IntentView, error)
	GetSpotView(context.Context, string, string) (SpotView, error)
	GetSpotDayView(context.Context, string, string, time.Time) (SpotDayView, error)
	GetUser(context.Context, string) (*models4togd.UserTogetheredEntry, error)
	LoadUserIntents(context.Context, string, string) ([]models4togd.IntentEntry, error)
	SetSpotTimezone(context.Context, string, *time.Location) (models4togd.SpotEntry, error)
	ProcessCardUpdate(context.Context, delayed4togd.CardMessenger, string, string, string, string, delayed4togd.DirtyReason) error
	ProcessIntentCreated(context.Context, string, string) error
	ResolveDisplay(context.Context) (func(string, models4togd.Likelihood) string, error)
}

// IntentView is the complete read model needed to render one intent command.
// It keeps record assembly and not-found semantics in Togethered's backend.
type IntentView struct {
	Intent       models4togd.IntentEntry
	Spot         models4togd.SpotEntry
	Subscription models4togd.SubscriptionEntry
}

// SpotView contains the records required to render a spot and its controls.
type SpotView struct {
	Spot         models4togd.SpotEntry
	Subscription models4togd.SubscriptionEntry
	User         *models4togd.UserTogetheredEntry
}

// SpotDayView contains the records required to render a single spot-day.
type SpotDayView struct {
	Spot         models4togd.SpotEntry
	SpotDay      models4togd.SpotDayEntry
	Subscription models4togd.SubscriptionEntry
}

type service struct{}

func NewService() Service { return service{} }

func (service) GetIntentView(ctx context.Context, userID, intentID, spotID string) (IntentView, error) {
	if spotID == "" {
		return IntentView{}, fmt.Errorf("spot is required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return IntentView{}, err
	}
	view := IntentView{
		Intent:       models4togd.NewIntentEntry(spotID, intentID),
		Spot:         models4togd.NewSpotEntry(spotID),
		Subscription: models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, spotID), userID),
	}
	records := []dal.Record{view.Intent.Record, view.Spot.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return IntentView{}, err
	}
	if err = dal.AnyRecordWithError(records...); err != nil {
		return IntentView{}, err
	}
	return view, nil
}

func (service) GetSpotView(ctx context.Context, userID, spotID string) (SpotView, error) {
	if spotID == "" {
		return SpotView{}, fmt.Errorf("spot is required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return SpotView{}, err
	}
	view := SpotView{
		Spot:         models4togd.NewSpotEntry(spotID),
		Subscription: models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, spotID), userID),
		User:         models4togd.NewUserTogetheredEntry(userID),
	}
	records := []dal.Record{view.Spot.Record, view.Subscription.Record, view.User.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return SpotView{}, err
	}
	if err = dal.AnyRecordWithError(records...); err != nil {
		return SpotView{}, err
	}
	return view, nil
}

func (service) GetSpotDayView(ctx context.Context, userID, spotID string, date time.Time) (SpotDayView, error) {
	if spotID == "" {
		return SpotDayView{}, fmt.Errorf("spot is required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return SpotDayView{}, err
	}
	view := SpotDayView{
		Spot:         models4togd.NewSpotEntry(spotID),
		SpotDay:      models4togd.NewSpotDayEntry(spotID, date),
		Subscription: models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, spotID), userID),
	}
	records := []dal.Record{view.Spot.Record, view.SpotDay.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return SpotDayView{}, err
	}
	if err = dal.AnyRecordWithError(records...); err != nil {
		return SpotDayView{}, err
	}
	return view, nil
}

func (service) GetUser(ctx context.Context, userID string) (*models4togd.UserTogetheredEntry, error) {
	if userID == "" {
		return nil, fmt.Errorf("user is required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return nil, err
	}
	user := models4togd.NewUserTogetheredEntry(userID)
	if err = db.Get(ctx, user.Record); err != nil && !dal.IsNotFound(err) {
		return nil, err
	}
	return user, nil
}

func (service) LoadUserIntents(ctx context.Context, userID, spotID string) ([]models4togd.IntentEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return nil, err
	}
	intents, _, err := f.LoadUserIntents(ctx, 10, userID, spotID)
	return intents, err
}

func (service) SetSpotTimezone(ctx context.Context, spotID string, location *time.Location) (models4togd.SpotEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.SpotEntry{}, err
	}
	return f.SetSpotTimezone(ctx, spotID, location)
}

func (service) ResolveDisplay(ctx context.Context) (func(string, models4togd.Likelihood) string, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return nil, err
	}
	provider := integration4togd.NewUserBriefProvider(db)
	return func(userID string, _ models4togd.Likelihood) string {
		brief, err := provider.GetUserBrief(ctx, userID)
		if err != nil {
			return ""
		}
		return brief.FullName
	}, nil
}

func (service) ProcessCardUpdate(
	ctx context.Context,
	messenger delayed4togd.CardMessenger,
	spotID, platform, groupChatID, date string,
	reason delayed4togd.DirtyReason,
) error {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return err
	}
	resolveDisplay, err := service{}.ResolveDisplay(ctx)
	if err != nil {
		return err
	}
	return delayed4togd.ProcessCardUpdate(ctx, db, messenger, spotID, platform, groupChatID, date, resolveDisplay, reason, time.Now())
}

func (service) ProcessIntentCreated(ctx context.Context, spotID, intentID string) error {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return err
	}
	intent := models4togd.NewIntentEntry(spotID, intentID)
	if err = db.Get(ctx, intent.Record); err != nil {
		if dal.IsNotFound(err) {
			return nil
		}
		return fmt.Errorf("load intent: %w", err)
	}
	if err = delayed4togd.ProcessIntentCreated(ctx, db, integration4togd.NewNotificationSender(), spotID, intentID); err != nil {
		return err
	}
	if intent.Data.Date == "" {
		return nil
	}
	return delayed4togd.MarkCardsDirty(ctx, db, spotID, intent.Data.Date, delayed4togd.ReasonIntentCreated)
}
