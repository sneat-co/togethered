package integration4togd

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/calendarius/backend/dbo4calendarius"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

const testSpotID = "spot1"

// seedActivityHappening stores a calendarius recurring happening (kind=activity)
// with a weekly Thursday 18:00 slot and, when overlay != nil, the ToGethered
// overlay on its Ext seam.
func seedActivityHappening(t *testing.T, db dal.DB, spotID, happeningID string, status string, overlay *models4togd.RegularOverlay) {
	t.Helper()
	hap := &dbo4calendarius.HappeningDbo{}
	hap.Kind = dbo4calendarius.HappeningKindActivity
	hap.Status = status
	hap.Slots = map[string]*dbo4calendarius.HappeningSlot{
		"slot1": {HappeningSlotTiming: dbo4calendarius.HappeningSlotTiming{
			Timing:   dbo4calendarius.Timing{Start: dbo4calendarius.DateTime{Time: "18:00"}, End: dbo4calendarius.DateTime{Time: "20:00"}},
			Repeats:  dbo4calendarius.RepeatPeriodWeekly,
			Weekdays: []dbo4calendarius.WeekdayCode{dbo4calendarius.Thursday2},
		}},
	}
	if overlay != nil {
		raw, err := json.Marshal(overlay)
		if err != nil {
			t.Fatalf("marshal overlay: %v", err)
		}
		hap.Ext = map[coretypes.ExtID]json.RawMessage{overlayExtID: raw}
	}
	rec := dal.NewRecordWithData(newHappeningKeyInSpot(spotID, happeningID), hap)
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, rec)
	}); err != nil {
		t.Fatalf("seed happening %s: %v", happeningID, err)
	}
}

func sampleOverlay() *models4togd.RegularOverlay {
	return &models4togd.RegularOverlay{
		SpotID:     testSpotID,
		Activities: []string{"run"},
		Members: map[string]models4togd.RegularMember{
			"u1": {DefaultLikelihood: models4togd.LikelihoodLikely},
		},
	}
}

func TestRegularScheduleStore_ListActiveRegulars(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	store := regularScheduleStore{db: db}

	seedActivityHappening(t, db, testSpotID, "hapActive", dbo4calendarius.HappeningStatusActive, sampleOverlay())
	seedActivityHappening(t, db, testSpotID, "hapCanceled", dbo4calendarius.HappeningStatusCanceled, sampleOverlay()) // excluded: not active
	seedActivityHappening(t, db, testSpotID, "hapNoOverlay", dbo4calendarius.HappeningStatusActive, nil)              // excluded: no togethered overlay

	got, err := store.ListActiveRegulars(ctx)
	if err != nil {
		t.Fatalf("ListActiveRegulars: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1 active regular, got %d: %+v", len(got), got)
	}
	a := got[0]
	if a.HappeningID != "hapActive" || a.SpotID != testSpotID || !a.Active {
		t.Errorf("activity = %+v, want hapActive/spot1/active", a)
	}
	if _, ok := a.Overlay.Members["u1"]; !ok {
		t.Errorf("overlay members not decoded: %+v", a.Overlay)
	}
}

func TestRegularScheduleStore_ReadAndUpdateOverlay(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	store := regularScheduleStore{db: db}
	seedActivityHappening(t, db, testSpotID, "hap1", dbo4calendarius.HappeningStatusActive, sampleOverlay())

	// Read.
	a, err := store.ReadRegular(ctx, testSpotID, "hap1")
	if err != nil {
		t.Fatalf("ReadRegular: %v", err)
	}
	if !a.Active || a.Overlay.Members["u1"].DefaultLikelihood != models4togd.LikelihoodLikely {
		t.Errorf("read activity = %+v", a)
	}

	// Update the overlay (add a second member) and read it back.
	next := a.Overlay.WithMember("u2", models4togd.RegularMember{DefaultLikelihood: models4togd.LikelihoodMaybe})
	if err := store.UpdateOverlay(ctx, testSpotID, "hap1", next); err != nil {
		t.Fatalf("UpdateOverlay: %v", err)
	}
	a2, err := store.ReadRegular(ctx, testSpotID, "hap1")
	if err != nil {
		t.Fatalf("ReadRegular after update: %v", err)
	}
	if _, ok := a2.Overlay.Members["u2"]; !ok {
		t.Errorf("u2 not persisted in overlay: %+v", a2.Overlay)
	}
}

func TestRegularScheduleStore_PatternMutationsViaCalendarius(t *testing.T) {
	ctx := context.Background()
	store := regularScheduleStore{db: dalgo2memory.NewDB()}
	if _, err := store.CreateRegular(ctx, facade4togd.RegularActivitySpec{}); err == nil {
		t.Error("CreateRegular should report pattern is managed via calendarius")
	}
	if err := store.EditPattern(ctx, testSpotID, "h", nil, ""); err == nil {
		t.Error("EditPattern should report via-calendarius")
	}
	if err := store.CancelRegular(ctx, testSpotID, "h"); err == nil {
		t.Error("CancelRegular should report via-calendarius")
	}
}

// readStoredOverlay reads the raw ToGethered overlay off the happening record
// (before hydration), so tests can assert the on-disk storage mode.
func readStoredOverlay(t *testing.T, db dal.DB, happeningID string) models4togd.RegularOverlay {
	t.Helper()
	dbo := new(dbo4calendarius.HappeningDbo)
	rec := dal.NewRecordWithData(newHappeningKeyInSpot(testSpotID, happeningID), dbo)
	if err := db.Get(context.Background(), rec); err != nil {
		t.Fatalf("get happening: %v", err)
	}
	overlay, _ := parseOverlay(dbo)
	return overlay
}

func TestRegularScheduleStore_MembersOverflowRoundTrip(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	store := regularScheduleStore{db: db}
	seedActivityHappening(t, db, testSpotID, "hapBig", dbo4calendarius.HappeningStatusActive, nil)

	// One past the inline ceiling → overflow to the subcollection.
	n := models4togd.RegularMembersEmbeddedMax + 1
	big := models4togd.RegularOverlay{SpotID: testSpotID, Activities: []string{"run"}, Members: map[string]models4togd.RegularMember{}}
	for i := 0; i < n; i++ {
		big.Members[fmt.Sprintf("u%d", i)] = models4togd.RegularMember{DefaultLikelihood: models4togd.LikelihoodLikely}
	}
	if err := store.UpdateOverlay(ctx, testSpotID, "hapBig", big); err != nil {
		t.Fatalf("UpdateOverlay(overflow): %v", err)
	}

	// The inline overlay is now empty + flagged, with the cached count.
	stored := readStoredOverlay(t, db, "hapBig")
	if !stored.RegularsInSubcollection || len(stored.Members) != 0 || stored.MembersCount != n {
		t.Fatalf("overflow overlay = flag:%v inline:%d count:%d, want true/0/%d",
			stored.RegularsInSubcollection, len(stored.Members), stored.MembersCount, n)
	}

	// ReadRegular hydrates all members from the subcollection.
	a, err := store.ReadRegular(ctx, testSpotID, "hapBig")
	if err != nil {
		t.Fatalf("ReadRegular: %v", err)
	}
	if len(a.Overlay.Members) != n {
		t.Fatalf("hydrated members = %d, want %d", len(a.Overlay.Members), n)
	}

	// Shrinking back below the ceiling returns to inline and clears the subcollection.
	small := models4togd.RegularOverlay{SpotID: testSpotID, Activities: []string{"run"}, Members: map[string]models4togd.RegularMember{
		"u0": {DefaultLikelihood: models4togd.LikelihoodLikely},
	}}
	if err := store.UpdateOverlay(ctx, testSpotID, "hapBig", small); err != nil {
		t.Fatalf("UpdateOverlay(shrink): %v", err)
	}
	stored2 := readStoredOverlay(t, db, "hapBig")
	if stored2.RegularsInSubcollection || len(stored2.Members) != 1 {
		t.Errorf("after shrink: flag=%v inline=%d, want false/1", stored2.RegularsInSubcollection, len(stored2.Members))
	}
	leftover, err := store.loadOverflowMembers(ctx, testSpotID, "hapBig")
	if err != nil {
		t.Fatalf("loadOverflowMembers: %v", err)
	}
	if len(leftover) != 0 {
		t.Errorf("subcollection should be cleared after shrink, got %d docs", len(leftover))
	}
}

func TestOccurrenceExpander_Occurrences(t *testing.T) {
	ctx := context.Background()
	db := dalgo2memory.NewDB()
	seedActivityHappening(t, db, testSpotID, "hap1", dbo4calendarius.HappeningStatusActive, sampleOverlay())
	exp := occurrenceExpander{db: db}

	// Wednesday 2026-07-15 10:00 UTC: the next Thursday 18:00 slot is within 48h.
	now := time.Date(2026, 7, 15, 10, 0, 0, 0, time.UTC)
	occs, err := exp.Occurrences(ctx, testSpotID, "hap1", now, now.Add(48*time.Hour))
	if err != nil {
		t.Fatalf("Occurrences: %v", err)
	}
	if len(occs) != 1 {
		t.Fatalf("expected 1 occurrence, got %d: %+v", len(occs), occs)
	}
	o := occs[0]
	if o.HappeningID != "hap1" || o.Date != "2026-07-16" {
		t.Errorf("occurrence = %+v, want hap1 on 2026-07-16", o)
	}
	if o.Start.Hour() != 18 {
		t.Errorf("occurrence start hour = %d, want 18", o.Start.Hour())
	}

	// A missing happening yields no occurrences (not an error).
	none, err := exp.Occurrences(ctx, testSpotID, "missing", now, now.Add(48*time.Hour))
	if err != nil || len(none) != 0 {
		t.Errorf("missing happening: occs=%v err=%v", none, err)
	}
}
