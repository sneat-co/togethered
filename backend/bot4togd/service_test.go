// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/delayed4togd"
)

// The delivery boundary must fail explicitly when executable composition has
// not supplied a database context. This also keeps the no-persistence-in-bot
// guarantee testable without a Telegram adapter.
func TestServiceUsesConfiguredDatabase(t *testing.T) {
	s := NewService()
	db := dalgo2memory.NewDB()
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
}
