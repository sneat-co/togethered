package integration4togd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/calendarius/backend/const4calendarius"
	"github.com/sneat-co/calendarius/backend/dbo4calendarius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// overlayExtID keys the ToGethered overlay on a happening's Ext seam.
var overlayExtID = coretypes.ExtID(const4togd.ExtensionID)

// newHappeningKeyInSpot builds /spaces/spot~{spotID}/ext/calendarius/happenings/{id}
// by hand. It cannot use dbo4calendarius.NewHappeningKey (nor facade4calendarius
// wrappers, which route through it) because that goes via dbo4spaceus.NewSpaceKey,
// which (sneat-core-modules ≤ v0.45.4) PANICS on the reserved "spot~" space-id
// prefix — the same reason adapters.go builds spot keys by hand.
// TODO(upstream): use the calendarius wrappers once NewSpaceKey accepts spot~.
func newHappeningKeyInSpot(spotID, happeningID string) *dal.Key {
	extKey := dal.NewKeyWithParentAndID(newSpotSpaceKey(spotID), "ext", const4calendarius.ExtensionID)
	return dal.NewKeyWithParentAndID(extKey, const4calendarius.HappeningsCollection, happeningID)
}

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
type regularScheduleStore struct{ db dal.DB }

// ListActiveRegulars returns every active recurring activity across all spot
// spaces: a collection-group scan of happenings, kept to those with kind
// "activity", status "active", and a ToGethered overlay. Filtering is in Go
// (index-free), matching the existing cross-space query convention.
func (s regularScheduleStore) ListActiveRegulars(ctx context.Context) ([]models4togd.RegularActivity, error) {
	q := dal.From(dal.NewRootCollectionRef(const4calendarius.HappeningsCollection, "")).
		NewQuery().
		SelectIntoRecord(func() dal.Record {
			return dal.NewRecordWithData(
				dal.NewIncompleteKey(const4calendarius.HappeningsCollection, reflect.String, nil),
				new(dbo4calendarius.HappeningDbo),
			).SetError(nil)
		})
	records, err := dal.ExecuteQueryAndReadAllToRecords(ctx, q, s.db)
	if err != nil {
		return nil, fmt.Errorf("failed to list happenings: %w", err)
	}
	var activities []models4togd.RegularActivity
	for _, rec := range records {
		dbo, _ := rec.Data().(*dbo4calendarius.HappeningDbo)
		if dbo == nil || dbo.Kind != dbo4calendarius.HappeningKindActivity || dbo.Status != dbo4calendarius.HappeningStatusActive {
			continue
		}
		overlay, ok := parseOverlay(dbo)
		if !ok || overlay.SpotID == "" {
			continue // not a ToGethered-managed activity (no overlay yet)
		}
		happeningID, _ := rec.Key().ID.(string)
		if happeningID == "" {
			continue
		}
		if err := s.hydrateMembers(ctx, overlay.SpotID, happeningID, &overlay); err != nil {
			return nil, err
		}
		activities = append(activities, models4togd.RegularActivity{
			HappeningID: happeningID,
			SpotID:      overlay.SpotID,
			Active:      true,
			Overlay:     overlay,
		})
	}
	return activities, nil
}

// ReadRegular reads one happening (in the spot's space) and projects it plus its
// ToGethered overlay into a RegularActivity.
func (s regularScheduleStore) ReadRegular(ctx context.Context, spotID, happeningID string) (models4togd.RegularActivity, error) {
	dbo := new(dbo4calendarius.HappeningDbo)
	rec := dal.NewRecordWithData(newHappeningKeyInSpot(spotID, happeningID), dbo)
	if err := s.db.Get(ctx, rec); err != nil {
		return models4togd.RegularActivity{}, err
	}
	overlay, _ := parseOverlay(dbo)
	if err := s.hydrateMembers(ctx, spotID, happeningID, &overlay); err != nil {
		return models4togd.RegularActivity{}, err
	}
	return models4togd.RegularActivity{
		HappeningID: happeningID,
		SpotID:      spotID,
		Active:      dbo.Status == dbo4calendarius.HappeningStatusActive,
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
	return s.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		dbo := new(dbo4calendarius.HappeningDbo)
		record := dal.NewRecordWithData(newHappeningKeyInSpot(spotID, happeningID), dbo)
		if err := tx.Get(ctx, record); err != nil {
			return err
		}
		if dbo.Ext == nil {
			dbo.Ext = map[coretypes.ExtID]json.RawMessage{}
		}
		dbo.Ext[overlayExtID] = raw
		return tx.Set(ctx, record)
	})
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
		SelectIntoRecord(func() dal.Record {
			return dal.NewRecordWithData(
				dal.NewIncompleteKey(models4togd.RegularMembersCollection, reflect.String, nil),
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

func (s regularScheduleStore) setMemberRecord(ctx context.Context, rec dal.Record) error {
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
func parseOverlay(dbo *dbo4calendarius.HappeningDbo) (models4togd.RegularOverlay, bool) {
	raw, ok := dbo.Ext[overlayExtID]
	if !ok || len(raw) == 0 {
		return models4togd.RegularOverlay{}, false
	}
	var overlay models4togd.RegularOverlay
	if err := json.Unmarshal(raw, &overlay); err != nil {
		return models4togd.RegularOverlay{}, false
	}
	return overlay, true
}
