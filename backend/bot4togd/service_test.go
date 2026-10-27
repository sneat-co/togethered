// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/integration4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/strongoapp/with"
	"go.uber.org/mock/gomock"
)

// newValidUserEntry builds a userus UserDbo that satisfies UserDbo.Validate():
// a person contact (Type/Status/Title) plus the CreatedInfo.Client host its
// Validate also checks. Tests only care that the record exists and reads back
// with the given ID, not its contact details.
func newValidUserEntry(id string) dbo4userus.UserEntry {
	entry := NewUserEntry(id)
	entry.Data.Type = briefs4contactus.ContactTypePerson
	entry.Data.Status = briefs4contactus.ContactStatusActive
	entry.Data.Title = id
	entry.Data.Gender = dbmodels.GenderTypeUndisclosed
	entry.Data.AgeGroup = dbmodels.AgeGroupUndisclosed
	entry.Data.Created.Client.HostOrApp = "test-bot@telegram"
	return entry
}

// newValidIntent builds an IntentDbo that satisfies IntentDbo.Validate() with
// the given spot/user, for tests that only need the record to exist and be
// readable — not to exercise a specific intent field.
func newValidIntent(spotID, userID string) *models4togd.IntentDbo {
	return &models4togd.IntentDbo{
		Date:   "2026-07-14",
		SpotID: spotID,
		UserID: userID,
		CreatedAtField: with.CreatedAtField{
			CreatedAt: time.Now(),
		},
		CreatedOn: "test-bot@telegram",
		IntentBase: models4togd.IntentBase{
			Likelihood:  models4togd.LikelihoodYes,
			TimeArrival: "12:00",
		},
	}
}

// fillValidSubscription sets the fields SubscriptionDbo.Validate() requires
// beyond what NewSubscriptionEntry already sets (UserID/Target): a follow-all
// activities/weekdays subscription plus its created/updated timestamps.
func fillValidSubscription(dbo *models4togd.SubscriptionDbo) {
	dbo.Activities = []string{models4togd.All}
	dbo.Weekdays = []string{models4togd.All}
	dbo.CreatedAt = time.Now()
	dbo.UpdatedAt = time.Now()
}

// The delivery boundary must fail explicitly when executable composition has
// not supplied a database context. This also keeps the no-persistence-in-bot
// guarantee testable without a Telegram adapter.
func TestServiceUsesConfiguredDatabase(t *testing.T) {
	s := NewService()
	db := sneatcoretesting.NewInMemoryTestDB()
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
	intent := models4togd.NewIntentEntry("spot", "intent")
	*intent.Data = *newValidIntent("spot", "user1")
	if err := db.(dal.Setter).Set(ctx, intent.Record); err != nil {
		t.Fatalf("seed intent: %v", err)
	}
	if err := s.ProcessIntentCreated(ctx, "spot", "intent"); err != nil {
		t.Fatalf("ProcessIntentCreated() error = %v for an intent without fan-out data", err)
	}
}

func TestServiceGetIntentView(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter, ok := db.(dal.Setter)
	if !ok {
		t.Fatal("memory DB does not implement dal.Setter")
	}
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test spot"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	intent := models4togd.NewIntentEntry("spot", "intent")
	*intent.Data = *newValidIntent("spot", "user")
	subscription := models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, "spot"), "user")
	fillValidSubscription(subscription.Data)
	for _, record := range []dalrecord.Record{spot.Record, intent.Record, subscription.Record} {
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
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter := db.(dal.Setter)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test spot"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	subscription := models4togd.NewSubscriptionEntry(models4togd.NewFollowTarget(models4togd.FollowSpot, "spot"), "user")
	fillValidSubscription(subscription.Data)
	user := models4togd.NewUserTogetheredEntry("user")
	date := time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC)
	spotDay := models4togd.NewSpotDayEntry("spot", date)
	spotDay.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"user": {
			UserID:     "user",
			UserTitle:  "Test User",
			IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodYes, TimeArrival: "12:00"},
		},
	}
	for _, record := range []dalrecord.Record{spot.Record, subscription.Record, user.Record, spotDay.Record} {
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
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter := db.(dal.Setter)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test spot"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	intent := models4togd.NewIntentEntry("spot", "intent")
	*intent.Data = *newValidIntent("spot", "user")
	user := newValidUserEntry("user")
	for _, record := range []dalrecord.Record{spot.Record, intent.Record, user.Record} {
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

func TestServiceReadAndMutationApplicationPaths(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })
	setter := db.(dal.Setter)
	date := time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC)

	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test park"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	spotDay := models4togd.NewSpotDayEntry("spot", date)
	spotDay.Data.Intents = map[string]*models4togd.SpotDayIntent{
		"user": {
			UserID:     "user",
			UserTitle:  "Test User",
			IntentBase: models4togd.IntentBase{Likelihood: models4togd.LikelihoodYes, TimeArrival: "12:00"},
		},
	}
	user := models4togd.NewUserTogetheredEntry("user")
	user.Data.Spots = map[string]*models4togd.SpotBrief{
		"spot": {SpotBase: models4togd.SpotBase{Title: spot.Data.Title}, IsFavorite: true},
	}
	targetExtension := models4togd.NewUserTogetheredEntry("target")
	appUser := NewUserEntry("user") // deliberately incomplete; see WithoutValidation seed below
	targetUser := newValidUserEntry("target")
	subscription := models4togd.NewSubscriptionEntry(
		models4togd.NewFollowTarget(models4togd.FollowUser, "target"), "user",
	)
	fillValidSubscription(subscription.Data)
	for _, record := range []dalrecord.Record{
		spot.Record, spotDay.Record, user.Record, targetExtension.Record,
		targetUser.Record, subscription.Record,
	} {
		if err := setter.Set(ctx, record); err != nil {
			t.Fatalf("seed record: %v", err)
		}
	}
	// appUser (id "user") is seeded deliberately incomplete — a "legacy" userus
	// UserDbo predating required fields — via dal.WithoutValidation, dalgo's
	// documented escape hatch for "writing a record that is known invalid".
	// dal4userus.RunUserWorkerTx explicitly re-validates the user record after
	// Get (independent of dalgo's own BeforeSave-on-write), which is what the
	// SetAppUserTimezone assertion below exercises; nothing else in this test
	// reads appUser through that validated path.
	if err := dal.WithoutValidation(db.(dal.WriteSession)).Set(ctx, appUser.Record); err != nil {
		t.Fatalf("seed record: %v", err)
	}

	s := NewService()
	if got, err := s.GetAppUser(ctx, "user"); err != nil || got.ID != "user" {
		t.Fatalf("GetAppUser() = %#v, %v", got, err)
	}
	if _, err := s.GetAppUser(ctx, "missing-user"); err == nil {
		t.Fatal("GetAppUser() error = nil for missing user")
	}
	if got, err := s.GetSpot(ctx, "spot"); err != nil || got.ID != "spot" {
		t.Fatalf("GetSpot() = %#v, %v", got, err)
	}
	if got, err := s.GetSpotDay(ctx, "spot", date); err != nil || got.ID == "" {
		t.Fatalf("GetSpotDay() = %#v, %v", got, err)
	}
	if got, err := s.GetSpotDays(ctx, "spot", date, date.AddDate(0, 0, 2)); err != nil || len(got) != 2 {
		t.Fatalf("GetSpotDays() = %#v, %v", got, err)
	}
	if got, err := s.SearchSpotsByTitlePrefix(ctx, "user", "park"); err != nil || len(got) != 1 || got[0].SpotID != "spot" {
		t.Fatalf("SearchSpotsByTitlePrefix() = %#v, %v", got, err)
	}
	if intents, spots, err := s.LoadUserPlans(ctx, "user"); err != nil || len(intents) != 0 || len(spots) != 0 {
		t.Fatalf("LoadUserPlans() = %#v, %#v, %v", intents, spots, err)
	}
	if got, err := s.GetFollowView(ctx, "user", models4togd.FollowUser, "target"); err != nil || got.User == nil || got.Subscription.ID == "" {
		t.Fatalf("GetFollowView() = %#v, %v", got, err)
	}
	if got, err := s.GetUserProfileShareView(ctx, "target", "user"); err != nil || got.ProfileUser.ID != "target" || got.SharerUser.ID != "user" {
		t.Fatalf("GetUserProfileShareView() = %#v, %v", got, err)
	}
	if got, err := s.GetUserProfileView(ctx, "target", "user"); err != nil || got.TargetUser.ID != "target" || got.Subscription.ID == "" {
		t.Fatalf("GetUserProfileView() = %#v, %v", got, err)
	}
	if got, err := s.GetUserProfileView(ctx, "missing-user", "user"); err != nil || got.TargetUser.Record.Exists() {
		t.Fatalf("GetUserProfileView(missing) = %#v, %v", got, err)
	}
	if got, err := s.GetUserProfileShareView(ctx, "missing-user", "user"); err != nil || got.ProfileUser.Record.Exists() {
		t.Fatalf("GetUserProfileShareView(missing) = %#v, %v", got, err)
	}
	if got, err := s.GetFollowView(ctx, "user", models4togd.FollowSpot, "missing-spot"); err != nil || got.Subscription.Record.Exists() {
		t.Fatalf("GetFollowView(missing) = %#v, %v", got, err)
	}
	userCtx := facade.NewContextWithUserID(ctx, "user")
	if _, err := s.SetAppUserTimezone(userCtx, time.UTC); err == nil {
		t.Fatal("SetAppUserTimezone() error = nil for an invalid legacy user fixture")
	}

	if err := s.AddActivities(ctx, "new-user", []string{"walk"}); err != nil {
		t.Fatalf("AddActivities() error = %v", err)
	}
	if got, err := s.RemoveUserActivity(ctx, "new-user", "walk"); err != nil || got == nil || len(got.Data.Activities) != 0 {
		t.Fatalf("RemoveUserActivity() = %#v, %v", got, err)
	}
	if got, err := s.DeleteIntent(ctx, "spot", "missing-intent"); err != nil || got != "missing-intent" {
		t.Fatalf("DeleteIntent() = %q, %v", got, err)
	}
	invite, err := s.CreateProfileShareInvite(ctx, ProfileShareInviteRequest{
		BotCode:       "test-bot",
		RemoteAddr:    "127.0.0.1",
		InlineQueryID: "inline-query",
		ProfileUserID: "target",
		SharerUserID:  "user",
		SharerTitle:   "Test User",
	})
	if err != nil || invite.ID == "" || invite.Pin == "" {
		t.Fatalf("CreateProfileShareInvite() = %#v, %v", invite, err)
	}
	if err := s.MarkProfileShareInviteSent(ctx, invite.ID, "inline-message"); err != nil {
		t.Fatalf("MarkProfileShareInviteSent() error = %v", err)
	}
	if _, _, err := s.CreateSpot(ctx, "user", facade4togd.CreateSpotRequest{}); err == nil {
		t.Fatal("CreateSpot() error = nil for invalid request")
	}
	if _, err := s.SetIntent(ctx, "user", facade4togd.SetIntentRequest{}); err == nil {
		t.Fatal("SetIntent() error = nil for invalid request")
	}
	if _, _, err := s.SetFavoriteSpot(ctx, "user", "spot", true); err != nil {
		t.Fatalf("SetFavoriteSpot(add) error = %v", err)
	}
	if _, _, err := s.SetFavoriteSpot(ctx, "user", "spot", false); err != nil {
		t.Fatalf("SetFavoriteSpot(remove) error = %v", err)
	}

	followRequest := facade4togd.FollowingRequest{
		Target:     models4togd.NewFollowTarget(models4togd.FollowSpot, "spot"),
		Activities: []string{models4togd.All},
	}
	if got, err := s.SetFollowing(ctx, "follower", followRequest, true); err != nil || !got.Subscription.Record.Exists() {
		t.Fatalf("SetFollowing(add) = %#v, %v", got, err)
	}
	if _, err := s.SetFollowing(ctx, "follower", followRequest, false); err != nil {
		t.Fatalf("SetFollowing(remove) error = %v", err)
	}

	if _, err := s.ListSpotRegulars(ctx, "spot"); err == nil {
		t.Fatal("ListSpotRegulars() error = nil without configured schedule store")
	}
	if _, err := s.JoinRegular(ctx, "user", "spot", "happening", models4togd.LikelihoodYes); err == nil {
		t.Fatal("JoinRegular() error = nil without configured schedule store")
	}
	if err := s.SetLiftSignal(ctx, "user", facade4togd.SetLiftSignalRequest{}); err == nil {
		t.Fatal("SetLiftSignal() error = nil for invalid request")
	}
	if err := s.MuteGroup(ctx, "user", "telegram", "missing-chat"); err == nil {
		t.Fatal("MuteGroup() error = nil for missing binding")
	}
	if _, err := s.GetGroupBindingByChat(ctx, "telegram", "missing-chat"); err == nil {
		t.Fatal("GetGroupBindingByChat() error = nil for missing binding")
	}
	if err := s.EnsureSpotDayCard(ctx, "user", "telegram", "missing-chat", date, nil); err == nil {
		t.Fatal("EnsureSpotDayCard() error = nil for missing binding")
	}
}

func TestFacadeConvoServiceDelegates(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()
	setter := db.(dal.Setter)
	spot := models4togd.NewSpotEntry("spot")
	spot.Data.Title = "Test spot"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	if err := setter.Set(ctx, spot.Record); err != nil {
		t.Fatalf("seed spot: %v", err)
	}

	s := NewConvoService(integration4togd.NewFacade(db))
	if got, err := s.GetSpot(ctx, "spot"); err != nil || got.ID != "spot" {
		t.Fatalf("GetSpot() = %#v, %v", got, err)
	}
	if _, err := s.GetSpotDay(ctx, "spot", time.Now()); err != nil {
		t.Fatalf("GetSpotDay() error = %v", err)
	}
	if _, err := s.SearchSpotsByTitlePrefix(ctx, "user", "spot"); err != nil {
		t.Fatalf("SearchSpotsByTitlePrefix() error = %v", err)
	}
	if _, err := s.LoadUserIntents(ctx, "user", "spot"); err != nil {
		t.Fatalf("LoadUserIntents() error = %v", err)
	}
	if got, err := s.DeleteIntent(ctx, "spot", "missing"); err != nil || got != "missing" {
		t.Fatalf("DeleteIntent() = %q, %v", got, err)
	}
	if _, err := s.SetIntent(ctx, "user", facade4togd.SetIntentRequest{}); err == nil {
		t.Fatal("SetIntent() error = nil for invalid request")
	}
	if _, err := s.SetFollowing(ctx, "user", facade4togd.FollowingRequest{}, true); err == nil {
		t.Fatal("SetFollowing(add) error = nil for invalid request")
	}
	if _, err := s.SetFollowing(ctx, "user", facade4togd.FollowingRequest{}, false); err == nil {
		t.Fatal("SetFollowing(remove) error = nil for invalid request")
	}
	if _, err := s.ListSpotRegulars(ctx, "spot"); err == nil {
		t.Fatal("ListSpotRegulars() error = nil without schedule store")
	}
	if _, err := s.JoinRegular(ctx, "user", "spot", "happening", models4togd.LikelihoodYes); err == nil {
		t.Fatal("JoinRegular() error = nil without schedule store")
	}
	if err := s.SetLiftSignal(ctx, "user", facade4togd.SetLiftSignalRequest{}); err == nil {
		t.Fatal("SetLiftSignal() error = nil for invalid request")
	}
}

func TestServiceProcessIntentCreatedPropagatesLoadError(t *testing.T) {
	wantErr := errors.New("load failed")
	ctrl := gomock.NewController(t)
	db := mock_dal.NewMockBackend(ctrl)
	db.EXPECT().Adapter().Return(dal.NewAdapter("memory", "test")).AnyTimes()
	db.EXPECT().Get(gomock.Any(), gomock.Any()).Return(wantErr)
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return dal.NewDB(db), nil
	})

	if err := NewService().ProcessIntentCreated(ctx, "spot", "intent"); !errors.Is(err, wantErr) {
		t.Fatalf("ProcessIntentCreated() error = %v, want %v", err, wantErr)
	}
}

func TestServiceOutingUseCases(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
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
	if err = service.UpdateOutingParticipation(ctx, UpdateOutingParticipationRequest{
		SpotID: "spot", OutingID: entry.ID, Confirmed: false,
	}); err != nil {
		t.Fatalf("UpdateOutingParticipation(unconfirm) error = %v", err)
	}
	if err = db.Get(ctx, loaded.Record); err != nil {
		t.Fatalf("reload unconfirmed outing: %v", err)
	}
	if loaded.Data.ConfirmedCount != 0 {
		t.Fatalf("ConfirmedCount = %d, want 0 after unconfirm", loaded.Data.ConfirmedCount)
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
	if _, err := NewService().GetAppUser(context.Background(), ""); err == nil {
		t.Fatal("GetAppUser() error = nil, want required user error")
	}
	if _, err := NewService().GetIntentNotificationView(context.Background(), "", "intent", "spot"); err == nil {
		t.Fatal("GetIntentNotificationView() error = nil, want required user error")
	}
	if _, err := NewService().GetUserProfileShareView(context.Background(), "", "sharer"); err == nil {
		t.Fatal("GetUserProfileShareView() error = nil, want required profile user error")
	}
	if _, err := NewService().CreateProfileShareInvite(context.Background(), ProfileShareInviteRequest{}); err == nil {
		t.Fatal("CreateProfileShareInvite() error = nil, want required users error")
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

func TestServiceApplicationMethodsPropagateDatabaseResolverError(t *testing.T) {
	wantErr := errors.New("database unavailable")
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, wantErr
	})
	s := NewService()
	assertError := func(name string, err error) {
		t.Helper()
		if !errors.Is(err, wantErr) {
			t.Fatalf("%s error = %v, want %v", name, err, wantErr)
		}
	}

	_, err := s.DeleteIntent(ctx, "spot", "intent")
	assertError("DeleteIntent", err)
	_, err = s.GetIntentNotificationView(ctx, "user", "intent", "spot")
	assertError("GetIntentNotificationView", err)
	_, err = s.GetUserProfileShareView(ctx, "profile", "sharer")
	assertError("GetUserProfileShareView", err)
	_, err = s.GetUserProfileView(ctx, "profile", "user")
	assertError("GetUserProfileView", err)
	_, err = s.GetAppUser(ctx, "user")
	assertError("GetAppUser", err)
	assertError("AddActivities", s.AddActivities(ctx, "user", []string{"walk"}))
	_, err = s.RemoveUserActivity(ctx, "user", "walk")
	assertError("RemoveUserActivity", err)
	_, _, err = s.CreateSpot(ctx, "user", facade4togd.CreateSpotRequest{})
	assertError("CreateSpot", err)
	_, err = s.SetIntent(ctx, "user", facade4togd.SetIntentRequest{})
	assertError("SetIntent", err)
	_, _, err = s.SetFavoriteSpot(ctx, "user", "spot", true)
	assertError("SetFavoriteSpot", err)
	_, _, err = s.LoadUserPlans(ctx, "user")
	assertError("LoadUserPlans", err)
	_, err = s.GetSpot(ctx, "spot")
	assertError("GetSpot", err)
	_, err = s.GetSpotDay(ctx, "spot", time.Now())
	assertError("GetSpotDay", err)
	_, err = s.SearchSpotsByTitlePrefix(ctx, "user", "sp")
	assertError("SearchSpotsByTitlePrefix", err)
	_, err = s.GetSpotDays(ctx, "spot", time.Now(), time.Now().AddDate(0, 0, 1))
	assertError("GetSpotDays", err)
	_, err = s.GetUser(ctx, "user")
	assertError("GetUser", err)
	_, err = s.GetFollowView(ctx, "user", models4togd.FollowSpot, "spot")
	assertError("GetFollowView", err)
	_, err = s.SetFollowing(ctx, "user", facade4togd.FollowingRequest{}, true)
	assertError("SetFollowing", err)
	_, err = s.ListSpotRegulars(ctx, "spot")
	assertError("ListSpotRegulars", err)
	_, err = s.JoinRegular(ctx, "user", "spot", "happening", models4togd.LikelihoodYes)
	assertError("JoinRegular", err)
	assertError("SetLiftSignal", s.SetLiftSignal(ctx, "user", facade4togd.SetLiftSignalRequest{}))
	_, err = s.LoadUserIntents(ctx, "user", "spot")
	assertError("LoadUserIntents", err)
	_, err = s.SetSpotTimezone(ctx, "spot", time.UTC)
	assertError("SetSpotTimezone", err)
	_, err = s.GetGroupBindingByChat(ctx, "telegram", "chat")
	assertError("GetGroupBindingByChat", err)
	assertError("MuteGroup", s.MuteGroup(ctx, "user", "telegram", "chat"))
	assertError("EnsureSpotDayCard", s.EnsureSpotDayCard(ctx, "user", "telegram", "chat", time.Now(), nil))
	_, err = s.CreateOuting(ctx, CreateOutingRequest{SpotID: "spot", OrganizerUserID: "user"})
	assertError("CreateOuting", err)
	assertError("CastOutingVote", s.CastOutingVote(ctx, CastOutingVoteRequest{}))
	assertError("AdvanceOutingPhase", s.AdvanceOutingPhase(ctx, AdvanceOutingPhaseRequest{}))
	assertError("UpdateOutingParticipation", s.UpdateOutingParticipation(ctx, UpdateOutingParticipationRequest{}))
	_, err = s.ResolveDisplay(ctx)
	assertError("ResolveDisplay", err)
	assertError("ProcessCardUpdate", s.ProcessCardUpdate(ctx, nil, "spot", "telegram", "chat", "2026-07-20", delayed4togd.ReasonIntentCreated))
	assertError("ProcessIntentCreated", s.ProcessIntentCreated(ctx, "spot", "intent"))

	if _, err = s.SetAppUserTimezone(context.Background(), time.UTC); err == nil {
		t.Fatal("SetAppUserTimezone() error = nil, want user-aware context error")
	}
}
