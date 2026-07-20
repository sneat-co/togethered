// Package delayer4togd holds the host queue glue for ToGethered's delayed
// intent processing: the registered delaying.Delayer and its enqueue helpers.
// The decision logic that eventually runs lives in the extension module
// (github.com/sneat-co/togethered/backend/delayed4togd); the handler that
// bridges the two is registered by adapters4togd.InitDelaying.
package delayer4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/sneat-co/sneat-core-modules/core/queues"
	"github.com/strongo/delaying"
)

var OnIntentCreated delaying.Delayer

// DelayOnIntentCreated enqueues delayed processing of a newly created intent.
// The payload carries (spotID, intentID) — intents live inside their spot's
// space, so both are needed to address the record.
func DelayOnIntentCreated(ctx context.Context, spotID, intentID string) (err error) {
	if OnIntentCreated == nil {
		panic("delayer4togd.OnIntentCreated is not initialized")
	}
	if err = OnIntentCreated.EnqueueWork(ctx, delaying.With(queues.QueueNotifications, "intent_created", time.Second), spotID, intentID); err != nil {
		err = fmt.Errorf("failed to delay 'OnIntentCreated' with spotID=%s, intentID=%s: %w", spotID, intentID, err)
	}
	return
}

// DelayOnIntentChanged reuses the same delayed handler as OnIntentCreated.
// The notification logic handles both creation and material-change paths.
func DelayOnIntentChanged(ctx context.Context, spotID, intentID string) error {
	return DelayOnIntentCreated(ctx, spotID, intentID)
}

// OnCardUpdate is the registered delayed handler for card-update tasks.
// Set by adapters4togd.InitCardUpdateDelayer at application startup.
var OnCardUpdate delaying.Delayer

// DelayCardUpdate enqueues a card-update task for the given
// (spotID, platform, groupChatID, date) with the given reason string.
// Panics when OnCardUpdate has not been initialized.
func DelayCardUpdate(ctx context.Context, spotID, platform, groupChatID, date, reason string) (err error) {
	if OnCardUpdate == nil {
		panic("delayer4togd.OnCardUpdate is not initialized")
	}
	if err = OnCardUpdate.EnqueueWork(ctx, delaying.With(queues.QueueNotifications, "card_update", 0), spotID, platform, groupChatID, date, reason); err != nil {
		err = fmt.Errorf("failed to delay 'OnCardUpdate' spotID=%s platform=%s chatID=%s date=%s reason=%s: %w", spotID, platform, groupChatID, date, reason, err)
	}
	return
}
