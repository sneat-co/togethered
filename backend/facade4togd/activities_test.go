package facade4togd

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	cal "github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	debt "github.com/sneat-co/sneat-ext-contracts/debtus/contract4debtus"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	ac "github.com/sneat-co/togethered/backend/activities4togd"
)

type calendarPort struct {
	event cal.EventHappening
	fail  string
}

func (p *calendarPort) CreateEventHappening(_ context.Context, _, _ string, r cal.CreateEventHappeningRequest) (cal.EventHappeningMutation, error) {
	if p.fail == "create" {
		return cal.EventHappeningMutation{}, ac.ErrDenied
	}
	if r.Recurrence != nil {
		return cal.EventHappeningMutation{Event: cal.EventHappening{ID: "weekly", Version: 1}}, nil
	}
	p.event = cal.EventHappening{ID: "game", Status: "active", Title: r.Spec.Title, Time: r.Spec.Time, Date: r.Spec.Date, TimeZone: r.Spec.TimeZone, UTCOffset: r.Spec.UTCOffset, Hierarchy: cal.EventHappeningHierarchy{ParentHappeningID: r.ParentHappeningID}}
	return cal.EventHappeningMutation{Event: p.event}, nil
}
func (p *calendarPort) GetEventHappening(_ context.Context, _, _, id string) (cal.EventHappening, error) {
	if p.fail == id {
		return cal.EventHappening{}, ac.ErrDenied
	}
	if id == "weekly" {
		return cal.EventHappening{Status: "active", Recurrence: &cal.EventHappeningRecurrence{Repeats: "weekly"}}, nil
	}
	return p.event, nil
}
func (p *calendarPort) ListEventHappenings(context.Context, string, string) ([]cal.EventHappening, error) {
	if p.fail == "list" {
		return nil, ac.ErrDenied
	}
	return []cal.EventHappening{p.event}, nil
}
func (p *calendarPort) UpdateEventHappening(_ context.Context, _, _, _ string, r cal.UpdateEventHappeningRequest) (cal.EventHappeningMutation, error) {
	if p.fail == "edit" {
		return cal.EventHappeningMutation{}, ac.ErrDenied
	}
	p.event.Title = *r.Title
	return cal.EventHappeningMutation{Event: p.event}, nil
}

type retryLedger struct {
	down   bool
	calls  int
	onPost func()
}

func (p *retryLedger) ReconcileSourceObligations(_ context.Context, r debt.ReconcileSourceObligationsRequest) (debt.ReconcileSourceObligationsResult, error) {
	p.calls++
	if p.onPost != nil {
		p.onPost()
	}
	if p.down {
		return debt.ReconcileSourceObligationsResult{}, ac.ErrDenied
	}
	return debt.ReconcileSourceObligationsResult{PostingStatus: debt.PostingStatusApplied, AppliedReceipt: &debt.SourceObligationsReceipt{ReceiptID: "ok", Source: r.Source, OperationKey: r.OperationKey, InputDigest: r.InputDigest, Revision: 1, Obligations: []debt.ObligationResult{{LineID: "fee", ObligationIDs: []string{"debt"}}}}}, nil
}
func (p *retryLedger) RecordSourceObligationRepayment(context.Context, debt.RecordSourceObligationRepaymentRequest) (debt.RecordSourceObligationRepaymentResult, error) {
	return debt.RecordSourceObligationRepaymentResult{}, ac.ErrDenied
}

func TestActivityLifecycle(t *testing.T) {
	ctx := t.Context()
	db := sneatcoretesting.NewMemoryDB()
	calPort := &calendarPort{}
	ledger := &retryLedger{down: true}
	dir := map[string]ac.Contact{"o": {User: "o"}, "p": {User: "p"}, "q": {User: "q"}}
	admin := true
	svc := Activities{Facade: newTestFacade(db).Facade, Calendar: calPort, Ledger: ledger, Directory: func(_ context.Context, _ dal.ReadSession, _, user string) (ac.Access, error) {
		return ac.Access{ID: user, Admin: admin && user == "o", Directory: dir}, nil
	}}
	c := Command{Space: "s", RequestID: "1", Spec: cal.EventHappeningSpec{Title: "Game", Date: "2026-03-24", Time: "21:00", TimeZone: "Europe/Dublin", UTCOffset: "+00:00"}, Policy: ac.Policy{Minimum: 2, Capacity: 12, Cost: 900, Hours: 3}}
	now := time.Date(2026, 3, 24, 16, 0, 0, 0, time.UTC)
	run := func(u, action string, ok bool) ActivityView {
		t.Helper()
		c.Action = action
		v, err := svc.Execute(ctx, u, c, now)
		if (err == nil) != ok {
			t.Fatalf("%s %s expected success %v, got %v", u, action, ok, err)
		}
		return v
	}
	run("", "view", false)
	run("unknown", "view", false)
	run("o", "bad", false)
	c.Value = "bad"
	run("o", "access", false)
	run("p", "join", true)
	c.Target = "missing"
	run("o", "invite", false)
	c.Target = "p"
	run("o", "approve", true)
	c.Value = "open"
	run("o", "access", true)
	admin = false
	run("o", "join", true)
	admin = true
	c.Target = "o"
	run("p", "create", false)
	c.Policy.Minimum = 0
	run("o", "create", false)
	c.Policy.Minimum = 2
	c.RequestID = ""
	run("o", "create", false)
	c.Weekly = true
	run("o", "create", false)
	c.RequestID = "1"
	calPort.fail = "create"
	run("o", "create", false)
	c.Weekly = false
	run("o", "create", false)
	calPort.fail = ""
	c.Weekly = true
	original := run("o", "create", true)
	c.Policy.Cost++
	run("o", "create", false)
	c.Policy.Cost--
	calPort.fail = "list"
	run("o", "view", false)
	calPort.fail = ""
	if len(run("p", "view", true).Events) != 1 {
		t.Fatal("not listed")
	}
	c.Event = "unknown"
	run("p", "view", false)
	c.Event = "game"
	c.Date = "bad"
	run("o", "view", false)
	c.Date = c.Spec.Date
	for _, fail := range []string{"game", "weekly"} {
		calPort.fail = fail
		run("p", "view", false)
	}
	calPort.fail = "edit"
	run("o", "edit", false)
	calPort.fail = ""
	run("p", "edit", false)
	run("o", "edit", true)
	run("p", "start", false)
	c.Watch.Replies = true
	run("o", "watch", true)
	c.Limit = original.Limit
	c.Answer = ac.Yes
	run("p", "rsvp", true)
	if len(run("o", "view", true).Alerts) != 1 {
		t.Fatal("alert")
	}
	c.Target = "o"
	run("o", "walk", true)
	calPort.event.Time = "22:00"
	run("o", "view", false)
	calPort.event.Time = "21:00"
	now = original.Start
	if !run("o", "start", true).Pending {
		t.Fatal("unconfirmed")
	}
	ledger.down = false
	ledger.onPost = func() { admin = false }
	run("o", "sync", false)
	admin = true
	ledger.onPost = nil
	if run("o", "sync", true).Pending || ledger.calls != 3 {
		t.Fatal("retry")
	}
	c.Target = "p"
	c.Value = "cash"
	if !run("o", "pay", true).Pending {
		t.Fatal("repayment should be pending")
	}
	run("o", "pay", false)
	c.Date = "2026-03-31"
	if len(run("p", "view", true).Players) > 0 {
		t.Fatal("roster leaked")
	}
	if err := svc.transaction(ctx, "q", c, now, false, nil); !errors.Is(err, ac.ErrDenied) {
		t.Fatal(err)
	}
	c.Event = "missing"
	if err := svc.transaction(ctx, "o", c, now, false, nil); err == nil {
		t.Fatal()
	}
}
func TestInvalidSchedule(t *testing.T) {
	e := cal.EventHappening{}
	bad := func() {
		t.Helper()
		if _, err := occurrence(e, "2026-03-24"); err == nil {
			t.Fatal(e)
		}
	}
	bad()
	e.Status = "active"
	e.Date = "bad"
	e.Time = "21:00"
	e.TimeZone = "unknown"
	e.UTCOffset = "+00:00"
	bad()
	e.Date = "2026-03-24"
	bad()
	e.TimeZone = "Europe/Dublin"
	e.Time = "26:00"
	bad()
}
func TestStateValidation(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	if err := db.RunReadwriteTransaction(t.Context(), func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		for _, data := range []any{make(chan int), strings.Repeat("x", 910000)} {
			save, err := state(ctx, tx, "s", "row", data)
			if err != nil || save() == nil {
				t.Fatal("invalid data accepted")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
func TestActivityFailures(t *testing.T) {
	ctx := t.Context()
	db := sneatcoretesting.NewMemoryDB()
	a := ac.Access{ID: "o", Admin: true, Directory: map[string]ac.Contact{"o": {User: "o"}}}
	port := &calendarPort{}
	calls, drop := 0, 0
	svc := Activities{Facade: newTestFacade(db).Facade, Calendar: port, Directory: func(context.Context, dal.ReadSession, string, string) (ac.Access, error) {
		calls++
		out := a
		out.Admin = calls != drop
		return out, nil
	}}
	c := Command{Space: "s", RequestID: "1", Spec: cal.EventHappeningSpec{Title: "Game", Date: "2026-03-24", Time: "21:00", TimeZone: "Europe/Dublin", UTCOffset: "+00:00"}, Policy: ac.Policy{Minimum: 2, Capacity: 12}}
	c.Action = "create"
	drop = 1
	if _, err := svc.Execute(ctx, "o", c, time.Now()); err == nil {
		t.Fatal("unapproved user")
	}
	drop = calls + 2
	if _, err := svc.Execute(ctx, "o", c, time.Now()); err == nil {
		t.Fatal("lost authority")
	}
	v, err := svc.Execute(ctx, "o", c, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	c.Event = v.Event.ID
	c.Date = v.Date
	if err = svc.transaction(ctx, "o", c, v.Start, true, func(_ ac.Access, _ *ac.Group, b *ac.Game) error {
		b.Members["big"] = ac.Person{UserID: strings.Repeat("x", 910000)}
		return nil
	}); err == nil {
		t.Fatal("oversized aggregate")
	}
	if err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		save, e := state(ctx, tx, "s", c.Event+"_"+c.Date, 42)
		if e != nil {
			return e
		}
		return save()
	}); err != nil {
		t.Fatal(err)
	}
	c.Action = "view"
	if _, err = svc.Execute(ctx, "o", c, time.Now()); err == nil {
		t.Fatal("accepted malformed state")
	}
	svc.db = failingTxGetDB{DB: db, failKind: "activityState"}
	if _, err = svc.Execute(ctx, "o", c, time.Now()); err == nil {
		t.Fatal("lost database error")
	}
}
func TestMergeReceipts(t *testing.T) {
	b := &ac.Game{Session: &ac.Session{Terms: ac.Terms{Collector: "host"}}, Payments: map[string]*ac.Payment{"p": {}}}
	a := ac.Access{Admin: true, ID: "host"}
	if mergeReceipts(ac.Access{}, b, nil) == nil || mergeReceipts(a, b, map[string]*ac.Payment{"q": {}}) == nil {
		t.Fatal("accepted invalid merge")
	}
	if err := mergeReceipts(a, b, map[string]*ac.Payment{"p": {Settled: true}}); err != nil || !b.Payments["p"].Settled {
		t.Fatal(err)
	}
}
