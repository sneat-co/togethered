package facade4togd

import (
	"context"
	"errors"
	"testing"

	"github.com/dal-go/dalgo/mocks/mock_dal"
	"go.uber.org/mock/gomock"
)

// TestAddActivities_Success exercises AddActivities with a pre-seeded userExt record.
func TestAddActivities_Success(t *testing.T) {
	f := newMemFacade()
	seedTogdUser(t, f.db, "u1")
	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err != nil {
		t.Fatalf("AddActivities: %v", err)
	}
}

// TestAddActivities_NewUserExt exercises the insert path (no pre-seeded record).
func TestAddActivities_NewUserExt(t *testing.T) {
	f := newMemFacade()
	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err != nil {
		t.Fatalf("AddActivities (new user ext): %v", err)
	}
}

// TestAddActivities_Duplicate exercises the duplicate-activity no-op branch.
func TestAddActivities_Duplicate(t *testing.T) {
	f := newMemFacade()
	seedTogdUser(t, f.db, "u1")
	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err != nil {
		t.Fatalf("first AddActivities: %v", err)
	}
	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err != nil {
		t.Fatalf("second AddActivities (duplicate): %v", err)
	}
}

// TestRemoveUserActivity_NotPresent exercises the activity-not-present no-op branch.
func TestRemoveUserActivity_NotPresent(t *testing.T) {
	f := newMemFacade()
	seedTogdUser(t, f.db, "u1")
	if _, err := f.RemoveUserActivity(context.Background(), "u1", "run"); err != nil {
		t.Fatalf("RemoveUserActivity (not present): %v", err)
	}
}

// TestRemoveUserActivity_Present exercises the remove activity path.
func TestRemoveUserActivity_Present(t *testing.T) {
	f := newMemFacade()
	seedTogdUser(t, f.db, "u1")

	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err != nil {
		t.Fatalf("AddActivities: %v", err)
	}
	if _, err := f.RemoveUserActivity(context.Background(), "u1", "run"); err != nil {
		t.Fatalf("RemoveUserActivity (present): %v", err)
	}
}

// TestAddActivities_GetError exercises the tx.Get error branch.
func TestAddActivities_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))

	f := newMockTxFacade(t, mockTx)
	if err := f.AddActivities(context.Background(), "u1", AddActivitiesRequest{Activities: []string{"run"}}); err == nil {
		t.Error("expected error from Get(userExt), got nil")
	}
}

// TestRemoveUserActivity_GetError exercises the tx.Get error branch.
func TestRemoveUserActivity_GetError(t *testing.T) {
	ctrl := gomock.NewController(t)
	mockTx := mock_dal.NewMockReadwriteTransaction(ctrl)
	mockTx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("get error"))

	f := newMockTxFacade(t, mockTx)
	if _, err := f.RemoveUserActivity(context.Background(), "u1", "run"); err == nil {
		t.Error("expected error from Get(userExt), got nil")
	}
}
