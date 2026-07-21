package facade4togd

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/mocks/mock_dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
	"go.uber.org/mock/gomock"
)

// TestAddFollows_ValidationError exercises validation error path.
func TestAddFollows_ValidationError(t *testing.T) {
	f := newMemFacade()
	if _, err := f.AddFollows(context.Background(), "u1", AddFollowRequest{}); err == nil {
		t.Error("expected validation error, got nil")
	}
}

// TestAddFollows_SpotTarget exercises the spot follow path.
func TestAddFollows_SpotTarget(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")

	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	result, err := f.AddFollows(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("AddFollows: %v", err)
	}
	if result.Subscription.ID == "" {
		t.Error("expected subscription entry")
	}
}

// TestUnfollow_SpotTarget exercises the unfollow path (after first adding a follow).
func TestUnfollow_SpotTarget(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")

	target := models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"}

	if _, err := f.AddFollows(context.Background(), "u1", AddFollowRequest{Target: target, Activities: []string{"run"}}); err != nil {
		t.Fatalf("AddFollows: %v", err)
	}

	result, err := f.Unfollow(context.Background(), "u1", UnfollowRequest{
		Target:     target,
		Activities: []string{"run"},
	})
	if err != nil {
		t.Fatalf("Unfollow: %v", err)
	}
	_ = result
}

// TestAddFollows_UserTarget exercises the user follow path: the followed user
// is resolved via the UserBriefProvider port and the subscription is stored
// under the FOLLOWED user's subtree.
func TestAddFollows_UserTarget(t *testing.T) {
	f := newMemFacade()
	f.users.briefs["u2"] = UserBrief{FullName: "User Two"}

	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowUser, ID: "u2"},
		Activities: []string{"run"},
	}
	result, err := f.AddFollows(context.Background(), "u1", req)
	if err != nil {
		t.Fatalf("AddFollows user target: %v", err)
	}
	if result.TargetUser == nil || result.TargetUser.FullName != "User Two" {
		t.Errorf("TargetUser = %+v, want User Two brief", result.TargetUser)
	}
	if s := result.Subscription.Key.String(); s != "users/u2/ext/togethered/subscriptions/user=u2&uid=u1" {
		t.Errorf("subscription key = %q", s)
	}
}

// TestAddFollows_UserTargetNotFound exercises the user-not-found path via the port.
func TestAddFollows_UserTargetNotFound(t *testing.T) {
	f := newMemFacade()
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowUser, ID: "missing-user"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error for missing followed user, got nil")
	}
}

// TestAddFollows_LocationTarget exercises the FollowLocation error path.
func TestAddFollows_LocationTarget(t *testing.T) {
	f := newMemFacade()
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowLocation, ID: "loc1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error for FollowLocation, got nil")
	}
}

// TestAddFollows_UnknownTarget exercises the default/unknown target error path.
func TestAddFollows_UnknownTarget(t *testing.T) {
	f := newMemFacade()
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: "unknown", ID: "id1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error for unknown target, got nil")
	}
}

// TestAddFollows_DeleteSubscription exercises the delete branch (subscription becomes empty).
func TestAddFollows_DeleteSubscription(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "sp1", "Spot")

	target := models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"}

	if _, err := f.AddFollows(context.Background(), "u1", AddFollowRequest{Target: target, Activities: []string{"run"}}); err != nil {
		t.Fatalf("AddFollows: %v", err)
	}

	result, err := f.Unfollow(context.Background(), "u1", UnfollowRequest{
		Target:     target,
		Activities: []string{models4togd.All},
	})
	if err != nil {
		t.Fatalf("Unfollow (delete subscription): %v", err)
	}
	if !result.IsAllAction {
		t.Error("expected IsAllAction for '*' unfollow")
	}
}

// ---- mock error branches ----

func TestAddFollowsTxWorker_GetSubscriptionError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r) // spot found
				return nil
			}
			return errors.New("subscription get error")
		}).Times(2)

	f := newMockTxFacade(t, mockTx)
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Get(subscription), got nil")
	}
}

func TestUnfollowTxWorker_DeleteError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r) // spot found
				return nil
			}
			// subscription: found with a single activity to be removed
			markFound(r)
			if dbo, ok := r.Data().(*models4togd.SubscriptionDbo); ok {
				dbo.UserID = "u1"
				dbo.Target = "spot=sp1"
				dbo.Activities = []string{"run"}
				dbo.Weekdays = []string{models4togd.All}
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Delete(gomock.Any(), gomock.Any()).Return(errors.New("delete error"))

	f := newMockTxFacade(t, mockTx)
	req := UnfollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	if _, err := f.Unfollow(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Delete(subscription), got nil")
	}
}

func TestAddFollowsTxWorker_UpdateError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r) // spot found
				return nil
			}
			// subscription: exists with other activity
			markFound(r)
			if dbo, ok := r.Data().(*models4togd.SubscriptionDbo); ok {
				dbo.UserID = "u1"
				dbo.Target = "spot=sp1"
				dbo.Activities = []string{"swim"}
				dbo.Weekdays = []string{models4togd.All}
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update error"))

	f := newMockTxFacade(t, mockTx)
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Update(subscription), got nil")
	}
}

func TestAddFollowsTxWorker_InsertError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r) // spot found
				return nil
			}
			markNotFound(r) // subscription: new
			return record.ErrRecordNotFound
		}).Times(2)
	mockTx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert error"))

	f := newMockTxFacade(t, mockTx)
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err == nil {
		t.Error("expected error from Insert(subscription), got nil")
	}
}

// TestAddFollowsTxWorker_WeekdaysUpdate covers the branch that back-fills
// weekdays=["*"] on an existing subscription without weekdays.
func TestAddFollowsTxWorker_WeekdaysUpdate(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)

	seq := 0
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ context.Context, r record.Record) error {
			seq++
			if seq == 1 {
				markFound(r)
				return nil
			}
			markFound(r)
			if dbo, ok := r.Data().(*models4togd.SubscriptionDbo); ok {
				dbo.UserID = "u1"
				dbo.Target = "spot=sp1"
				dbo.Activities = []string{"swim"}
				dbo.Weekdays = nil // triggers the weekdays back-fill branch
			}
			return nil
		}).Times(2)
	mockTx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(nil)

	f := newMockTxFacade(t, mockTx)
	req := AddFollowRequest{
		Target:     models4togd.FollowTarget{Kind: models4togd.FollowSpot, ID: "sp1"},
		Activities: []string{"run"},
	}
	if _, err := f.AddFollows(context.Background(), "u1", req); err != nil {
		t.Fatalf("AddFollows (weekdays update): %v", err)
	}
}
