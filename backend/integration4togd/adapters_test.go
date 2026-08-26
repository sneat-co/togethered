package integration4togd

import (
	"context"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/userus/dbo4userus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/delayer4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/strongo/delaying"
	"github.com/strongo/strongoapp/person"
)

func seed(t *testing.T, db dal.DB, rec record.Record) {
	t.Helper()
	if err := db.RunReadwriteTransaction(context.Background(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, rec)
	}); err != nil {
		t.Fatalf("seed: %v", err)
	}
}

// ---- userBriefProvider ----

func TestUserBriefProvider(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()

	user := dbo4userus.NewUserEntry("u1")
	user.Data.Names = &person.NameFields{FirstName: "Alice", LastName: "Smith"}
	user.Data.Timezone = &dbmodels.Timezone{Iana: "Europe/Dublin"}
	user.Data.Type = briefs4contactus.ContactTypePerson
	user.Data.Status = briefs4contactus.ContactStatusActive
	user.Data.Gender = dbmodels.GenderTypeUndisclosed
	user.Data.AgeGroup = dbmodels.AgeGroupUndisclosed
	user.Data.Created.Client.HostOrApp = "test-bot@telegram"
	seed(t, db, user.Record)

	brief, err := userBriefProvider{db: db}.GetUserBrief(ctx, "u1")
	if err != nil {
		t.Fatalf("GetUserBrief: %v", err)
	}
	if brief.FullName == "" {
		t.Error("expected non-empty FullName")
	}
	if brief.IanaTimezone != "Europe/Dublin" {
		t.Errorf("IanaTimezone = %q", brief.IanaTimezone)
	}

	if _, err = (userBriefProvider{db: db}).GetUserBrief(ctx, "missing"); err == nil {
		t.Error("expected error for missing user")
	}
}

// ---- edgeWriter ----

func TestEdgeWriter_WriteAndRemove(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()
	w := edgeWriter{db: db}

	edge := facade4togd.CoAttendeeEdge{
		SpotID:        "sp1",
		Date:          "2026-07-20",
		IntentID:      "intA",
		UserID:        "u1",
		OtherIntentID: "intB",
		OtherUserID:   "u2",
	}
	if err := w.WriteCoAttendeeEdge(ctx, edge); err != nil {
		t.Fatalf("WriteCoAttendeeEdge: %v", err)
	}

	// Both sides of the symmetric edge got a projection record in the spot space.
	for _, intentID := range []string{"intA", "intB"} {
		key := newIntentRelatedKey("sp1", intentID)
		if s := key.String(); s != "spaces/spot~sp1/ext/togethered/intentsRelated/"+intentID {
			t.Errorf("projection key = %q", s)
		}
		dbo := new(intentRelatedDbo)
		rec := record.NewRecordWithData(key, dbo)
		if err := db.Get(ctx, rec); err != nil {
			t.Fatalf("projection %s not persisted: %v", intentID, err)
		}
		if len(dbo.Related) == 0 {
			t.Errorf("projection %s has no related edges", intentID)
		}
	}

	// Idempotent: re-writing the same edge must not fail.
	if err := w.WriteCoAttendeeEdge(ctx, edge); err != nil {
		t.Fatalf("WriteCoAttendeeEdge (repeat): %v", err)
	}

	// Removal deletes the projection; removing again is a no-op.
	if err := w.RemoveCoAttendeeEdges(ctx, "sp1", "intA"); err != nil {
		t.Fatalf("RemoveCoAttendeeEdges: %v", err)
	}
	rec := record.NewRecordWithData(newIntentRelatedKey("sp1", "intA"), new(intentRelatedDbo))
	if err := db.Get(ctx, rec); err == nil && rec.Exists() {
		t.Error("expected projection intA to be deleted")
	}
	if err := w.RemoveCoAttendeeEdges(ctx, "sp1", "intA"); err != nil {
		t.Fatalf("RemoveCoAttendeeEdges (absent): %v", err)
	}
}

// ---- spotSpaceEnsurer ----

func TestSpotSpaceEnsurer(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	ctx := context.Background()
	e := spotSpaceEnsurer{db: db}

	spaceID, err := e.EnsureSpotSpace(ctx, "sp1")
	if err != nil {
		t.Fatalf("EnsureSpotSpace: %v", err)
	}
	if spaceID != "spot~sp1" {
		t.Errorf("spaceID = %q, want 'spot~sp1'", spaceID)
	}

	dbo := new(dbo4spaceus.SpaceDbo)
	rec := record.NewRecordWithData(newSpotSpaceKey("sp1"), dbo)
	if err = db.Get(ctx, rec); err != nil {
		t.Fatalf("space record not created: %v", err)
	}
	if dbo.Type != coretypes.SpaceTypeSpot {
		t.Errorf("space type = %q, want %q", dbo.Type, coretypes.SpaceTypeSpot)
	}
	if len(dbo.UserIDs) != 0 {
		t.Errorf("spot space membership must be empty in MVP, got %v", dbo.UserIDs)
	}

	// Idempotent: second call succeeds without modifying.
	if _, err = e.EnsureSpotSpace(ctx, "sp1"); err != nil {
		t.Fatalf("EnsureSpotSpace (repeat): %v", err)
	}
}

// ---- intentScheduler ----

// stubDelayer records EnqueueWork args.
type stubDelayer struct {
	err  error
	args [][]any
}

func (s *stubDelayer) ID() string          { return "stub" }
func (s *stubDelayer) Implementation() any { return s }
func (s *stubDelayer) EnqueueWork(_ context.Context, _ delaying.Params, a ...any) error {
	s.args = append(s.args, a)
	return s.err
}
func (s *stubDelayer) EnqueueWorkMulti(_ context.Context, _ delaying.Params, _ ...[]any) error {
	return s.err
}

func TestIntentScheduler(t *testing.T) {
	stub := &stubDelayer{}
	previous := delayer4togd.OnIntentCreated
	delayer4togd.OnIntentCreated = stub
	defer func() { delayer4togd.OnIntentCreated = previous }()

	s := intentScheduler{}
	if err := s.ScheduleIntentCreated(context.Background(), "sp1", "int1"); err != nil {
		t.Fatalf("ScheduleIntentCreated: %v", err)
	}
	if err := s.ScheduleIntentChanged(context.Background(), "sp1", "int2"); err != nil {
		t.Fatalf("ScheduleIntentChanged: %v", err)
	}
	if len(stub.args) != 2 {
		t.Fatalf("expected 2 enqueues, got %d", len(stub.args))
	}
	for i, want := range [][]any{{"sp1", "int1"}, {"sp1", "int2"}} {
		if len(stub.args[i]) != 2 || stub.args[i][0] != want[0] || stub.args[i][1] != want[1] {
			t.Errorf("enqueue[%d] args = %v, want %v", i, stub.args[i], want)
		}
	}
}

// ---- notificationSender ----

func TestEncodeIntentSubjectID(t *testing.T) {
	if got := EncodeIntentSubjectID("sp1", "int1"); got != "sp1:int1" {
		t.Errorf("EncodeIntentSubjectID = %q", got)
	}
}

func TestNewNotificationSender(t *testing.T) {
	if NewNotificationSender() == nil {
		t.Error("expected non-nil sender")
	}
	var _ delayed4togd.NotificationSender = notificationSender{}
}

// ---- GetFacade / delayed handler error paths ----

func TestNewFacade(t *testing.T) {
	db := sneatcoretesting.NewInMemoryTestDB()
	f := NewFacade(db)
	if f.DB() != db {
		t.Error("facade must carry the given db")
	}
}
