package facade4togd

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/togethered/backend/models4togd"
)

func TestBindGroup_basicBind(t *testing.T) {
	f := newMemFacade()
	// Need a spot to exist (binding reads spot key but does not require it in this implementation).
	// We insert the spot to ensure the key path exists.
	seedSpot(t, f.db, "s1", "Lahinch Beach")

	ctx := context.Background()
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup: %v", err)
	}

	// Forward record exists.
	entry, err := f.GetGroupBinding(ctx, "s1", "telegram", "g1")
	if err != nil {
		t.Fatalf("GetGroupBinding: %v", err)
	}
	if entry.Data.SpotID != "s1" {
		t.Errorf("SpotID = %q, want s1", entry.Data.SpotID)
	}
	if entry.Data.Platform != "telegram" {
		t.Errorf("Platform = %q, want telegram", entry.Data.Platform)
	}
	if entry.Data.GroupChatID != "g1" {
		t.Errorf("GroupChatID = %q, want g1", entry.Data.GroupChatID)
	}
}

func TestBindGroup_idempotent(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup first: %v", err)
	}
	// Calling again with same args must not error.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup second (idempotent): %v", err)
	}
}

func TestBindGroup_rebindToDifferentSpot(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	seedSpot(t, f.db, "s2", "Park")
	ctx := context.Background()

	// Bind g1 → s1.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup s1: %v", err)
	}
	// Rebind g1 → s2.
	if err := f.BindGroup(ctx, "u1", "s2", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup s2 (rebind): %v", err)
	}

	// Reverse lookup should return s2.
	spotID, _, err := f.GetGroupBindingByChat(ctx, "telegram", "g1")
	if err != nil {
		t.Fatalf("GetGroupBindingByChat: %v", err)
	}
	if spotID != "s2" {
		t.Errorf("spotID = %q, want s2", spotID)
	}
}

func TestBindGroup_validationErrors(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	tests := []struct {
		name     string
		userID   string
		spotID   string
		platform string
		chatID   string
	}{
		{"empty userID", "", "s1", "telegram", "g1"},
		{"empty spotID", "u1", "", "telegram", "g1"},
		{"empty platform", "u1", "s1", "", "g1"},
		{"empty chatID", "u1", "s1", "telegram", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.BindGroup(ctx, tc.userID, tc.spotID, tc.platform, tc.chatID, false); err == nil {
				t.Errorf("expected error for %q, got nil", tc.name)
			}
		})
	}
}

func TestUnbindGroup_idempotent(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	// Unbinding a non-existent binding must not error.
	if err := f.UnbindGroup(ctx, "s1", "telegram", "g1"); err != nil {
		t.Fatalf("UnbindGroup on absent binding: %v", err)
	}

	// Bind then unbind.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatal(err)
	}
	if err := f.UnbindGroup(ctx, "s1", "telegram", "g1"); err != nil {
		t.Fatalf("UnbindGroup: %v", err)
	}

	// Forward record should be gone.
	if err := f.db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		entry := models4togd.NewGroupBindingEntry("s1", "telegram", "g1")
		return tx.Get(ctx, entry.Record)
	}); err == nil || !record.IsNotFound(err) {
		t.Errorf("expected not-found after UnbindGroup, got %v", err)
	}
}

func TestGetGroupBindingByChat_notFound(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	_, _, err := f.GetGroupBindingByChat(ctx, "telegram", "unknown-chat")
	if err == nil {
		t.Fatal("expected not-found error, got nil")
	}
	if !record.IsNotFound(err) {
		t.Errorf("expected IsNotFound error, got: %v", err)
	}
}

func TestGetGroupBindingByChat_hotPath(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g42", false); err != nil {
		t.Fatal(err)
	}

	spotID, binding, err := f.GetGroupBindingByChat(ctx, "telegram", "g42")
	if err != nil {
		t.Fatalf("GetGroupBindingByChat: %v", err)
	}
	if spotID != "s1" {
		t.Errorf("spotID = %q, want s1", spotID)
	}
	if binding.Data.GroupChatID != "g42" {
		t.Errorf("GroupChatID = %q, want g42", binding.Data.GroupChatID)
	}
}

func TestListSpotGroupBindings(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	now := time.Now()
	_ = now

	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatal(err)
	}
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g2", false); err != nil {
		t.Fatal(err)
	}

	entries, err := f.ListSpotGroupBindings(ctx, "s1")
	if err != nil {
		t.Fatalf("ListSpotGroupBindings: %v", err)
	}
	if len(entries) != 2 {
		t.Errorf("entries count = %d, want 2", len(entries))
	}
}

// ---- BindGroup: muted flag update path ----

func TestBindGroup_MutedUpdate(t *testing.T) {
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	// Bind with muted=false.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("BindGroup muted=false: %v", err)
	}
	// Rebind same (spotID, platform, chatID) with muted=true → update path.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", true); err != nil {
		t.Fatalf("BindGroup muted=true: %v", err)
	}

	entry, err := f.GetGroupBinding(ctx, "s1", "telegram", "g1")
	if err != nil {
		t.Fatalf("GetGroupBinding: %v", err)
	}
	if !entry.Data.Muted {
		t.Error("expected Muted=true after update")
	}
}

// ---- BindGroup: reverse record already points to same spot (no reverse update) ----

func TestBindGroup_ReverseAlreadyCorrect(t *testing.T) {
	// Bind, then bind again with same spot — reverse is already correct, no update needed.
	f := newMemFacade()
	seedSpot(t, f.db, "s1", "Beach")
	ctx := context.Background()

	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("first BindGroup: %v", err)
	}
	// Second bind: forward exists (muted unchanged), reverse exists pointing to s1.
	if err := f.BindGroup(ctx, "u1", "s1", "telegram", "g1", false); err != nil {
		t.Fatalf("second BindGroup (idempotent, no reverse update): %v", err)
	}
}

// ---- UnbindGroup: validation errors ----

func TestUnbindGroup_ValidationErrors(t *testing.T) {
	f := newMemFacade()
	ctx := context.Background()

	tests := []struct {
		name   string
		spotID string
		plat   string
		chatID string
	}{
		{"empty spotID", "", "telegram", "g1"},
		{"empty platform", "s1", "", "g1"},
		{"empty chatID", "s1", "telegram", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := f.UnbindGroup(ctx, tc.spotID, tc.plat, tc.chatID); err == nil {
				t.Errorf("expected error for %q, got nil", tc.name)
			}
		})
	}
}

// ---- GetGroupBinding: error path (non-not-found) ----

func TestGetGroupBinding_DBError(t *testing.T) {
	// Wrap a real DB with a fake that makes Get return an error.
	errDB := errGetDB{DB: newMemFacade().db, err: errors.New("db error")}
	f := newTestFacade(errDB)
	_, err := f.GetGroupBinding(context.Background(), "s1", "telegram", "g1")
	if err == nil {
		t.Fatal("expected error from GetGroupBinding, got nil")
	}
}

// errGetDB wraps a dal.DB and makes Get return the given error.
type errGetDB struct {
	dal.DB
	err error
}

func (d errGetDB) Get(_ context.Context, _ record.Record) error {
	return d.err
}

// ---- ListSpotGroupBindings: empty spotID ----

func TestListSpotGroupBindings_EmptySpotID(t *testing.T) {
	f := newMemFacade()
	_, err := f.ListSpotGroupBindings(context.Background(), "")
	if err == nil {
		t.Fatal("expected error for empty spotID, got nil")
	}
}
