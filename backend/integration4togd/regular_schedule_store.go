package integration4togd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	calendariuscontract "github.com/sneat-co/sneat-ext-contracts/calendarius/facade4calendarius"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

const overlayExtID = const4togd.ExtensionID

// errViaCalendarius is returned by the pattern-mutation methods: a Regular
// Activity IS a calendarius recurring happening (kind "activity"), so the
// pattern is created and edited through calendarius (recurring-activities.md
// model B). ToGethered owns only the overlay (members/defaults/pauses) and the
// occurrence pipeline; it does not create or reshape the happening.
var errViaCalendarius = errors.New("recurring activities are calendarius happenings (kind=activity): create/edit the pattern via calendarius")

// regularScheduleStore implements facade4togd.RegularScheduleStore over
// calendarius happenings. The read path (ListActiveRegulars/ReadRegular) and the
// overlay write (UpdateOverlay — join/pause/leave) are what the horizon sweep
// and membership need; pattern mutations live in calendarius (see errViaCalendarius).
type regularScheduleStore struct {
	db       dal.DB
	calendar calendariuscontract.RecurringHappeningsFacade
}

// ListActiveRegulars returns every active recurring activity across all spot
// spaces: a collection-group scan of happenings, kept to those with kind
// "activity", status "active", and a ToGethered overlay. Filtering is in Go
// (index-free), matching the existing cross-space query convention.
func (s regularScheduleStore) ListActiveRegulars(ctx context.Context) ([]models4togd.RegularActivity, error) {
	records, err := s.calendar.ListActiveRecurring(ctx, "activity")
	if err != nil {
		return nil, fmt.Errorf("failed to list happenings: %w", err)
	}
	var activities []models4togd.RegularActivity
	for _, happening := range records {
		overlay, ok := parseOverlay(happening)
		if !ok || overlay.SpotID == "" {
			continue // not a ToGethered-managed activity (no overlay yet)
		}
		if happening.ID == "" {
			continue
		}
		if err := s.hydrateMembers(ctx, overlay.SpotID, happening.ID, &overlay); err != nil {
			return nil, err
		}
		activities = append(activities, models4togd.RegularActivity{
			HappeningID: happening.ID,
			SpotID:      overlay.SpotID,
			Active:      happening.Active,
			Overlay:     overlay,
		})
	}
	return activities, nil
}

// ReadRegular reads one happening (in the spot's space) and projects it plus its
// ToGethered overlay into a RegularActivity.
func (s regularScheduleStore) ReadRegular(ctx context.Context, spotID, happeningID string) (models4togd.RegularActivity, error) {
	happening, err := s.calendar.GetRecurring(ctx, models4togd.SpotSpaceID(spotID), happeningID)
	if err != nil {
		return models4togd.RegularActivity{}, err
	}
	overlay, _ := parseOverlay(happening)
	if err := s.hydrateMembers(ctx, spotID, happeningID, &overlay); err != nil {
		return models4togd.RegularActivity{}, err
	}
	return models4togd.RegularActivity{
		HappeningID: happeningID,
		SpotID:      spotID,
		Active:      happening.Active,
		Overlay:     overlay,
	}, nil
}

// UpdateOverlay rewrites ONLY the ToGethered overlay on the happening's Ext seam
// (join/leave/pause/defaults); the happening's slots and status are untouched.
//
// Members are stored inline while the activity is small; past
// RegularMembersEmbeddedMax they overflow to the per-happening regularMembers
// subcollection and the inline map is cleared (RegularsInSubcollection). The
// overflow path is rarely hit, so it favours simplicity (a member-at-a-time
// reconcile) over batching.
func (s regularScheduleStore) UpdateOverlay(ctx context.Context, spotID, happeningID string, overlay models4togd.RegularOverlay) error {
	overlay.MembersCount = len(overlay.Members)
	if overlay.MembersCount > models4togd.RegularMembersEmbeddedMax {
		if err := s.reconcileOverflowMembers(ctx, spotID, happeningID, overlay.Members); err != nil {
			return err
		}
		overlay.RegularsInSubcollection = true
		overlay.Members = nil // do not duplicate inline; readers hydrate from the subcollection
	} else {
		if err := s.clearOverflowMembers(ctx, spotID, happeningID); err != nil {
			return err
		}
		overlay.RegularsInSubcollection = false
	}
	return s.writeOverlayToHappening(ctx, spotID, happeningID, overlay)
}

// writeOverlayToHappening persists overlay to the happening's Ext["togethered"] seam.
func (s regularScheduleStore) writeOverlayToHappening(ctx context.Context, spotID, happeningID string, overlay models4togd.RegularOverlay) error {
	raw, err := json.Marshal(overlay)
	if err != nil {
		return fmt.Errorf("failed to marshal overlay: %w", err)
	}
	return s.calendar.SetExtensionData(ctx, models4togd.SpotSpaceID(spotID), happeningID, overlayExtID, raw)
}

// hydrateMembers loads the overflow members into overlay.Members when the
// activity is in subcollection mode, so callers (and the engine) always see a
// populated map regardless of where the members are stored.
func (s regularScheduleStore) hydrateMembers(ctx context.Context, spotID, happeningID string, overlay *models4togd.RegularOverlay) error {
	if !overlay.RegularsInSubcollection {
		return nil
	}
	members, err := s.loadOverflowMembers(ctx, spotID, happeningID)
	if err != nil {
		return err
	}
	overlay.Members = members
	return nil
}

// loadOverflowMembers reads the per-happening regularMembers subcollection.
func (s regularScheduleStore) loadOverflowMembers(ctx context.Context, spotID, happeningID string) (map[string]models4togd.RegularMember, error) {
	q := dal.From(models4togd.RegularMembersCollectionRef(spotID, happeningID)).
		NewQuery().
		SelectIntoRecord(func() record.Record {
			return record.NewRecordWithData(
				record.NewIncompleteKey(models4togd.RegularMembersCollection, reflect.String, nil),
				new(models4togd.RegularMemberDbo),
			).SetError(nil)
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to load overflow members: %w", err)
	}
	members := make(map[string]models4togd.RegularMember, len(records))
	for _, rec := range records {
		dbo, _ := rec.Data().(*models4togd.RegularMemberDbo)
		if dbo == nil {
			continue
		}
		uid, _ := rec.Key().ID.(string)
		if uid == "" {
			uid = dbo.UserID
		}
		if uid != "" {
			members[uid] = dbo.RegularMember
		}
	}
	return members, nil
}

// reconcileOverflowMembers makes the subcollection match desired: upsert every
// desired member, delete any that are no longer present.
func (s regularScheduleStore) reconcileOverflowMembers(ctx context.Context, spotID, happeningID string, desired map[string]models4togd.RegularMember) error {
	current, err := s.loadOverflowMembers(ctx, spotID, happeningID)
	if err != nil {
		return err
	}
	for uid := range current {
		if _, ok := desired[uid]; !ok {
			if err := s.deleteMember(ctx, spotID, happeningID, uid); err != nil {
				return err
			}
		}
	}
	for uid, m := range desired {
		entry := models4togd.NewRegularMemberEntry(spotID, happeningID, uid)
		entry.Data.RegularMember = m
		entry.Data.UserID = uid
		if err := s.setMemberRecord(ctx, entry.Record); err != nil {
			return err
		}
	}
	return nil
}

// clearOverflowMembers deletes any overflow member docs (used when an activity
// is (or stays) inline).
func (s regularScheduleStore) clearOverflowMembers(ctx context.Context, spotID, happeningID string) error {
	current, err := s.loadOverflowMembers(ctx, spotID, happeningID)
	if err != nil {
		return err
	}
	for uid := range current {
		if err := s.deleteMember(ctx, spotID, happeningID, uid); err != nil {
			return err
		}
	}
	return nil
}

func (s regularScheduleStore) setMemberRecord(ctx context.Context, rec record.Record) error {
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, rec)
	})
}

func (s regularScheduleStore) deleteMember(ctx context.Context, spotID, happeningID, userID string) error {
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Delete(ctx, models4togd.NewRegularMemberKey(spotID, happeningID, userID))
	})
}

// CreateRegular — pattern creation lives in calendarius (see errViaCalendarius).
func (s regularScheduleStore) CreateRegular(context.Context, facade4togd.RegularActivitySpec) (string, error) {
	return "", errViaCalendarius
}

// EditPattern — pattern edits live in calendarius (see errViaCalendarius).
func (s regularScheduleStore) EditPattern(context.Context, string, string, []models4togd.RegularWeeklySlot, string) error {
	return errViaCalendarius
}

// AdjustOccurrence — per-date adjustments live in calendarius (see errViaCalendarius).
func (s regularScheduleStore) AdjustOccurrence(context.Context, string, facade4togd.RegularOccurrenceAdjustment) error {
	return errViaCalendarius
}

// CancelRegular — cancelling the pattern (happening status) lives in calendarius
// (see errViaCalendarius). Active activities simply stop being returned by
// ListActiveRegulars once calendarius sets the happening non-active.
func (s regularScheduleStore) CancelRegular(context.Context, string, string) error {
	return errViaCalendarius
}

// parseOverlay decodes the ToGethered overlay from a happening's Ext seam.
// Returns ok=false when the happening carries no (valid) togethered overlay.
func parseOverlay(happening calendariusmodels.RecurringHappening) (models4togd.RegularOverlay, bool) {
	raw, ok := happening.Extensions[overlayExtID]
	if !ok || len(raw) == 0 {
		return models4togd.RegularOverlay{}, false
	}
	var overlay models4togd.RegularOverlay
	if err := json.Unmarshal(raw, &overlay); err != nil {
		return models4togd.RegularOverlay{}, false
	}
	return overlay, true
}
