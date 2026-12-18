package facade4togd

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/record"
	cal "github.com/sneat-co/sneat-ext-contracts/calendarius/calendariusmodels"
	calendar "github.com/sneat-co/sneat-ext-contracts/calendarius/facade4calendarius"
	ac "github.com/sneat-co/togethered/backend/activities4togd"
	"github.com/sneat-co/togethered/backend/models4togd"
)

type Directory func(context.Context, dal.ReadSession, string, string) (ac.Access, error)
type Activities struct {
	Facade
	Directory Directory
	Calendar  calendar.EventHappeningsFacade
	Ledger    ac.Provider
}
type Command struct {
	ac.Request
	Space, Event, Date, RequestID string
	Policy                        ac.Policy
	Spec                          cal.EventHappeningSpec
	Weekly                        bool
	Version                       int64
}
type EventSummary struct {
	ID, Title, Location, Date, Time, Zone string
	Minutes                               int
	Weekly                                bool
	Version                               int64
}
type ActivityView struct {
	Me, Status, Link, QR                string
	Open, Admin, Organizer              bool
	Balance                             int64
	People, States                      map[string]string
	Events                              []EventSummary
	Event                               *EventSummary
	Date                                string
	Start, Cutoff                       time.Time
	Policy                              ac.Policy
	Price, Limit                        int64
	Players, Queue, Committed           []string
	Replies                             map[string]ac.Reply
	Alerts                              []ac.Alert
	Watch                               ac.Watch
	Started, Locked, Cancelled, Pending bool
	Here                                map[string]bool
	Paid                                map[string]string
}

var validSpace = regexp.MustCompile("^[A-Za-z0-9_~-]{1,120}$")

func summary(e cal.EventHappening) EventSummary {
	return EventSummary{e.ID, e.Title, e.Location, e.Date, e.Time, e.TimeZone, e.DurationMinutes, e.Hierarchy.ParentHappeningID != "", e.Version}
}
func occurrence(e cal.EventHappening, date string) (time.Time, error) {
	if e.Status != "active" || !e.IsScheduled() {
		return time.Time{}, ac.ErrDenied
	}
	first, err := time.Parse(time.DateOnly, e.Date)
	if err != nil {
		return time.Time{}, err
	}
	day, err := time.Parse(time.DateOnly, date)
	if err != nil || day.Before(first) || date != e.Date && (e.Hierarchy.ParentHappeningID == "" || day.Weekday() != first.Weekday()) {
		return time.Time{}, ac.ErrDenied
	}
	zone, err := time.LoadLocation(e.TimeZone)
	if err != nil {
		return time.Time{}, err
	}
	local := date + " " + e.Time
	const layout = "2006-01-02 15:04"
	t, err := time.ParseInLocation(layout, local, zone)
	if date == e.Date {
		t, err = time.Parse(layout+"Z07:00", local+e.UTCOffset)
		t = t.In(zone)
	}
	if err != nil || t.Format(layout) != local {
		return time.Time{}, ac.ErrDenied
	}
	return t, nil
}
func state(ctx context.Context, tx dal.ReadwriteTransaction, space, id string, data any) (func() error, error) {
	entry := models4togd.ActivityEntry(space, id)
	if err := tx.Get(ctx, entry.Record); err == nil {
		if err = json.Unmarshal([]byte(entry.Data.Data), data); err != nil {
			return nil, err
		}
	} else if !record.IsNotFound(err) {
		return nil, err
	}
	return func() error {
		raw, err := json.Marshal(data)
		if err != nil {
			return err
		}
		entry.Data.Data = string(raw)
		if err = entry.Data.Validate(); err != nil {
			return err
		}
		return tx.Set(ctx, entry.Record)
	}, nil
}

type work func(ac.Access, *ac.Group, *ac.Game) error

func (f Activities) transaction(ctx context.Context, user string, c Command, start time.Time, write bool, fn work) error {
	return f.db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		a, err := f.Directory(ctx, tx, c.Space, user)
		if err != nil || a.ID == "" || a.Directory[a.ID].User != user {
			return ac.ErrDenied
		}
		if c.Action == "walk" || c.Action == "invite" || c.Action == "approve" {
			target, err := f.Directory(ctx, tx, c.Space, a.Directory[c.Target].User)
			if err != nil || target.ID == "" || target.ID != c.Target {
				return ac.ErrDenied
			}
		}
		g := ac.Group{Series: map[string]ac.Series{}}
		save, err := state(ctx, tx, c.Space, "group", &g)
		if err != nil {
			return err
		}
		var b *ac.Game
		var persist func() error
		if !start.IsZero() {
			if g.Status(a, a.ID) != "member" {
				return ac.ErrDenied
			}
			b, err = g.Game(a, c.Space, c.Event, c.Date, start)
			if err != nil {
				return err
			}
			persist, err = state(ctx, tx, c.Space, c.Event+"_"+c.Date, b)
			if err != nil {
				return err
			}
			if !b.Start.Equal(start) || b.Members[b.Collector].UserID != a.Directory[b.Collector].User {
				return ac.ErrDenied
			}
		}
		if err = fn(a, &g, b); err != nil || !write {
			return err
		}
		if persist != nil {
			if err = persist(); err != nil {
				return err
			}
		}
		return save()
	})
}
func (f Activities) Execute(ctx context.Context, user string, c Command, now time.Time) (v ActivityView, err error) {
	if user == "" || !validSpace.MatchString(c.Space) {
		return v, ac.ErrDenied
	}
	manage := slices.Contains([]string{"join", "invite", "approve", "decline", "access", "link"}, c.Action)
	err = f.transaction(ctx, user, c, time.Time{}, manage, func(a ac.Access, g *ac.Group, _ *ac.Game) error {
		if manage {
			if err := g.Manage(a, c.Request); err != nil {
				return err
			}
		}
		v = ActivityView{Me: a.ID, Admin: a.Admin, Open: g.Open, Status: g.Status(a, a.ID)}
		if v.Status != "member" {
			return nil
		}
		v.People = map[string]string{}
		v.States = map[string]string{}
		for k, p := range a.Directory {
			status := g.Status(a, k)
			if a.Admin || status == "member" {
				v.People[k] = p.Name
				v.States[k] = status
			}
		}
		v.Link = g.Link
		v.Balance = g.Balance
		for id := range g.Series {
			v.Events = append(v.Events, EventSummary{ID: id})
		}
		return nil
	})
	if err == nil && !manage && v.Status != "member" && c.Action != "view" {
		return v, ac.ErrDenied
	}
	if err != nil || manage || v.Status != "member" {
		return v, err
	}
	if c.Action == "create" {
		p := c.Policy
		if !v.Admin || p.Hours < 0 || p.Hours > 168 || !c.Spec.IsScheduled() {
			return v, ac.ErrDenied
		}
		test := ac.Group{Series: map[string]ac.Series{"new": {Policy: p, Collector: v.Me, User: user}}}
		if _, err = test.Game(ac.Access{Directory: map[string]ac.Contact{v.Me: {User: user}}}, c.Space, "new", c.Spec.Date, now); err != nil {
			return v, err
		}
		req := cal.CreateEventHappeningRequest{RequestID: c.RequestID, Spec: c.Spec}
		if c.Weekly {
			// Calendarius forbids a concrete time on the recurrence itself.
			if err = req.Validate(); err != nil {
				return v, err
			}
			parent, err := f.Calendar.CreateEventHappening(ctx, user, c.Space, cal.CreateEventHappeningRequest{
				RequestID: c.RequestID + "-weekly", Type: "recurring", Recurrence: &cal.EventHappeningRecurrence{Repeats: "weekly"},
				Spec: cal.EventHappeningSpec{Title: c.Spec.Title, Location: c.Spec.Location, TimeZone: c.Spec.TimeZone}})
			if err != nil {
				return v, err
			}
			req.ParentHappeningID = parent.Event.ID
			req.ExpectedParentVersion = parent.Event.Version
		}
		if err = req.Validate(); err != nil {
			return v, err
		}
		m, e := f.Calendar.CreateEventHappening(ctx, user, c.Space, req)
		if e != nil {
			return v, e
		}
		c.Event = m.Event.ID
		c.Date = m.Event.Date
		c.Action = "view"
		err = f.transaction(ctx, user, c, time.Time{}, true, func(a ac.Access, g *ac.Group, _ *ac.Game) error {
			if !a.Admin || a.ID != v.Me {
				return ac.ErrDenied
			}
			s := ac.Series{Policy: p, Collector: v.Me, User: user}
			if old, ok := g.Series[c.Event]; ok && old != s {
				return ac.ErrDenied
			}
			g.Series[c.Event] = s
			return nil
		})
		if err != nil {
			return v, err
		}
	} else if c.Event == "" {
		if c.Action != "view" {
			return v, ac.ErrDenied
		}
		list, e := f.Calendar.ListEventHappenings(ctx, user, c.Space)
		if e != nil {
			return v, e
		}
		ids := v.Events
		v.Events = nil
		for _, item := range list {
			if slices.ContainsFunc(ids, func(i EventSummary) bool { return i.ID == item.ID }) {
				v.Events = append(v.Events, summary(item))
			}
		}
		return v, nil
	} else if !slices.ContainsFunc(v.Events, func(i EventSummary) bool { return i.ID == c.Event }) {
		return v, ac.ErrDenied
	}
	event, e := f.Calendar.GetEventHappening(ctx, user, c.Space, c.Event)
	if e != nil {
		return v, e
	}
	if id := event.Hierarchy.ParentHappeningID; id != "" {
		parent, e := f.Calendar.GetEventHappening(ctx, user, c.Space, id)
		if e != nil || parent.Status != "active" || parent.Recurrence == nil || parent.Recurrence.Repeats != "weekly" {
			return v, ac.ErrDenied
		}
	}
	start, e := occurrence(event, c.Date)
	if e != nil {
		return v, e
	}
	if c.Action == "edit" {
		if !v.Admin {
			return v, ac.ErrDenied
		}
		m, e := f.Calendar.UpdateEventHappening(ctx, user, c.Space, c.Event, cal.UpdateEventHappeningRequest{RequestID: c.RequestID, ExpectedVersion: c.Version, Title: &c.Spec.Title, Location: &c.Spec.Location})
		if e != nil {
			return v, e
		}
		event = m.Event
		c.Action = "view"
	}
	item := summary(event)
	v.Event = &item
	v.Date = c.Date
	v.Events = nil
	var outbox map[string]*ac.Payment
	err = f.transaction(ctx, user, c, start, c.Action != "view", func(a ac.Access, g *ac.Group, b *ac.Game) error {
		if err := b.Apply(g, a, c.Request, now); err != nil {
			return err
		}
		b.Credit(g)
		project(&v, a, g, b, c.Event)
		outbox = b.Payments
		return nil
	})
	if err != nil || !v.Organizer || !v.Pending || !slices.Contains([]string{"start", "pay", "sync"}, c.Action) {
		return v, err
	}
	// External effects run outside retryable transactions. Save only confirmed
	// receipts, merging them into the latest occurrence without replacing RSVPs.
	for _, p := range outbox {
		if p.Obligation == "" {
			receipt, e := p.Charge.Post(ctx, f.Ledger)
			if e != nil {
				continue
			}
			p.Obligation = receipt.ObligationID
		}
		if !p.PaidAt.IsZero() && !p.Settled {
			_, e := (ac.Applied{Charge: p.Charge, ObligationID: p.Obligation}).RecordCash(ctx, f.Ledger, user, p.Charge.Key, p.Charge.Minor, p.PaidAt)
			p.Settled = e == nil
		}
	}
	err = f.transaction(ctx, user, c, start, true, func(a ac.Access, g *ac.Group, b *ac.Game) error {
		if err := mergeReceipts(a, b, outbox); err != nil {
			return err
		}
		b.Credit(g)
		project(&v, a, g, b, c.Event)
		return nil
	})
	return v, err
}
func project(v *ActivityView, a ac.Access, g *ac.Group, b *ac.Game, event string) {
	v.Balance = g.Balance
	v.Organizer = a.Admin && a.ID == b.Collector
	v.Start = b.Start
	v.Cutoff = b.Cutoff()
	v.Policy = g.Series[event].Policy
	v.Locked = !b.LockedAt.IsZero()
	v.Started = !b.StartedAt.IsZero()
	v.Cancelled = b.Cancelled
	v.Players = slices.Clone(b.Players)
	v.Queue = b.Queue
	v.Replies = b.Replies
	payers := slices.Clone(b.Players)
	if v.Locked {
		payers = slices.Clone(b.Committed)
	}
	if !v.Started {
		for k := range b.Walk {
			v.Players = append(v.Players, k)
			if !slices.Contains(payers, k) {
				payers = append(payers, k)
			}
		}
	}
	v.Committed = payers
	v.Price = b.Quote(max(b.Minimum, len(payers)))
	v.Limit = b.Ceiling()
	v.Watch = b.Watches[a.ID]
	v.Alerts = nil
	for _, alert := range b.Feed[a.ID] {
		if b.Allows(alert) {
			v.Alerts = append(v.Alerts, alert)
		}
	}
	v.Paid = map[string]string{}
	v.Pending = false
	if v.Organizer {
		v.Here = b.Here
	}
	for k, p := range b.Payments {
		if v.Organizer || k == a.ID {
			if !p.PaidAt.IsZero() {
				v.Paid[k] = p.Method
			}
			if p.Obligation == "" || !p.PaidAt.IsZero() && !p.Settled {
				v.Pending = true
			}
		}
	}
}

func mergeReceipts(a ac.Access, b *ac.Game, outbox map[string]*ac.Payment) error {
	if !a.Admin || a.ID != b.Collector {
		return ac.ErrDenied
	}
	for k, p := range outbox {
		next := b.Payments[k]
		if next == nil || next.Charge != p.Charge {
			return errors.New("charge changed")
		}
		if p.Obligation != "" {
			next.Obligation = p.Obligation
		}
		if p.Settled && p.PaidAt.Equal(next.PaidAt) {
			next.Settled = true
		}
	}
	return nil
}
