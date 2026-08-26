// Package integration4togd contains ToGethered's adapters to Sneat platform
// records and sibling extension APIs. The executable host only configures the
// few callbacks that are truly host-owned.
package integration4togd

import (
	"context"
	"fmt"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/delayer4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
	"github.com/strongo/strongoapp/with"
)

// GetFacade builds the extension's Facade over the request's database and the
// integration adapters. cmds4togd calls this at each command execution.
func GetFacade(ctx context.Context) (f facade4togd.Facade, err error) {
	var db dal.DB
	if db, err = facade.GetSneatDB(ctx); err != nil {
		return
	}
	return NewFacade(db), nil
}

// NewFacade builds the extension's Facade over an explicit database with the
// integration adapters (used by GetFacade and by tests).
func NewFacade(db dal.DB) facade4togd.Facade {
	f := facade4togd.NewFacade(db,
		userBriefProvider{db: db},
		edgeWriter{db: db},
		spotSpaceEnsurer{db: db},
		intentScheduler{},
	)
	if recurringHappeningsFactory != nil {
		f = f.WithRegularScheduleStore(regularScheduleStore{db: db, calendar: recurringHappeningsFactory(db)})
	}
	return f
}

// ---- facade4togd.UserBriefProvider ----

// userBriefProvider resolves user briefs from the platform's userus records.
type userBriefProvider struct{ db dal.DB }

// NewUserBriefProvider exposes the platform user-record adapter to delivery
// layers without leaking its concrete type.
func NewUserBriefProvider(db dal.DB) facade4togd.UserBriefProvider {
	return userBriefProvider{db: db}
}

func (a userBriefProvider) GetUserBrief(ctx context.Context, userID string) (brief facade4togd.UserBrief, err error) {
	user := dbo4userus.NewUserEntry(userID)
	if err = a.db.Get(ctx, user.Record); err != nil {
		return brief, fmt.Errorf("failed to get user record: %w", err)
	}
	brief.FullName = user.Data.GetFullName()
	if user.Data.Timezone != nil {
		brief.IanaTimezone = user.Data.Timezone.Iana
	}
	return brief, nil
}

// ---- facade4togd.EdgeWriter ----

// edgeWriter records co-attendee edges on a host-owned relationship
// projection. The extension decided the pair (domain rule: both ≥ likely +
// flex-window overlap); this adapter owns the dbo4linkage embedding — the
// extension's IntentDbo carries no linkage fields.
//
// Projection layout: one record per intent inside the spot's space at
// /spaces/spot~{spotID}/ext/togethered/intentsRelated/{intentID}, embedding
// dbo4linkage.WithRelatedAndIDs. Co-presence refs are space-qualified with
// the spot's own space (@spot~{spotID}).
type edgeWriter struct{ db dal.DB }

const intentsRelatedCollection = "intentsRelated"

// intentRelatedDbo is the host-side relationship projection for one intent.
type intentRelatedDbo struct {
	dbo4linkage.WithRelatedAndIDs
}

// newSpotSpaceKey builds the spot space's key directly. It intentionally does
// NOT go through dbo4spaceus.NewSpaceKey: sneat-core-modules (≤ v0.45.4) still
// validates space IDs as alphanumeric/underscore and panics on the reserved
// "spot~" prefix that sneat-go-core v0.59.0's coretypes.SpotSpaceID defines.
// TODO(upstream): switch back to dbo4spaceus.NewSpaceKey once its validation
// accepts coretypes.SpotSpaceIDPrefix.
func newSpotSpaceKey(spotID string) *record.Key {
	return record.NewKeyWithID(dbo4spaceus.SpacesCollection, string(coretypes.SpotSpaceID(spotID)))
}

func newIntentRelatedKey(spotID, intentID string) *record.Key {
	extKey := record.NewKeyWithParentAndID(newSpotSpaceKey(spotID), "ext", const4togd.ExtensionID)
	return record.NewKeyWithParentAndID(extKey, intentsRelatedCollection, intentID)
}

// spotDayItemRef references the spot within its own space — the shared
// subject of a co-attendee edge pair.
func spotDayItemRef(spotID string) dbo4linkage.ItemRef {
	return dbo4linkage.ItemRef{
		ExtID:      coretypes.ExtID(const4togd.ExtensionID),
		Collection: models4togd.SpotsCollection,
		ItemID:     spotID,
	}
}

func (a edgeWriter) WriteCoAttendeeEdge(ctx context.Context, edge facade4togd.CoAttendeeEdge) error {
	now := time.Now()
	spaceID := coretypes.SpotSpaceID(edge.SpotID)
	ref := spotDayItemRef(edge.SpotID)
	command := dbo4linkage.RelationshipItemRolesCommand{
		ItemRef: ref,
		Add: &dbo4linkage.RolesCommand{
			RolesOfItem: []dbo4linkage.RelationshipRoleID{facade4togd.CoAttendeeRole},
		},
	}
	// The edge is symmetric by port contract: write both projections.
	sides := []struct {
		intentID string
		userID   string
	}{
		{edge.IntentID, edge.UserID},
		{edge.OtherIntentID, edge.OtherUserID},
	}
	// pendingSide carries one side's read result across to the apply pass.
	type pendingSide struct {
		intentID string
		rec      record.Record
		dirty    bool
	}
	return a.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		// Collect: read every projection before writing any of them. Firestore
		// (and dalgo2memory >= v0.68.0) rejects a read that follows a write
		// inside the same read-write transaction, so both Get calls must
		// happen before either Set call.
		pending := make([]pendingSide, 0, len(sides))
		for _, side := range sides {
			key := newIntentRelatedKey(edge.SpotID, side.intentID)
			dbo := new(intentRelatedDbo)
			rec := record.NewRecordWithData(key, dbo)
			if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
				return fmt.Errorf("failed to load intent relationship projection %s: %w", side.intentID, err)
			}
			updates, err := dbo4linkage.AddRelationshipAndID(now, side.userID, spaceID, &dbo.WithRelated, &dbo.WithRelatedIDs, command)
			if err != nil {
				return fmt.Errorf("failed to add co-attendee edge for intent %s: %w", side.intentID, err)
			}
			pending = append(pending, pendingSide{intentID: side.intentID, rec: rec, dirty: len(updates) > 0})
		}
		// Apply: only after every read above has completed.
		for _, p := range pending {
			if !p.dirty {
				continue
			}
			// Set (not Update) so create-if-absent works for new projections.
			if err := tx.Set(ctx, p.rec); err != nil {
				return fmt.Errorf("failed to persist co-attendee edge for intent %s: %w", p.intentID, err)
			}
		}
		return nil
	})
}

func (a edgeWriter) RemoveCoAttendeeEdges(ctx context.Context, spotID, intentID string) error {
	key := newIntentRelatedKey(spotID, intentID)
	return a.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		rec := record.NewRecordWithData(key, new(intentRelatedDbo))
		if err := tx.Get(ctx, rec); err != nil {
			if record.IsNotFound(err) {
				return nil // nothing to retract
			}
			return fmt.Errorf("failed to load intent relationship projection %s: %w", intentID, err)
		}
		// The projection exists solely for co-attendee edges — delete it.
		if err := tx.Delete(ctx, key); err != nil {
			return fmt.Errorf("failed to delete intent relationship projection %s: %w", intentID, err)
		}
		return nil
	})
}

// ---- facade4togd.SpotSpaceEnsurer ----

// spotSpaceEnsurer creates (if absent) the SpaceTypeSpot space that owns the
// spot's records: /spaces/spot~{spotID}. Membership stays EMPTY in MVP —
// followers are subscriptions, never members (recurring-activities.md).
type spotSpaceEnsurer struct{ db dal.DB }

func (a spotSpaceEnsurer) EnsureSpotSpace(ctx context.Context, spotID string) (spaceID string, err error) {
	sid := coretypes.SpotSpaceID(spotID)
	key := newSpotSpaceKey(spotID)
	err = a.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		dbo := new(dbo4spaceus.SpaceDbo)
		rec := record.NewRecordWithData(key, dbo)
		if err := tx.Get(ctx, rec); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("failed to check spot space %s: %w", sid, err)
		} else if err == nil && rec.Exists() {
			return nil // already exists — idempotent
		}
		// The space's title mirrors the spot's own title (dbo4spaceus.SpaceDbo
		// requires one for SpaceTypeSpot). EnsureSpotSpace is also called
		// before the spot record itself is guaranteed to exist (e.g. from
		// CreateRegularActivity), so fall back to the spotID when it isn't
		// found yet rather than failing space creation on that lookup.
		spot := models4togd.NewSpotEntry(spotID)
		if err := tx.Get(ctx, spot.Record); err != nil && !record.IsNotFound(err) {
			return fmt.Errorf("failed to load spot %s to title its space: %w", spotID, err)
		}
		dbo.Title = spot.Data.Title
		if dbo.Title == "" {
			dbo.Title = spotID
		}
		dbo.Type = coretypes.SpaceTypeSpot
		dbo.Status = "active"
		now := time.Now()
		dbo.CreatedFields = with.CreatedFields{
			CreatedAtField: with.CreatedAtField{CreatedAt: now},
			CreatedByField: with.CreatedByField{CreatedBy: "togethered"},
		}
		dbo.IncreaseVersion(now, "togethered")
		if err := tx.Insert(ctx, rec); err != nil {
			return fmt.Errorf("failed to create spot space %s: %w", sid, err)
		}
		return nil
	})
	return string(sid), err
}

// ---- facade4togd.IntentScheduler ----

// intentScheduler enqueues delayed intent processing via the host task queue
// (delayer4togd); the decision logic that runs later lives in the extension
// (delayed4togd.ProcessIntentCreated).
type intentScheduler struct{}

func (intentScheduler) ScheduleIntentCreated(ctx context.Context, spotID, intentID string) error {
	return delayer4togd.DelayOnIntentCreated(ctx, spotID, intentID)
}

func (intentScheduler) ScheduleIntentChanged(ctx context.Context, spotID, intentID string) error {
	return delayer4togd.DelayOnIntentChanged(ctx, spotID, intentID)
}

// ---- delayed4togd.NotificationSender ----

// NotificationRequest is the host-neutral notification shape emitted by the
// ToGethered adapter. The composition root maps it to the selected notification
// implementation.
type NotificationRequest struct {
	Extension   string
	UserID      string
	SubjectKind string
	SubjectID   string
	EventID     string
	CreatedOn   string
	CreateAt    time.Time
	NotBefore   time.Time
	SpaceID     string
}

// NotificationAdder is supplied once by executable composition.
type NotificationAdder func(ctx context.Context, request NotificationRequest) error

var addNotification NotificationAdder

// ConfigureNotificationAdder supplies the host notification boundary.
func ConfigureNotificationAdder(adder NotificationAdder) {
	addNotification = adder
}

// notificationSender maps the domain request onto the host-neutral integration
// request. SubjectID is encoded as "{spotID}:{intentID}" so notification
// rendering can address the spot-scoped subject.
type notificationSender struct{}

// EncodeIntentSubjectID and DecodeIntentSubjectID keep the SubjectID encoding
// in one place ("{spotID}:{subjectID}").
func EncodeIntentSubjectID(spotID, intentID string) string {
	return spotID + ":" + intentID
}

func (notificationSender) AddNotification(ctx context.Context, r delayed4togd.AddNotificationRequest) error {
	if addNotification == nil {
		return fmt.Errorf("integration4togd: notification adder is not configured")
	}
	return addNotification(ctx, NotificationRequest{
		Extension:   r.Extension,
		UserID:      r.UserID,
		SubjectKind: r.SubjectKind,
		SubjectID:   EncodeIntentSubjectID(r.SpotID, r.SubjectID),
		EventID:     r.EventID,
		CreatedOn:   r.CreatedOn,
		CreateAt:    r.CreateAt,
		NotBefore:   r.NotBefore,
		SpaceID:     string(coretypes.SpotSpaceID(r.SpotID)),
	})
}

// NewNotificationSender returns the host's NotificationSender adapter.
func NewNotificationSender() delayed4togd.NotificationSender { return notificationSender{} }
