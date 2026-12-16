package activities4togd

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"time"

	debt "github.com/sneat-co/sneat-ext-contracts/debtus/contract4debtus"
)

var start = time.Date(2026, 12, 22, 21, 0, 0, 0, time.UTC)
var early = start.Add(-4 * time.Hour)

func pilot(t *testing.T) *Session {
	t.Helper()
	delay := 3 * time.Hour
	m := map[string]Person{}
	for _, p := range []string{"host", "a", "b", "c", "d", "e", "f", "g", "h", "i", "private"} {
		m[p] = Person{"user-" + p, p != "private"}
	}
	s, err := New(Terms{Space: "social-basketball", Occurrence: "tuesday-22", Collector: "host", Start: start, Before: &delay, Cost: 3000, Floor: 400, Minimum: 6, Capacity: 8}, m)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
func reply(t *testing.T, s *Session, id string, r Reply, at time.Time) Effects {
	t.Helper()
	e, err := s.Respond(id, r, s.Ceiling(), at)
	if err != nil || len(e.Charges) != 0 {
		t.Fatal("RSVP must never post", id, err, e)
	}
	return e
}
func join(t *testing.T, s *Session, ids string) {
	for _, id := range ids {
		reply(t, s, string(id), Yes, early)
	}
}
func TestStartGameWalkIn(t *testing.T) {
	s := pilot(t)
	join(t, s, "abcdefg")
	if s.Quote(7) != 500 {
		t.Fatal("estimate")
	}
	s.Tick(start.Add(-3 * time.Hour))
	if s.Price != 0 || len(s.Committed) != 7 {
		t.Fatal("cutoff repriced the roster")
	}
	if _, err := s.StartGame("host", start.Add(-time.Second), nil); err == nil {
		t.Fatal("premature")
	}
	if _, err := s.StartGame("a", start, nil); err == nil {
		t.Fatal("not host")
	}
	for _, bad := range []map[string]int64{{"h": 399}, {"a": 500}, {"x": 500}, {"h": 500, "i": 500}} {
		if e, err := s.StartGame("host", start, bad); err == nil || len(e.Charges) > 0 || s.Price != 0 {
			t.Fatal("partial start", bad)
		}
	}
	e, err := s.StartGame("host", start, map[string]int64{"h": 400})
	if err != nil || len(e.Charges) != 8 || s.Price != 400 || len(s.Holds) != 0 {
		t.Fatal(e, err)
	}
	unique := map[string]bool{}
	for _, c := range e.Charges {
		if unique[c.Key] || c.Minor != 400 || c.To != "host" {
			t.Fatal(c)
		}
		unique[c.Key] = true
	}
	if e, err = s.StartGame("host", start, nil); err == nil || len(e.Charges) != 0 {
		t.Fatal("duplicate start")
	}
	if s.Cancel("host") == nil {
		t.Fatal("silent cancellation after billing")
	}
}
func TestCutoffAndWaitlist(t *testing.T) {
	s := pilot(t)
	join(t, s, "abcdefghi")
	if !slices.Equal(s.Queue, []string{"i"}) {
		t.Fatal("missing waitlist")
	}
	reply(t, s, "a", Maybe, early)
	if !slices.Contains(s.Players, "i") || s.Holds["a"] != 0 {
		t.Fatal("FIFO promotion or release failed")
	}
	reply(t, s, "b", No, s.Cutoff())
	if !slices.Contains(s.Committed, "b") || slices.Contains(s.Players, "b") {
		t.Fatal("cutoff boundary")
	}
	e, err := s.StartGame("host", start, nil)
	if err != nil || len(e.Charges) != 8 || s.Price != 400 {
		t.Fatal(err, e)
	}
}
func TestManualLockAndCancellation(t *testing.T) {
	s := pilot(t)
	join(t, s, "abcdefg")
	if s.Lock("b", early) == nil || s.Lock("host", early) != nil {
		t.Fatal("lock")
	}
	reply(t, s, "a", No, early.Add(time.Minute))
	e, err := s.StartGame("host", start, map[string]int64{"a": 500})
	if err != nil || len(e.Charges) != 7 || s.Price != 500 {
		t.Fatal("returning player duplicated", err)
	}
	s = pilot(t)
	join(t, s, "abcde")
	if _, err = s.StartGame("host", start, nil); err == nil {
		t.Fatal("below minimum")
	}
	if s.Cancel("host") != nil || len(s.Holds) != 0 {
		t.Fatal("cancel")
	}
	if _, err = s.StartGame("host", start, map[string]int64{"g": 500}); err == nil {
		t.Fatal("cancelled")
	}
}
func TestSubscriptions(t *testing.T) {
	s := pilot(t)
	n := 2
	if err := s.WatchFor("host", Watch{Replies: true, People: []string{"a"}, Answers: []Reply{Yes}, Above: &n, Below: &n}); err != nil {
		t.Fatal(err)
	}
	if err := s.WatchFor("i", Watch{Replies: true}); err != nil {
		t.Fatal(err)
	}
	check := func(id string, r Reply, want string, all int) {
		t.Helper()
		effects := reply(t, s, id, r, early)
		got := ""
		for _, a := range effects.Alerts {
			if a.Recipient == "host" {
				got += a.Kind
			}
			if a.Recipient == "i" {
				all--
			}
		}
		if got != want || all != 0 {
			t.Fatal(id, r, got, want, all)
		}
	}
	check("a", Maybe, "", 1)
	check("a", Yes, "reply", 1)
	check("a", Yes, "", 0)
	check("b", Yes, "", 1)
	check("private", Yes, "", 0)
	check("c", Yes, "above", 1)
	check("d", Yes, "", 1)
	check("d", No, "", 1)
	check("c", No, "", 1)
	check("a", No, "below", 1)
	check("i", Maybe, "", 0)
	if s.WatchFor("host", Watch{Replies: true, People: []string{"private"}}) == nil {
		t.Fatal("private")
	}
	_ = s.WatchFor("host", Watch{})
	check("a", Yes, "", 1)
}

// The test double lives only in this test file. Validate both directions
// against the published Debtus wire contract, including repayment identity.
type testProvider struct {
	t       *testing.T
	pending bool
	req     debt.ReconcileSourceObligationsRequest
}

func (p *testProvider) ReconcileSourceObligations(_ context.Context, r debt.ReconcileSourceObligationsRequest) (debt.ReconcileSourceObligationsResult, error) {
	if err := r.Validate(); err != nil {
		p.t.Fatal(err)
	}
	p.req = r
	if p.pending {
		return debt.ReconcileSourceObligationsResult{PostingStatus: debt.PostingStatusPending}, nil
	}
	receipt := debt.SourceObligationsReceipt{ReceiptID: "receipt", Source: r.Source, Revision: 1, OperationKey: r.OperationKey, InputDigest: r.InputDigest, Obligations: []debt.ObligationResult{{LineID: "fee", ObligationIDs: []string{"ob-1"}}}}
	return debt.ReconcileSourceObligationsResult{PostingStatus: debt.PostingStatusApplied, AppliedReceipt: &receipt}, nil
}
func (p *testProvider) RecordSourceObligationRepayment(_ context.Context, r debt.RecordSourceObligationRepaymentRequest) (debt.RecordSourceObligationRepaymentResult, error) {
	if err := r.Validate(); err != nil {
		p.t.Fatal(err)
	}
	l := p.req.DesiredLines[0]
	if r.ActorUserID != p.req.RecorderUserID || r.Source != p.req.Source || string(r.AmountMinor) != fmt.Sprint(l.AmountMinor) {
		p.t.Fatal("wrong party, source or amount")
	}
	return debt.RecordSourceObligationRepaymentResult{
		ContractVersion: 1, Source: r.Source, OperationKey: r.OperationKey,
		Obligation: debt.SourceObligationStatus{LineID: l.LineID, ObligationIDs: []string{r.ObligationID}, Debtor: l.Debtor, Creditor: l.Creditor, Currency: "EUR", PrincipalMinor: l.AmountMinor, RepaidMinor: l.AmountMinor, Status: debt.SettlementStatusSettled, RepaymentCapability: &debt.SourceObligationRepaymentCapability{CanRecordRepayment: true}},
		Repayment:  debt.SourceObligationActivity{ActivityID: "repayment", RootActivityID: r.ObligationID, LineIDs: []string{l.LineID}, Kind: debt.SourceActivityRepayment, From: l.Debtor, To: l.Creditor, Currency: "EUR", AmountMinor: l.AmountMinor, ActorUserID: r.ActorUserID, OccurredAt: r.RepaidAt},
	}, nil
}
func TestDebtus(t *testing.T) {
	s := pilot(t)
	join(t, s, "abcdefg")
	e, err := s.StartGame("host", start, map[string]int64{"h": 400})
	if err != nil {
		t.Fatal(err)
	}
	p := &testProvider{t: t, pending: true}
	c := e.Charges[7]
	ctx := context.Background()
	if _, err = c.Post(ctx, p); err != ErrUnconfirmed {
		t.Fatal(err)
	}
	digest := p.req.InputDigest
	p.pending = false
	applied, err := c.Post(ctx, p)
	if err != nil || p.req.InputDigest != digest || p.req.DesiredLines[0].Debtor.ContactID != "h" {
		t.Fatal(err)
	}
	if _, err = applied.RecordCash(ctx, p, "user-host", "payment", 401, start); err == nil {
		t.Fatal("overpayment")
	}
	receipt, err := applied.RecordCash(ctx, p, "user-host", "payment", 400, start)
	if err != nil || receipt.Obligation.Status != debt.SettlementStatusSettled {
		t.Fatal(err)
	}
}

type brokenProvider struct{ err error }

func (p brokenProvider) ReconcileSourceObligations(context.Context, debt.ReconcileSourceObligationsRequest) (debt.ReconcileSourceObligationsResult, error) {
	return debt.ReconcileSourceObligationsResult{}, p.err
}
func (p brokenProvider) RecordSourceObligationRepayment(context.Context, debt.RecordSourceObligationRepaymentRequest) (debt.RecordSourceObligationRepaymentResult, error) {
	return debt.RecordSourceObligationRepaymentResult{}, p.err
}
func TestLockedQueueAndErrors(t *testing.T) {
	s := pilot(t)
	s.Before = nil
	if !s.Cutoff().Equal(start) {
		t.Fatal()
	}
	join(t, s, "abcdefghi")
	if err := s.Lock("host", early); err != nil || !s.Cutoff().Equal(early) || len(s.Holds) != 8 {
		t.Fatal(err)
	}
	if _, err := s.Respond("private", Yes, 500, early); err == nil {
		t.Fatal()
	}
	if s.Allows(Alert{Recipient: "host", Kind: "unknown"}) {
		t.Fatal()
	}
	s.Watches["host"] = Watch{Replies: true}
	if s.Allows(Alert{Recipient: "host", Kind: "unknown"}) {
		t.Fatal()
	}
	s = pilot(t)
	join(t, s, "abcdef")
	e, err := s.StartGame("host", start, map[string]int64{"host": 500})
	if err != nil || len(e.Charges) != 6 {
		t.Fatal(err)
	}
	c := e.Charges[0]
	if _, err = c.Post(t.Context(), brokenProvider{ErrDenied}); err != ErrDenied {
		t.Fatal(err)
	}
	for _, test := range []struct {
		id  string
		err error
	}{{"id", nil}, {"id", ErrDenied}, {"", nil}} {
		if _, err = (Applied{c, test.id}).RecordCash(t.Context(), brokenProvider{test.err}, c.Actor, "record", c.Minor, start); err == nil {
			t.Fatal()
		}
	}
}
