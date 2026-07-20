// Copyright 2026 Sneat
package bot4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/integration4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// Service owns Togethered persistence-facing bot operations.  Bot delivery
// receives this interface from executable composition and never resolves a
// Sneat database itself.
type Service interface {
	ProcessCardUpdate(context.Context, delayed4togd.CardMessenger, string, string, string, string, delayed4togd.DirtyReason) error
	ProcessIntentCreated(context.Context, string, string) error
	ResolveDisplay(context.Context) (func(string, models4togd.Likelihood) string, error)
}

type service struct{}

func NewService() Service { return service{} }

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
		if dal.IsNotFound(err) {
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
