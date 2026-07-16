package facade4togd

import (
	"context"
	"testing"
)

// TestSetLiftSignal_ValidationError exercises Validate failure.
func TestSetLiftSignal_ValidationError(t *testing.T) {
	f := newMemFacade()
	if err := f.SetLiftSignal(context.Background(), "u1", SetLiftSignalRequest{}); err == nil {
		t.Error("expected validation error, got nil")
	}
}

// TestSetLiftSignal_IntentNotFound exercises not-found error.
func TestSetLiftSignal_IntentNotFound(t *testing.T) {
	f := newMemFacade()
	err := f.SetLiftSignal(context.Background(), "u1", SetLiftSignalRequest{SpotID: "sp1", IntentID: "missing"})
	if err == nil {
		t.Error("expected error for missing intent, got nil")
	}
}

// TestSetLiftSignal_NotOwner exercises the ownership check.
func TestSetLiftSignal_NotOwner(t *testing.T) {
	f := newMemFacade()
	seedIntent(t, f.db, "sp1", "int1", "u1")

	err := f.SetLiftSignal(context.Background(), "u2", SetLiftSignalRequest{SpotID: "sp1", IntentID: "int1", RideAvailable: true, LiftSeats: 2})
	if err == nil {
		t.Error("expected error for non-owner, got nil")
	}
}

// TestSetLiftSignal_Success exercises the full update path.
func TestSetLiftSignal_Success(t *testing.T) {
	f := newMemFacade()
	seedIntent(t, f.db, "sp1", "int1", "u1")

	err := f.SetLiftSignal(context.Background(), "u1", SetLiftSignalRequest{
		SpotID:        "sp1",
		IntentID:      "int1",
		RideAvailable: true,
		LiftSeats:     2,
		LiftArea:      "north gate",
		RideNote:      "offering a lift",
	})
	if err != nil {
		t.Fatalf("SetLiftSignal: %v", err)
	}
}
