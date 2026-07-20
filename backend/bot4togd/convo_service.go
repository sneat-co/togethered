// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"time"

	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ConvoService is the capability-narrow application boundary used by
// conversational delivery. DALgo entry envelopes are valid return data; the
// database/query/transaction capability remains inside the backend.
type ConvoService interface {
	GetSpot(context.Context, string) (models4togd.SpotEntry, error)
	GetSpotDay(context.Context, string, time.Time) (models4togd.SpotDayEntry, error)
	SearchSpotsByTitlePrefix(context.Context, string, string) ([]facade4togd.SpotMatch, error)
	LoadUserIntents(context.Context, string, string) ([]models4togd.IntentEntry, error)
	DeleteIntent(context.Context, string, string) (string, error)
	SetIntent(context.Context, string, facade4togd.SetIntentRequest) (models4togd.IntentEntry, error)
	SetFollowing(context.Context, string, facade4togd.FollowingRequest, bool) (facade4togd.SetFollowResult, error)
	ListSpotRegulars(context.Context, string) ([]models4togd.RegularActivity, error)
	JoinRegular(context.Context, string, string, string, models4togd.Likelihood) (models4togd.RegularActivity, error)
	SetLiftSignal(context.Context, string, facade4togd.SetLiftSignalRequest) error
}

// NewConvoService adapts an already-composed Togethered facade for integration
// tests or alternative hosts without exposing the facade itself to delivery.
func NewConvoService(f facade4togd.Facade) ConvoService { return facadeConvoService{f: f} }

type facadeConvoService struct{ f facade4togd.Facade }

func (s facadeConvoService) GetSpot(ctx context.Context, id string) (models4togd.SpotEntry, error) {
	return s.f.GetSpot(ctx, id)
}

func (s facadeConvoService) GetSpotDay(ctx context.Context, spotID string, date time.Time) (models4togd.SpotDayEntry, error) {
	return s.f.GetSpotDay(ctx, spotID, date)
}

func (s facadeConvoService) SearchSpotsByTitlePrefix(ctx context.Context, userID, prefix string) ([]facade4togd.SpotMatch, error) {
	return s.f.SearchSpotsByTitlePrefix(ctx, userID, prefix)
}

func (s facadeConvoService) LoadUserIntents(ctx context.Context, userID, spotID string) ([]models4togd.IntentEntry, error) {
	intents, _, err := s.f.LoadUserIntents(ctx, 10, userID, spotID)
	return intents, err
}

func (s facadeConvoService) DeleteIntent(ctx context.Context, spotID, intentID string) (string, error) {
	intent, err := s.f.DeleteIntent(ctx, facade4togd.DeleteIntentRequest{SpotID: spotID, IntentID: intentID})
	return intent.ID, err
}

func (s facadeConvoService) SetIntent(ctx context.Context, userID string, request facade4togd.SetIntentRequest) (models4togd.IntentEntry, error) {
	return s.f.SetIntent(ctx, userID, request)
}

func (s facadeConvoService) SetFollowing(ctx context.Context, userID string, request facade4togd.FollowingRequest, follow bool) (facade4togd.SetFollowResult, error) {
	if follow {
		return s.f.AddFollows(ctx, userID, request)
	}
	return s.f.Unfollow(ctx, userID, request)
}

func (s facadeConvoService) ListSpotRegulars(ctx context.Context, spotID string) ([]models4togd.RegularActivity, error) {
	return s.f.ListSpotRegulars(ctx, spotID)
}

func (s facadeConvoService) JoinRegular(ctx context.Context, userID, spotID, happeningID string, likelihood models4togd.Likelihood) (models4togd.RegularActivity, error) {
	return s.f.JoinRegular(ctx, userID, spotID, happeningID, likelihood)
}

func (s facadeConvoService) SetLiftSignal(ctx context.Context, userID string, request facade4togd.SetLiftSignalRequest) error {
	return s.f.SetLiftSignal(ctx, userID, request)
}
