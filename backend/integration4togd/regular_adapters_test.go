package integration4togd

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

type fakeRecurringCalendar struct {
	happenings  map[string]calendariusmodels.RecurringHappening
	occurrences []calendariusmodels.Occurrence
	timezone    string
}

func (f *fakeRecurringCalendar) ListActiveRecurring(context.Context, string) ([]calendariusmodels.RecurringHappening, error) {
	result := make([]calendariusmodels.RecurringHappening, 0, len(f.happenings))
	for _, happening := range f.happenings {
		if happening.Active {
			result = append(result, happening)
		}
	}
	return result, nil
}

func (f *fakeRecurringCalendar) GetRecurring(_ context.Context, _, happeningID string) (calendariusmodels.RecurringHappening, error) {
	return f.happenings[happeningID], nil
}

func (f *fakeRecurringCalendar) SetExtensionData(_ context.Context, _, happeningID, extensionID string, data json.RawMessage) error {
	happening := f.happenings[happeningID]
	if happening.Extensions == nil {
		happening.Extensions = make(map[string]json.RawMessage)
	}
	happening.Extensions[extensionID] = data
	f.happenings[happeningID] = happening
	return nil
}

func (f *fakeRecurringCalendar) ExpandOccurrences(_ context.Context, _, _ string, timezone string, _, _ time.Time) ([]calendariusmodels.Occurrence, error) {
	f.timezone = timezone
	return f.occurrences, nil
}

func testRecurringCalendar(t *testing.T) *fakeRecurringCalendar {
	t.Helper()
	overlay := models4togd.RegularOverlay{
		SpotID: "spot1",
		Members: map[string]models4togd.RegularMember{
			"u1": {DefaultLikelihood: models4togd.LikelihoodLikely},
		},
	}
	raw, err := json.Marshal(overlay)
	if err != nil {
		t.Fatal(err)
	}
	return &fakeRecurringCalendar{happenings: map[string]calendariusmodels.RecurringHappening{
		"h1": {ID: "h1", Active: true, Extensions: map[string]json.RawMessage{overlayExtID: raw}},
	}}
}

func TestRegularScheduleStoreUsesCalendariusContract(t *testing.T) {
	ctx := context.Background()
	calendar := testRecurringCalendar(t)
	store := regularScheduleStore{db: sneatcoretesting.NewInMemoryTestDB(), calendar: calendar}
	listed, err := store.ListActiveRegulars(ctx)
	if err != nil || len(listed) != 1 || listed[0].HappeningID != "h1" {
		t.Fatalf("ListActiveRegulars = (%+v, %v)", listed, err)
	}
	activity, err := store.ReadRegular(ctx, "spot1", "h1")
	if err != nil || activity.Overlay.Members["u1"].DefaultLikelihood != models4togd.LikelihoodLikely {
		t.Fatalf("ReadRegular = (%+v, %v)", activity, err)
	}
	next := activity.Overlay.WithMember("u2", models4togd.RegularMember{DefaultLikelihood: models4togd.LikelihoodMaybe})
	if err = store.UpdateOverlay(ctx, "spot1", "h1", next); err != nil {
		t.Fatal(err)
	}
	activity, err = store.ReadRegular(ctx, "spot1", "h1")
	if err != nil || activity.Overlay.Members["u2"].DefaultLikelihood != models4togd.LikelihoodMaybe {
		t.Fatalf("updated ReadRegular = (%+v, %v)", activity, err)
	}
}

func TestRegularSchedulePatternMutationsStayInCalendarius(t *testing.T) {
	store := regularScheduleStore{db: sneatcoretesting.NewInMemoryTestDB()}
	if _, err := store.CreateRegular(context.Background(), facade4togd.RegularActivitySpec{}); err == nil {
		t.Fatal("CreateRegular should direct pattern mutation through Calendarius")
	}
}

func TestOccurrenceExpanderUsesCalendariusContract(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	spot := models4togd.NewSpotEntry("spot1")
	spot.Data.Title = "Spot One"
	spot.Data.CreatedAt = time.Now()
	spot.Data.CreatedBy = "u1"
	spot.Data.Timezone = &models4togd.Timezone{Iana: "Europe/Dublin"}
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, spot.Record)
	}); err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, time.July, 23, 17, 0, 0, 0, time.UTC)
	calendar := testRecurringCalendar(t)
	calendar.occurrences = []calendariusmodels.Occurrence{{Start: start, End: start.Add(time.Hour)}}
	expander := occurrenceExpander{db: db, calendar: calendar}
	got, err := expander.Occurrences(ctx, "spot1", "h1", start.Add(-time.Hour), start.Add(24*time.Hour))
	if err != nil || len(got) != 1 || got[0].HappeningID != "h1" || calendar.timezone != "Europe/Dublin" {
		t.Fatalf("Occurrences = (%+v, %v), timezone=%q", got, err, calendar.timezone)
	}
}

func TestOccurrenceExpanderKeysByLocalDateAndSkipsCancelled(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewInMemoryTestDB()
	moved := time.Date(2026, time.July, 24, 9, 0, 0, 0, time.UTC)
	calendar := testRecurringCalendar(t)
	calendar.occurrences = []calendariusmodels.Occurrence{
		{Start: moved, End: moved.Add(time.Hour), LocalDate: "2026-07-23", Rescheduled: true},
		{Start: moved.AddDate(0, 0, 7), LocalDate: "2026-07-30", Cancelled: true},
	}
	expander := occurrenceExpander{db: db, calendar: calendar}
	got, err := expander.Occurrences(ctx, "spot1", "h1", moved.Add(-48*time.Hour), moved.AddDate(0, 0, 14))
	if err != nil || len(got) != 1 || got[0].Date != "2026-07-23" || !got[0].Start.Equal(moved) {
		t.Fatalf("Occurrences = (%+v, %v), want only the moved occurrence keyed by its original date", got, err)
	}
}
