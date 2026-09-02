// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/invitus/facade4invitus"
	"github.com/sneat-co/sneat-core-modules/userus/facade4userus"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/integration4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/random"
)

// Service owns Togethered persistence-facing bot operations.  Bot delivery
// receives this interface from executable composition and never resolves a
// Sneat database itself.
type Service interface {
	ConvoService
	GetIntentView(context.Context, string, string, string) (IntentView, error)
	GetSpotView(context.Context, string, string) (SpotView, error)
	GetSpotDayView(context.Context, string, string, time.Time) (SpotDayView, error)
	GetSpotDays(context.Context, string, time.Time, time.Time) ([]models4togd.SpotDayEntry, error)
	GetIntentNotificationView(context.Context, string, string, string) (IntentNotificationView, error)
	GetUserProfileShareView(context.Context, string, string) (UserProfileShareView, error)
	GetUserProfileView(context.Context, string, string) (UserProfileView, error)
	GetAppUser(context.Context, string) (UserEntry, error)
	SetAppUserTimezone(context.Context, *time.Location) (UserEntry, error)
	AddActivities(context.Context, string, []string) error
	RemoveUserActivity(context.Context, string, string) (*models4togd.UserTogetheredEntry, error)
	CreateSpot(context.Context, string, facade4togd.CreateSpotRequest) (models4togd.SpotEntry, *models4togd.UserTogetheredEntry, error)
	SetFavoriteSpot(context.Context, string, string, bool) (models4togd.SpotEntry, *models4togd.UserTogetheredEntry, error)
	LoadUserPlans(context.Context, string) ([]models4togd.IntentEntry, map[string]models4togd.SpotEntry, error)
	CreateProfileShareInvite(context.Context, ProfileShareInviteRequest) (ProfileShareInvite, error)
	MarkProfileShareInviteSent(context.Context, string, string) error
	GetUser(context.Context, string) (*models4togd.UserTogetheredEntry, error)
	GetFollowView(context.Context, string, models4togd.FollowKind, string) (FollowView, error)
	SetSpotTimezone(context.Context, string, *time.Location) (models4togd.SpotEntry, error)
	ProcessCardUpdate(context.Context, delayed4togd.CardMessenger, string, string, string, string, delayed4togd.DirtyReason) error
	ProcessIntentCreated(context.Context, string, string) error
	ResolveDisplay(context.Context) (func(string, models4togd.Likelihood) string, error)
	GetGroupBindingByChat(context.Context, string, string) (string, error)
	MuteGroup(context.Context, string, string, string) error
	EnsureSpotDayCard(context.Context, string, string, string, time.Time, facade4togd.CardUpdater) error
	CreateOuting(context.Context, CreateOutingRequest) (models4togd.OutingEntry, error)
	CastOutingVote(context.Context, CastOutingVoteRequest) error
	AdvanceOutingPhase(context.Context, AdvanceOutingPhaseRequest) error
	UpdateOutingParticipation(context.Context, UpdateOutingParticipationRequest) error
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

// FollowView contains the acting user's preferences and subscription state.
type FollowView struct {
	User         *models4togd.UserTogetheredEntry
	Subscription models4togd.SubscriptionEntry
}

// IntentNotificationView contains everything the bot needs to render an
// intent-created notification without accessing persistence directly.
type IntentNotificationView struct {
	Intent models4togd.IntentEntry
	Spot   models4togd.SpotEntry
	User   UserEntry
}

// UserProfileShareView contains the profile and sharer records required to
// render an inline profile-share card.
type UserProfileShareView struct {
	ProfileUser    UserEntry
	TogetheredUser *models4togd.UserTogetheredEntry
	SharerUser     UserEntry
}

// UserProfileView contains the profile owner plus the acting user's Togethered
// state and following subscription required by the bot profile screen.
type UserProfileView struct {
	TargetUser     UserEntry
	TogetheredUser *models4togd.UserTogetheredEntry
	Subscription   models4togd.SubscriptionEntry
}

type ProfileShareInviteRequest struct {
	BotCode, RemoteAddr, InlineQueryID, ProfileUserID, SharerUserID, SharerTitle string
}

type ProfileShareInvite struct{ ID, Pin string }

type CreateOutingRequest struct {
	SpotID          string
	OrganizerUserID string
	Bounds          *models4togd.OutingBounds
}

type CastOutingVoteRequest struct {
	SpotID, OutingID, ParticipantID, OptionID string
}

type AdvanceOutingPhaseRequest struct {
	SpotID, OutingID, OrganizerUserID, SelectedOptionID string
	TargetPhase                                         models4togd.OutingPhase
}

// UpdateOutingParticipationRequest describes a single participant response.
// The service owns loading and updating the aggregate count atomically enough
// for the existing facade contract.
type UpdateOutingParticipationRequest struct {
	SpotID, OutingID string
	Confirmed        bool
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
	records := []record.Record{view.Intent.Record, view.Spot.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return IntentView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return IntentView{}, err
	}
	return view, nil
}

func (service) DeleteIntent(ctx context.Context, spotID, intentID string) (string, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return "", err
	}
	intent, err := f.DeleteIntent(ctx, facade4togd.DeleteIntentRequest{SpotID: spotID, IntentID: intentID})
	if err != nil {
		return "", err
	}
	return intent.ID, nil
}

func (service) GetIntentNotificationView(ctx context.Context, userID, intentID, spotID string) (IntentNotificationView, error) {
	if userID == "" || intentID == "" || spotID == "" {
		return IntentNotificationView{}, fmt.Errorf("user, intent, and spot are required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return IntentNotificationView{}, err
	}
	view := IntentNotificationView{
		Intent: models4togd.NewIntentEntry(spotID, intentID),
		Spot:   models4togd.NewSpotEntry(spotID),
		User:   NewUserEntry(userID),
	}
	records := []record.Record{view.Intent.Record, view.Spot.Record, view.User.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return IntentNotificationView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return IntentNotificationView{}, err
	}
	return view, nil
}

func (service) GetUserProfileShareView(ctx context.Context, profileUserID, sharerUserID string) (UserProfileShareView, error) {
	if profileUserID == "" || sharerUserID == "" {
		return UserProfileShareView{}, fmt.Errorf("profile user and sharer are required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return UserProfileShareView{}, err
	}
	view := UserProfileShareView{
		ProfileUser:    NewUserEntry(profileUserID),
		TogetheredUser: models4togd.NewUserTogetheredEntry(profileUserID),
		SharerUser:     NewUserEntry(sharerUserID),
	}
	records := []record.Record{view.ProfileUser.Record, view.TogetheredUser.Record, view.SharerUser.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return UserProfileShareView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return UserProfileShareView{}, err
	}
	return view, nil
}

func (service) GetUserProfileView(ctx context.Context, targetUserID, currentUserID string) (UserProfileView, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return UserProfileView{}, err
	}
	view := UserProfileView{
		TargetUser:     NewUserEntry(targetUserID),
		TogetheredUser: models4togd.NewUserTogetheredEntry(currentUserID),
		Subscription:   models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowUser, targetUserID), currentUserID),
	}
	records := []record.Record{view.TargetUser.Record, view.TogetheredUser.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return UserProfileView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return UserProfileView{}, err
	}
	return view, nil
}

func (service) GetAppUser(ctx context.Context, userID string) (UserEntry, error) {
	if userID == "" {
		return UserEntry{}, fmt.Errorf("user is required")
	}
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return UserEntry{}, err
	}
	entry := NewUserEntry(userID)
	if err = db.Get(ctx, entry.Record); err != nil {
		return UserEntry{}, err
	}
	return entry, nil
}

func (service) SetAppUserTimezone(ctx context.Context, location *time.Location) (UserEntry, error) {
	userCtx, ok := ctx.(facade.ContextWithUser)
	if !ok {
		return UserEntry{}, fmt.Errorf("user-aware context is required")
	}
	return facade4userus.SetUserTimezone(userCtx, location)
}

func (service) AddActivities(ctx context.Context, userID string, activities []string) error {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return err
	}
	return f.AddActivities(ctx, userID, facade4togd.AddActivitiesRequest{Activities: activities})
}

func (service) RemoveUserActivity(ctx context.Context, userID, activityID string) (*models4togd.UserTogetheredEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return nil, err
	}
	return f.RemoveUserActivity(ctx, userID, activityID)
}

func (service) CreateSpot(ctx context.Context, userID string, request facade4togd.CreateSpotRequest) (models4togd.SpotEntry, *models4togd.UserTogetheredEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.SpotEntry{}, nil, err
	}
	return f.CreateSpot(ctx, userID, request)
}

func (service) SetIntent(ctx context.Context, userID string, request facade4togd.SetIntentRequest) (models4togd.IntentEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.IntentEntry{}, err
	}
	return f.SetIntent(ctx, userID, request)
}

func (service) SetFavoriteSpot(ctx context.Context, userID, spotID string, add bool) (models4togd.SpotEntry, *models4togd.UserTogetheredEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.SpotEntry{}, nil, err
	}
	if add {
		return f.AddSpot(ctx, userID, facade4togd.AddSpotToFavoritesRequest{SpotID: spotID})
	}
	spot, user, err := f.RemoveSpotFromFavorites(ctx, userID, facade4togd.RemoveSpotFromFavoritesRequest{SpotID: spotID})
	return spot, &user, err
}

func (service) LoadUserPlans(ctx context.Context, userID string) ([]models4togd.IntentEntry, map[string]models4togd.SpotEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return nil, nil, err
	}
	return f.LoadUserIntents(ctx, 10, userID, "")
}

func (service) CreateProfileShareInvite(ctx context.Context, request ProfileShareInviteRequest) (ProfileShareInvite, error) {
	if request.ProfileUserID == "" || request.SharerUserID == "" {
		return ProfileShareInvite{}, fmt.Errorf("profile user and sharer are required")
	}
	response, err := facade4invitus.CreateMassInvite(facade.NewContextWithUserID(ctx, request.SharerUserID), facade4invitus.CreateMassInviteRequest{
		Invite: InviteDbo{
			Pin:           random.ID(3),
			Status:        InviteStatusSending,
			InlineQueryID: request.InlineQueryID,
			InviteBase: InviteBase{
				Type:        InviteTypeMass,
				Channel:     InviteChannel("telegram"),
				ComposeOnly: true,
				From:        InviteFrom{InviteContact: InviteContact{UserID: request.SharerUserID, Title: request.SharerTitle}},
			},
			Created:    dbmodels.CreatedInfo{Client: dbmodels.RemoteClientInfo{HostOrApp: request.BotCode, RemoteAddr: request.RemoteAddr}},
			TargetType: "user", TargetIDs: []string{request.ProfileUserID}, FromUserID: request.SharerUserID, CreatedAt: time.Now(),
		},
	}, func() dbmodels.RemoteClientInfo {
		// sneat-core-modules v0.68.0 added this argument as the invite's
		// server-recorded audit-trail client info (closes a zero-auth
		// mass-invite minting hole). Return the same value this call site
		// already set on Created.Client above, so behavior is unchanged.
		return dbmodels.RemoteClientInfo{HostOrApp: request.BotCode, RemoteAddr: request.RemoteAddr}
	})
	if err != nil {
		return ProfileShareInvite{}, err
	}
	return ProfileShareInvite{ID: response.Invite.ID, Pin: response.Invite.Data.Pin}, nil
}

func (service) MarkProfileShareInviteSent(ctx context.Context, inviteID, inlineMessageID string) error {
	_, err := facade4invitus.SetInviteStatus(ctx, inviteID, InviteStatusSending, InviteStatusSent, facade4invitus.WithInlineMessageID(inlineMessageID))
	return err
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
	records := []record.Record{view.Spot.Record, view.Subscription.Record, view.User.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return SpotView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return SpotView{}, err
	}
	return view, nil
}

func (service) GetSpot(ctx context.Context, spotID string) (models4togd.SpotEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.SpotEntry{}, err
	}
	return f.GetSpot(ctx, spotID)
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
	records := []record.Record{view.Spot.Record, view.SpotDay.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return SpotDayView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return SpotDayView{}, err
	}
	return view, nil
}

func (service) GetSpotDay(ctx context.Context, spotID string, date time.Time) (models4togd.SpotDayEntry, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.SpotDayEntry{}, err
	}
	return f.GetSpotDay(ctx, spotID, date)
}

func (service) SearchSpotsByTitlePrefix(ctx context.Context, userID, prefix string) ([]facade4togd.SpotMatch, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return nil, err
	}
	return f.SearchSpotsByTitlePrefix(ctx, userID, prefix)
}

func (service) GetSpotDays(ctx context.Context, spotID string, startDate, endDate time.Time) ([]models4togd.SpotDayEntry, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return nil, err
	}
	days := make([]models4togd.SpotDayEntry, 0)
	for date := startDate; date.Before(endDate); date = date.AddDate(0, 0, 1) {
		day := models4togd.NewSpotDayEntry(spotID, date)
		if err = db.Get(ctx, day.Record); err != nil && !record.IsNotFound(err) {
			return nil, err
		}
		days = append(days, day)
	}
	return days, nil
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
	if err = db.Get(ctx, user.Record); err != nil && !record.IsNotFound(err) {
		return nil, err
	}
	return user, nil
}

func (service) GetFollowView(ctx context.Context, userID string, targetKind models4togd.FollowKind, targetID string) (FollowView, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return FollowView{}, err
	}
	view := FollowView{
		User:         models4togd.NewUserTogetheredEntry(userID),
		Subscription: models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(targetKind, targetID), userID),
	}
	records := []record.Record{view.User.Record, view.Subscription.Record}
	if err = db.GetMulti(ctx, records); err != nil {
		return FollowView{}, err
	}
	if err = record.AnyRecordWithError(records...); err != nil {
		return FollowView{}, err
	}
	return view, nil
}

func (service) SetFollowing(ctx context.Context, userID string, request facade4togd.FollowingRequest, follow bool) (facade4togd.SetFollowResult, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return facade4togd.SetFollowResult{}, err
	}
	if follow {
		return f.AddFollows(ctx, userID, request)
	}
	return f.Unfollow(ctx, userID, request)
}

func (service) ListSpotRegulars(ctx context.Context, spotID string) ([]models4togd.RegularActivity, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return nil, err
	}
	return f.ListSpotRegulars(ctx, spotID)
}

func (service) JoinRegular(ctx context.Context, userID, spotID, happeningID string, likelihood models4togd.Likelihood) (models4togd.RegularActivity, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return models4togd.RegularActivity{}, err
	}
	return f.JoinRegular(ctx, userID, spotID, happeningID, likelihood)
}

func (service) SetLiftSignal(ctx context.Context, userID string, request facade4togd.SetLiftSignalRequest) error {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return err
	}
	return f.SetLiftSignal(ctx, userID, request)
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

func (service) GetGroupBindingByChat(ctx context.Context, platform, groupChatID string) (string, error) {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return "", err
	}
	spotID, _, err := f.GetGroupBindingByChat(ctx, platform, groupChatID)
	return spotID, err
}

func (service) MuteGroup(ctx context.Context, userID, platform, groupChatID string) error {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return err
	}
	spotID, _, err := f.GetGroupBindingByChat(ctx, platform, groupChatID)
	if err != nil {
		return err
	}
	return f.BindGroup(ctx, userID, spotID, platform, groupChatID, true)
}

func (service) EnsureSpotDayCard(ctx context.Context, userID, platform, groupChatID string, date time.Time, updater facade4togd.CardUpdater) error {
	f, err := integration4togd.GetFacade(ctx)
	if err != nil {
		return err
	}
	resolveDisplay, err := service{}.ResolveDisplay(ctx)
	if err != nil {
		return err
	}
	_, err = f.EnsureSpotDayCard(ctx, userID, platform, groupChatID, date, resolveDisplay, updater)
	return err
}

func outingFacade(ctx context.Context) (facade4togd.OutingFacade, error) {
	db, err := facade.GetSneatDB(ctx)
	if err != nil {
		return facade4togd.OutingFacade{}, err
	}
	return facade4togd.NewOutingFacade(db, integration4togd.NewPrepayOfferer(), integration4togd.NewAttentionRaiser()), nil
}

func (service) CreateOuting(ctx context.Context, request CreateOutingRequest) (models4togd.OutingEntry, error) {
	f, err := outingFacade(ctx)
	if err != nil {
		return models4togd.OutingEntry{}, err
	}
	return f.CreateOuting(ctx, facade4togd.CreateOutingRequest{
		SpotID: request.SpotID, OrganizerUserID: request.OrganizerUserID, Bounds: request.Bounds,
	})
}

func (service) CastOutingVote(ctx context.Context, request CastOutingVoteRequest) error {
	f, err := outingFacade(ctx)
	if err != nil {
		return err
	}
	return f.CastVote(ctx, facade4togd.CastVoteRequest{
		SpotID: request.SpotID, OutingID: request.OutingID, ParticipantID: request.ParticipantID, OptionID: request.OptionID,
	})
}

func (service) AdvanceOutingPhase(ctx context.Context, request AdvanceOutingPhaseRequest) error {
	f, err := outingFacade(ctx)
	if err != nil {
		return err
	}
	return f.AdvancePhase(ctx, request.OrganizerUserID, facade4togd.AdvancePhaseRequest{
		SpotID: request.SpotID, OutingID: request.OutingID, TargetPhase: request.TargetPhase, SelectedOptionID: request.SelectedOptionID,
	})
}

func (service) UpdateOutingParticipation(ctx context.Context, request UpdateOutingParticipationRequest) error {
	f, err := outingFacade(ctx)
	if err != nil {
		return err
	}
	entry := models4togd.NewOutingEntry(request.SpotID, request.OutingID)
	if err = f.DB().Get(ctx, entry.Record); err != nil {
		return err
	}
	count := entry.Data.ConfirmedCount
	if request.Confirmed {
		count++
	} else if count > 0 {
		count--
	}
	return f.ConfirmParticipation(ctx, facade4togd.ConfirmParticipationRequest{
		SpotID: request.SpotID, OutingID: request.OutingID, ConfirmedCount: count,
	})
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
		if record.IsNotFound(err) {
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
