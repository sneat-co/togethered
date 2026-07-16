package facade4togd

import (
	"context"
	"testing"
)

// TestSetIntentVisibility_ValidationError exercises Validate failure.
func TestSetIntentVisibility_ValidationError(t *testing.T) {
	f := newMemFacade()
	if err := f.SetIntentVisibility(context.Background(), "u1", SetIntentVisibilityRequest{}); err == nil {
		t.Error("expected validation error, got nil")
	}
}

// TestSetIntentVisibility_IntentNotFound exercises not-found error.
func TestSetIntentVisibility_IntentNotFound(t *testing.T) {
	f := newMemFacade()
	err := f.SetIntentVisibility(context.Background(), "u1", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "missing", Visibility: "circle"})
	if err == nil {
		t.Error("expected error for missing intent, got nil")
	}
}

// TestSetIntentVisibility_NotOwner exercises the ownership check.
func TestSetIntentVisibility_NotOwner(t *testing.T) {
	f := newMemFacade()
	seedIntent(t, f.db, "sp1", "int1", "u1")

	err := f.SetIntentVisibility(context.Background(), "u2", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "circle"})
	if err == nil {
		t.Error("expected error for non-owner, got nil")
	}
}

// TestSetIntentVisibility_NoChange exercises the no-op path (same visibility).
func TestSetIntentVisibility_NoChange(t *testing.T) {
	f := newMemFacade()
	seedIntent(t, f.db, "sp1", "int1", "u1")
	// Set once, then set the same value again — second call is a no-op.
	if err := f.SetIntentVisibility(context.Background(), "u1", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "circle"}); err != nil {
		t.Fatalf("SetIntentVisibility: %v", err)
	}
	if err := f.SetIntentVisibility(context.Background(), "u1", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "circle"}); err != nil {
		t.Fatalf("SetIntentVisibility (no-op): %v", err)
	}
}

// TestSetIntentVisibility_Success exercises the full update path.
func TestSetIntentVisibility_Success(t *testing.T) {
	f := newMemFacade()
	seedIntent(t, f.db, "sp1", "int1", "u1")

	err := f.SetIntentVisibility(context.Background(), "u1", SetIntentVisibilityRequest{SpotID: "sp1", IntentID: "int1", Visibility: "circle"})
	if err != nil {
		t.Fatalf("SetIntentVisibility: %v", err)
	}
}
