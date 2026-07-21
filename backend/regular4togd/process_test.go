package regular4togd

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/sneat-co/togethered/backend/const4togd"
	"github.com/sneat-co/togethered/backend/delayed4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

// ---- fakes ----

// fakeSchedules implements facade4togd.RegularScheduleStore; only ListActiveRegulars
// matters to the horizon job — the rest are no-ops.
type fakeSchedules struct {
	actives []models4togd.RegularActivity
	listErr error
}

func (f *fakeSchedules) CreateRegular(context.Context, facade4togd.RegularActivitySpec) (string, error) {
	return "", nil
}
func (f *fakeSchedules) ReadRegular(context.Context, string, string) (models4togd.RegularActivity, error) {
	return models4togd.RegularActivity{}, nil
}
func (f *fakeSchedules) UpdateOverlay(context.Context, string, string, models4togd.RegularOverlay) error {
	return nil
}
func (f *fakeSchedules) EditPattern(context.Context, string, string, []models4togd.RegularWeeklySlot, string) error {
	return nil
}
func (f *fakeSchedules) AdjustOccurrence(context.Context, string, facade4togd.RegularOccurrenceAdjustment) error {
	return nil
}
func (f *fakeSchedules) CancelRegular(context.Context, string, string) error { return nil }
func (f *fakeSchedules) ListActiveRegulars(context.Context) ([]models4togd.RegularActivity, error) {
	return f.actives, f.listErr
}

type fakeExpander struct {
	occs []models4togd.OccurrenceInfo
	err  error
}

func (f *fakeExpander) Occurrences(context.Context, string, string, time.Time, time.Time) ([]models4togd.OccurrenceInfo, error) {
	return f.occs, f.err
}

type intentCall struct {
	userID string
	req    facade4togd.SetIntentRequest
}

type fakeIntents struct {
	calls []intentCall
	err   error
	n     int
}

func (f *fakeIntents) SetIntent(_ context.Context, userID string, r facade4togd.SetIntentRequest) (models4togd.IntentEntry, error) {
	if f.err != nil {
		return models4togd.IntentEntry{}, f.err
	}
	f.calls = append(f.calls, intentCall{userID, r})
	f.n++
	return models4togd.NewIntentEntry(r.SpotID, fmt.Sprintf("intent-%d", f.n)), nil
}

type fakeSender struct {
	got []delayed4togd.AddNotificationRequest
	err error
}

func (f *fakeSender) AddNotification(_ context.Context, r delayed4togd.AddNotificationRequest) error {
	if f.err != nil {
		return f.err
	}
	f.got = append(f.got, r)
	return nil
}

// ---- DB fault-injection wrappers (scoped to one collection) ----

// failGetDB returns err from Get for records whose leaf collection is failColl;
// every other operation delegates to the embedded DB.
type failGetDB struct {
	dal.DB
	failColl string
	err      error
}

func (d failGetDB) Get(ctx context.Context, r record.Record) error {
	if r.Key().Collection() == d.failColl {
		return d.err
	}
	return d.DB.Get(ctx, r)
}

// failSetDB returns err when a record whose leaf collection is failColl is Set
// inside a read-write transaction; other Sets and all reads delegate.
type failSetDB struct {
	dal.DB
	failColl string
	err      error
}

func (d failSetDB) RunReadwriteTransaction(ctx context.Context, worker dal.RWTxWorker, opts ...dal.TransactionOption) error {
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return worker(ctx, failSetTx{ReadwriteTransaction: tx, failColl: d.failColl, err: d.err})
	}, opts...)
}

type failSetTx struct {
	dal.ReadwriteTransaction
	failColl string
	err      error
}

func (tx failSetTx) Set(ctx context.Context, r record.Record) error {
	if r.Key().Collection() == tx.failColl {
		return tx.err
	}
	return tx.ReadwriteTransaction.Set(ctx, r)
}

// ---- helpers ----

func fixedNow() time.Time { return time.Date(2026, 7, 16, 12, 0, 0, 0, time.UTC) }

// oneActivity builds a single active activity at spot sp1/hap1 with the given members.
func oneActivity(members map[string]models4togd.RegularMember) models4togd.RegularActivity {
	return models4togd.RegularActivity{
		HappeningID: "hap1",
		SpotID:      "sp1",
		Active:      true,
		Overlay: models4togd.RegularOverlay{
			SpotID:     "sp1",
			Activities: []string{"run"},
			Members:    members,
		},
	}
}

// occ builds an occurrence starting at now+offset (its Date derived in UTC).
func occ(now time.Time, offset time.Duration) models4togd.OccurrenceInfo {
	start := now.Add(offset)
	return models4togd.OccurrenceInfo{
		HappeningID: "hap1",
		Date:        start.Format(time.DateOnly),
		Start:       start,
	}
}

func newDeps(db dal.DB, sch *fakeSchedules, exp *fakeExpander, intents *fakeIntents, sender *fakeSender) Deps {
	return Deps{DB: db, Schedules: sch, Expander: exp, Intents: intents, Sender: sender}
}

func processedExists(t *testing.T, db dal.DB, date string) (*models4togd.RegularOccurrenceProcessedDbo, bool) {
	t.Helper()
	e := models4togd.NewRegularOccurrenceProcessedEntry("sp1", "hap1", date)
	err := db.Get(context.Background(), e.Record)
	if record.IsNotFound(err) {
		return nil, false
	}
	if err != nil {
		t.Fatalf("get processed marker: %v", err)
	}
	return e.Data, true
}

// ---- Deps.validate ----

func TestDepsValidate(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	full := newDeps(db, &fakeSchedules{}, &fakeExpander{}, &fakeIntents{}, &fakeSender{})
	if err := full.validate(); err != nil {
		t.Fatalf("full deps should validate: %v", err)
	}
	cases := map[string]Deps{
		"nil DB":        {Schedules: &fakeSchedules{}, Expander: &fakeExpander{}, Intents: &fakeIntents{}, Sender: &fakeSender{}},
		"nil Schedules": {DB: db, Expander: &fakeExpander{}, Intents: &fakeIntents{}, Sender: &fakeSender{}},
		"nil Expander":  {DB: db, Schedules: &fakeSchedules{}, Intents: &fakeIntents{}, Sender: &fakeSender{}},
		"nil Intents":   {DB: db, Schedules: &fakeSchedules{}, Expander: &fakeExpander{}, Sender: &fakeSender{}},
		"nil Sender":    {DB: db, Schedules: &fakeSchedules{}, Expander: &fakeExpander{}, Intents: &fakeIntents{}},
	}
	for name, d := range cases {
		t.Run(name, func(t *testing.T) {
			if err := d.validate(); err == nil {
				t.Errorf("%s: expected validation error", name)
			}
		})
	}
}

func TestProcess_ValidateErrorPropagates(t *testing.T) {
	_, err := ProcessRegularOccurrences(context.Background(), Deps{}, fixedNow())
	if err == nil {
		t.Fatal("expected validate error for empty Deps")
	}
}

// ---- ProcessRegularOccurrences: list / expander errors ----

func TestProcess_ListActiveRegularsError(t *testing.T) {
	deps := newDeps(sneatcoretesting.NewMemoryDB(),
		&fakeSchedules{listErr: errors.New("boom")}, &fakeExpander{}, &fakeIntents{}, &fakeSender{})
	if _, err := ProcessRegularOccurrences(context.Background(), deps, fixedNow()); err == nil {
		t.Fatal("expected error from ListActiveRegulars")
	}
}

func TestProcess_ExpanderError(t *testing.T) {
	now := fixedNow()
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	deps := newDeps(sneatcoretesting.NewMemoryDB(), sch, &fakeExpander{err: errors.New("expand boom")}, &fakeIntents{}, &fakeSender{})
	if _, err := ProcessRegularOccurrences(context.Background(), deps, now); err == nil {
		t.Fatal("expected joined error from Expander")
	}
}

// ---- happy path + idempotency ----

func TestProcess_HappyPathThenIdempotent(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	db := sneatcoretesting.NewMemoryDB()
	o := occ(now, 24*time.Hour) // due, not late
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{
			"u1": {DefaultLikelihood: models4togd.LikelihoodYes}, // clamped to likely
		}),
	}}
	intents := &fakeIntents{}
	sender := &fakeSender{}
	deps := newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{o}}, intents, sender)

	res, err := ProcessRegularOccurrences(ctx, deps, now)
	if err != nil {
		t.Fatalf("ProcessRegularOccurrences: %v", err)
	}
	if res.OccurrencesProcessed != 1 || res.ProvisionalIntentsCreated != 1 || res.NoticesSent != 1 {
		t.Fatalf("counts = %+v, want processed=1 intents=1 notices=1", res)
	}
	if res.LateOccurrences != 0 || res.SkippedAlreadyProcessed != 0 {
		t.Errorf("late/skipped = %d/%d, want 0/0", res.LateOccurrences, res.SkippedAlreadyProcessed)
	}
	// Provisional intent shape.
	if len(intents.calls) != 1 {
		t.Fatalf("intents.calls = %d, want 1", len(intents.calls))
	}
	c := intents.calls[0]
	if c.userID != "u1" {
		t.Errorf("intent userID = %q, want u1", c.userID)
	}
	if c.req.Likelihood != models4togd.LikelihoodLikely {
		t.Errorf("likelihood = %q, want likely (clamped from yes)", c.req.Likelihood)
	}
	if c.req.Origin != models4togd.IntentOriginOccurrence {
		t.Errorf("origin = %q, want occurrence", c.req.Origin)
	}
	if want := models4togd.OccurrenceRef("hap1", o.Date); c.req.OccurrenceRef != want {
		t.Errorf("occurrenceRef = %q, want %q", c.req.OccurrenceRef, want)
	}
	if c.req.CreatedOn != const4togd.ExtensionID {
		t.Errorf("createdOn = %q, want %q", c.req.CreatedOn, const4togd.ExtensionID)
	}
	// Notice shape.
	if len(sender.got) != 1 {
		t.Fatalf("sender.got = %d, want 1", len(sender.got))
	}
	n := sender.got[0]
	if n.UserID != "u1" || n.SubjectKind != "regularOccurrence" || n.EventID != "occurrence-likely" {
		t.Errorf("notice = %+v, want u1/regularOccurrence/occurrence-likely", n)
	}
	if n.SubjectID != models4togd.OccurrenceRef("hap1", o.Date) {
		t.Errorf("notice subjectID = %q, want %q", n.SubjectID, models4togd.OccurrenceRef("hap1", o.Date))
	}
	// Processed marker persisted, not late.
	if data, ok := processedExists(t, db, o.Date); !ok {
		t.Error("processed marker should exist")
	} else if data.Late {
		t.Error("marker Late should be false for a 24h-ahead occurrence")
	}

	// --- second run over the same DB: fully idempotent ---
	intents2 := &fakeIntents{}
	sender2 := &fakeSender{}
	deps2 := newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{o}}, intents2, sender2)
	res2, err := ProcessRegularOccurrences(ctx, deps2, now)
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if res2.SkippedAlreadyProcessed != 1 || res2.OccurrencesProcessed != 0 {
		t.Errorf("second run counts = %+v, want skipped=1 processed=0", res2)
	}
	if len(intents2.calls) != 0 || len(sender2.got) != 0 {
		t.Errorf("second run must not re-create intents (%d) or re-send notices (%d)", len(intents2.calls), len(sender2.got))
	}
}

// ---- not-due occurrences are skipped ----

func TestProcess_NotDueSkipped(t *testing.T) {
	now := fixedNow()
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	intents := &fakeIntents{}
	deps := newDeps(sneatcoretesting.NewMemoryDB(), sch,
		&fakeExpander{occs: []models4togd.OccurrenceInfo{occ(now, 72*time.Hour)}}, // beyond 48h horizon
		intents, &fakeSender{})
	res, err := ProcessRegularOccurrences(context.Background(), deps, now)
	if err != nil {
		t.Fatalf("ProcessRegularOccurrences: %v", err)
	}
	if res.OccurrencesProcessed != 0 || len(intents.calls) != 0 {
		t.Errorf("not-due occurrence must be skipped: %+v", res)
	}
}

// ---- late occurrence (missed-run catch-up inside T-2h) ----

func TestProcess_LateOccurrence(t *testing.T) {
	now := fixedNow()
	db := sneatcoretesting.NewMemoryDB()
	o := occ(now, time.Hour) // inside T-2h
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	deps := newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{o}}, &fakeIntents{}, &fakeSender{})
	res, err := ProcessRegularOccurrences(context.Background(), deps, now)
	if err != nil {
		t.Fatalf("ProcessRegularOccurrences: %v", err)
	}
	if res.LateOccurrences != 1 || res.OccurrencesProcessed != 1 {
		t.Fatalf("counts = %+v, want late=1 processed=1", res)
	}
	if data, ok := processedExists(t, db, o.Date); !ok || !data.Late {
		t.Errorf("processed marker should exist and be Late (ok=%v)", ok)
	}
}

// ---- paused member excluded, occurrence still materialised ----

func TestProcess_PausedMemberExcluded(t *testing.T) {
	now := fixedNow()
	db := sneatcoretesting.NewMemoryDB()
	o := occ(now, 24*time.Hour)
	pausedUntil := now.Add(120 * time.Hour).Format(time.DateOnly) // after occurrence date
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{
			"u1": {DefaultLikelihood: models4togd.LikelihoodLikely, PausedUntil: pausedUntil},
		}),
	}}
	intents := &fakeIntents{}
	sender := &fakeSender{}
	deps := newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{o}}, intents, sender)
	res, err := ProcessRegularOccurrences(context.Background(), deps, now)
	if err != nil {
		t.Fatalf("ProcessRegularOccurrences: %v", err)
	}
	if res.OccurrencesProcessed != 1 {
		t.Errorf("occurrence should still be processed, got %+v", res)
	}
	if res.ProvisionalIntentsCreated != 0 || len(intents.calls) != 0 || len(sender.got) != 0 {
		t.Errorf("paused member must get no intent/notice: intents=%d notices=%d", len(intents.calls), len(sender.got))
	}
}

// ---- notice already sent for this member (partial-crash recovery) ----

func TestProcess_NoticeAlreadySent(t *testing.T) {
	ctx := context.Background()
	now := fixedNow()
	db := sneatcoretesting.NewMemoryDB()
	o := occ(now, 24*time.Hour)

	// Pre-seed ONLY the notice marker (not the processed marker), simulating a
	// crash after the notice was sent but before the occurrence was marked done.
	notice := models4togd.NewRegularOccurrenceNoticeEntry("sp1", "hap1", o.Date, "u1")
	notice.Data.HappeningID, notice.Data.Date, notice.Data.UserID, notice.Data.IntentID = "hap1", o.Date, "u1", "old-intent"
	notice.Data.CreatedAt = now
	if err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.Set(ctx, notice.Record)
	}); err != nil {
		t.Fatalf("seed notice marker: %v", err)
	}

	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	intents := &fakeIntents{}
	sender := &fakeSender{}
	deps := newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{o}}, intents, sender)
	res, err := ProcessRegularOccurrences(ctx, deps, now)
	if err != nil {
		t.Fatalf("ProcessRegularOccurrences: %v", err)
	}
	if res.ProvisionalIntentsCreated != 1 {
		t.Errorf("intent still created on recovery: %+v", res)
	}
	if res.NoticesSent != 0 || len(sender.got) != 0 {
		t.Errorf("notice must NOT be re-sent when marker present: sent=%d got=%d", res.NoticesSent, len(sender.got))
	}
}

// ---- error propagation from downstream ports ----

func TestProcess_SetIntentError(t *testing.T) {
	now := fixedNow()
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	deps := newDeps(sneatcoretesting.NewMemoryDB(), sch,
		&fakeExpander{occs: []models4togd.OccurrenceInfo{occ(now, 24*time.Hour)}},
		&fakeIntents{err: errors.New("setintent boom")}, &fakeSender{})
	if _, err := ProcessRegularOccurrences(context.Background(), deps, now); err == nil {
		t.Fatal("expected error from SetIntent")
	}
}

func TestProcess_SenderError(t *testing.T) {
	now := fixedNow()
	sch := &fakeSchedules{actives: []models4togd.RegularActivity{
		oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
	}}
	deps := newDeps(sneatcoretesting.NewMemoryDB(), sch,
		&fakeExpander{occs: []models4togd.OccurrenceInfo{occ(now, 24*time.Hour)}},
		&fakeIntents{}, &fakeSender{err: errors.New("send boom")})
	if _, err := ProcessRegularOccurrences(context.Background(), deps, now); err == nil {
		t.Fatal("expected error from Sender.AddNotification")
	}
}

// ---- DB fault injection: read + write error branches ----

func TestProcess_DBFaults(t *testing.T) {
	now := fixedNow()
	makeDeps := func(db dal.DB) Deps {
		sch := &fakeSchedules{actives: []models4togd.RegularActivity{
			oneActivity(map[string]models4togd.RegularMember{"u1": {DefaultLikelihood: models4togd.LikelihoodLikely}}),
		}}
		return newDeps(db, sch, &fakeExpander{occs: []models4togd.OccurrenceInfo{occ(now, 24*time.Hour)}},
			&fakeIntents{}, &fakeSender{})
	}
	dbErr := errors.New("db boom")
	cases := map[string]dal.DB{
		"processed marker read error":  failGetDB{DB: sneatcoretesting.NewMemoryDB(), failColl: models4togd.RegularOccurrencesCollection, err: dbErr},
		"notice marker read error":     failGetDB{DB: sneatcoretesting.NewMemoryDB(), failColl: models4togd.RegularNoticesCollection, err: dbErr},
		"notice marker write error":    failSetDB{DB: sneatcoretesting.NewMemoryDB(), failColl: models4togd.RegularNoticesCollection, err: dbErr},
		"processed marker write error": failSetDB{DB: sneatcoretesting.NewMemoryDB(), failColl: models4togd.RegularOccurrencesCollection, err: dbErr},
	}
	for name, db := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ProcessRegularOccurrences(context.Background(), makeDeps(db), now); err == nil {
				t.Errorf("%s: expected error", name)
			}
		})
	}
}
