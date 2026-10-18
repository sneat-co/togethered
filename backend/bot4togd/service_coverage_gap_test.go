// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/invitus/dbo4invitus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/strongoapp/person"
)

type failingGetMultiDB struct {
	dal.DB
	getMultiErr error
}

func (d failingGetMultiDB) GetMulti(ctx context.Context, records []dalrecord.Record) error {
	if d.getMultiErr != nil {
		return d.getMultiErr
	}
	return d.DB.GetMulti(ctx, records)
}

type recordErrorGetMultiDB struct {
	dal.DB
}

func (d recordErrorGetMultiDB) GetMulti(ctx context.Context, records []dalrecord.Record) error {
	if err := d.DB.GetMulti(ctx, records); err != nil {
		return err
	}
	if len(records) > 0 {
		records[0].SetError(errors.New("injected record error"))
	}
	return nil
}

type failingGetDB struct {
	dal.DB
	getErr error
}

func (d failingGetDB) Get(ctx context.Context, record dalrecord.Record) error {
	if d.getErr != nil {
		return d.getErr
	}
	return d.DB.Get(ctx, record)
}

func TestService_GetViews_CoverageGaps(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	s := NewService()
	wantErr := errors.New("simulated failure")

	failMultiCtx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return failingGetMultiDB{DB: memDB, getMultiErr: wantErr}, nil
	})
	recErrMultiCtx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return recordErrorGetMultiDB{DB: memDB}, nil
	})
	failGetCtx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return failingGetDB{DB: memDB, getErr: wantErr}, nil
	})

	// 1. GetIntentView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetIntentView(failMultiCtx, "u1", "int1", "sp1"); err == nil {
		t.Fatal("GetIntentView expected GetMulti error, got nil")
	}
	if _, err := s.GetIntentView(recErrMultiCtx, "u1", "int1", "sp1"); err == nil {
		t.Fatal("GetIntentView expected AnyRecordWithError error, got nil")
	}

	// 2. GetIntentNotificationView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetIntentNotificationView(failMultiCtx, "u1", "int1", "sp1"); err == nil {
		t.Fatal("GetIntentNotificationView expected GetMulti error, got nil")
	}
	if _, err := s.GetIntentNotificationView(recErrMultiCtx, "u1", "int1", "sp1"); err == nil {
		t.Fatal("GetIntentNotificationView expected AnyRecordWithError error, got nil")
	}

	// 3. GetUserProfileShareView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetUserProfileShareView(failMultiCtx, "u1", "u2"); err == nil {
		t.Fatal("GetUserProfileShareView expected GetMulti error, got nil")
	}
	if _, err := s.GetUserProfileShareView(recErrMultiCtx, "u1", "u2"); err == nil {
		t.Fatal("GetUserProfileShareView expected AnyRecordWithError error, got nil")
	}

	// 4. GetUserProfileView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetUserProfileView(failMultiCtx, "u1", "u2"); err == nil {
		t.Fatal("GetUserProfileView expected GetMulti error, got nil")
	}
	if _, err := s.GetUserProfileView(recErrMultiCtx, "u1", "u2"); err == nil {
		t.Fatal("GetUserProfileView expected AnyRecordWithError error, got nil")
	}

	// 5. GetSpotView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetSpotView(failMultiCtx, "u1", "sp1"); err == nil {
		t.Fatal("GetSpotView expected GetMulti error, got nil")
	}
	if _, err := s.GetSpotView(recErrMultiCtx, "u1", "sp1"); err == nil {
		t.Fatal("GetSpotView expected AnyRecordWithError error, got nil")
	}

	// 6. GetSpotDayView: db.GetMulti err & AnyRecordWithError err
	now := time.Now()
	if _, err := s.GetSpotDayView(failMultiCtx, "u1", "sp1", now); err == nil {
		t.Fatal("GetSpotDayView expected GetMulti error, got nil")
	}
	if _, err := s.GetSpotDayView(recErrMultiCtx, "u1", "sp1", now); err == nil {
		t.Fatal("GetSpotDayView expected AnyRecordWithError error, got nil")
	}

	// 7. GetFollowView: db.GetMulti err & AnyRecordWithError err
	if _, err := s.GetFollowView(failMultiCtx, "u1", models4togd.FollowSpot, "sp1"); err == nil {
		t.Fatal("GetFollowView expected GetMulti error, got nil")
	}
	if _, err := s.GetFollowView(recErrMultiCtx, "u1", models4togd.FollowSpot, "sp1"); err == nil {
		t.Fatal("GetFollowView expected AnyRecordWithError error, got nil")
	}

	// 8. GetSpotDays: db.Get err
	if _, err := s.GetSpotDays(failGetCtx, "sp1", now, now.AddDate(0, 0, 1)); err == nil {
		t.Fatal("GetSpotDays expected Get error, got nil")
	}

	// 9. GetUser: db.Get err
	if _, err := s.GetUser(failGetCtx, "u1"); err == nil {
		t.Fatal("GetUser expected Get error, got nil")
	}
}

func TestService_DeleteIntent_Error(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return memDB, nil })
	s := NewService()
	// spotID == "" causes f.DeleteIntent validation to fail
	if _, err := s.DeleteIntent(ctx, "", "int1"); err == nil {
		t.Fatal("DeleteIntent expected error for empty spotID, got nil")
	}
}

func TestService_CreateProfileShareInvite_CreateInviteError(t *testing.T) {
	s := NewService()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return nil, errors.New("db provider failure")
	})
	req := ProfileShareInviteRequest{
		BotCode:       "test-bot",
		RemoteAddr:    "127.0.0.1",
		InlineQueryID: "q1",
		ProfileUserID: "target",
		SharerUserID:  "user",
		SharerTitle:   "Sharer",
	}
	if _, err := s.CreateProfileShareInvite(ctx, req); err == nil {
		t.Fatal("CreateProfileShareInvite expected error, got nil")
	}
}

func TestService_MuteGroup_Success(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	setter := db.(dal.Setter)
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })

	// Seed reverse binding
	reverse := models4togd.NewGroupChatBindingEntry("telegram", "chat1")
	reverse.Data.SpotID = "sp1"
	reverse.Data.Platform = "telegram"
	reverse.Data.GroupChatID = "chat1"
	if err := setter.Set(ctx, reverse.Record); err != nil {
		t.Fatalf("seed reverse: %v", err)
	}

	// Seed forward binding
	forward := models4togd.NewGroupBindingEntry("sp1", "telegram", "chat1")
	forward.Data.SpotID = "sp1"
	forward.Data.Platform = "telegram"
	forward.Data.GroupChatID = "chat1"
	forward.Data.CreatedBy = "u1"
	forward.Data.CreatedAt = time.Now()
	if err := setter.Set(ctx, forward.Record); err != nil {
		t.Fatalf("seed forward: %v", err)
	}

	// Seed spot
	spot := models4togd.NewSpotEntry("sp1")
	spot.Data.Title = "Spot 1"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	if err := setter.Set(ctx, spot.Record); err != nil {
		t.Fatalf("seed spot: %v", err)
	}

	s := NewService()
	if err := s.MuteGroup(ctx, "u1", "telegram", "chat1"); err != nil {
		t.Fatalf("MuteGroup() unexpected error = %v", err)
	}
}

func TestService_EnsureSpotDayCard_ResolveDisplayError(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	var call int
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		call++
		if call == 1 {
			// First call from GetFacade succeeds
			return memDB, nil
		}
		// Second call from ResolveDisplay fails
		return nil, errors.New("db failure on ResolveDisplay")
	})

	s := NewService()
	err := s.EnsureSpotDayCard(ctx, "u1", "telegram", "chat1", time.Now(), nil)
	if err == nil {
		t.Fatal("EnsureSpotDayCard expected error from ResolveDisplay, got nil")
	}
}

func TestService_UpdateOutingParticipation_GetError(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		return failingGetDB{DB: memDB, getErr: errors.New("outing get failure")}, nil
	})

	s := NewService()
	req := UpdateOutingParticipationRequest{SpotID: "sp1", OutingID: "o1", Confirmed: true}
	if err := s.UpdateOutingParticipation(ctx, req); err == nil {
		t.Fatal("UpdateOutingParticipation expected Get error, got nil")
	}
}

func TestService_ResolveDisplay_Success(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	setter := db.(dal.Setter)
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })

	user := newValidUserEntry("u1")
	user.Data.Names = &person.NameFields{FirstName: "Alice", LastName: "Smith"}
	if err := setter.Set(ctx, user.Record); err != nil {
		t.Fatalf("seed user: %v", err)
	}

	s := NewService()
	fn, err := s.ResolveDisplay(ctx)
	if err != nil {
		t.Fatalf("ResolveDisplay error: %v", err)
	}
	name := fn("u1", models4togd.LikelihoodYes)
	if name != "Alice Smith" {
		t.Errorf("ResolveDisplay got %q, want 'Alice Smith'", name)
	}
}

func TestService_ProcessCardUpdate_ResolveDisplayError(t *testing.T) {
	memDB := sneatcoretesting.NewInMemoryTestDB()
	var call int
	ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) {
		call++
		if call == 1 {
			return memDB, nil
		}
		return nil, errors.New("db failure on ResolveDisplay")
	})

	s := NewService()
	err := s.ProcessCardUpdate(ctx, nil, "sp1", "telegram", "chat1", "2026-08-01", delayed4togd.ReasonIntentCreated)
	if err == nil {
		t.Fatal("ProcessCardUpdate expected ResolveDisplay error, got nil")
	}
}

func TestService_ProcessIntentCreated_Branches(t *testing.T) {
	// Branch 1: intent.Data.Date == "" -> returns nil (line 666)
	{
		db := sneatcoretesting.NewInMemoryTestDB()
		ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return db, nil })

		intent := models4togd.NewIntentEntry("sp1", "intNoDate")
		intent.Data.SpotID = "sp1"
		intent.Data.UserID = "u1"
		intent.Data.Date = ""
		intent.Data.CreatedOn = "test"
		intent.Data.CreatedAt = time.Now()
		intent.Data.Likelihood = models4togd.LikelihoodNo
		if err := dal.WithoutValidation(db.(dal.WriteSession)).Set(ctx, intent.Record); err != nil {
			t.Fatalf("seed intent: %v", err)
		}

		s := NewService()
		if err := s.ProcessIntentCreated(ctx, "sp1", "intNoDate"); err != nil {
			t.Fatalf("ProcessIntentCreated expected nil for empty date, got: %v", err)
		}
	}

	// Branch 2: delayed4togd.ProcessIntentCreated returns error -> line 663
	{
		db := sneatcoretesting.NewInMemoryTestDB()
		setter := db.(dal.Setter)

		intent := models4togd.NewIntentEntry("sp1", "intWithDate")
		intent.Data.SpotID = "sp1"
		intent.Data.UserID = "u1"
		intent.Data.Date = "2026-08-01"
		intent.Data.CreatedOn = "test"
		intent.Data.CreatedAt = time.Now()
		intent.Data.Likelihood = models4togd.LikelihoodYes
		intent.Data.TimeArrival = "10:00"
		if err := setter.Set(context.Background(), intent.Record); err != nil {
			t.Fatalf("seed intent: %v", err)
		}

		failDB := &callCountingGetDB{DB: db}
		ctx := facade.WithSneatDBProvider(context.Background(), func(context.Context) (dal.DB, error) { return failDB, nil })

		s := NewService()
		if err := s.ProcessIntentCreated(ctx, "sp1", "intWithDate"); err == nil {
			t.Fatal("ProcessIntentCreated expected error when delayed4togd.ProcessIntentCreated fails, got nil")
		}
	}
}

type callCountingGetDB struct {
	dal.DB
	getCallCount int
}

func (d *callCountingGetDB) Get(ctx context.Context, record dalrecord.Record) error {
	d.getCallCount++
	if d.getCallCount == 2 {
		return errors.New("simulated error on second Get")
	}
	return d.DB.Get(ctx, record)
}

// Ensure unused imports don't trigger compiler warnings
var _ = dbo4invitus.InviteStatusSent
var _ = dbo4userus.UserDbo{}
var _ = facade4togd.DeleteIntentRequest{}
