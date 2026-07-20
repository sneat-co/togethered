// Package delayed4togd holds the DECISION logic for delayed intent
// processing: materiality of changes (SYS-NTF-030), the weekday filter and
// fan-out targeting (SYS-NTF-020). The queue mechanics (enqueue/receive,
// delayed-func registration) are delivery/composition concerns; the bot
// adapter's delayed handler calls ProcessIntentCreated.
package delayed4togd

import (
	"context"
	"time"
)

// AddNotificationRequest is the extension-owned request handed to the
// NotificationSender port. The integration adapter maps it to a host-neutral
// request configured by executable composition.
type AddNotificationRequest struct {
	// Extension is the extension the notification belongs to ("togethered").
	Extension string
	// UserID is the recipient.
	UserID string
	// SubjectKind identifies the subject type, e.g. "intent".
	SubjectKind string
	// SubjectID is the subject's ID, e.g. the intent ID.
	SubjectID string
	// SpotID scopes the subject to its spot space (subjects live at
	// spaces/spot~{SpotID}/ext/togethered/...).
	SpotID string
	// EventID is the event that triggered the notification, e.g. "published".
	EventID string
	// CreatedOn mirrors the subject's CreatedOn ("<BOT_ID>@<PLATFORM_ID>" or URL).
	CreatedOn string
	// CreateAt is when the notification was decided.
	CreateAt time.Time
	// NotBefore delays delivery until the given time.
	NotBefore time.Time
}

// NotificationSender delivers a decided notification to a user. The real
// adapter in integration4togd calls the configured host callback; tests inject
// a fake.
type NotificationSender interface {
	AddNotification(ctx context.Context, r AddNotificationRequest) error
}
