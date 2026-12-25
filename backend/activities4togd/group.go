package activities4togd

import (
	"errors"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

var ErrDenied = errors.New("group access required")

type Contact struct{ User, Name string }
type Access struct {
	ID        string
	Admin     bool
	Directory map[string]Contact
}
type Policy struct {
	Cost, Floor, Fixed       int64
	Minimum, Capacity, Hours int
}
type Series struct {
	Policy
	Collector, User string
}
type Group struct {
	Open       bool
	Membership map[string]string
	Bindings   map[string]string
	Series     map[string]Series
	Link       string
	Balance    int64
}
type Request struct {
	Action, Target, Value string
	Answer                Reply
	Limit                 int64
	Watch                 Watch
}

func (g *Group) Status(a Access, id string) string {
	if a.Admin && id == a.ID {
		return "member"
	}
	if c := a.Directory[id]; c.User != "" && c.User == g.Bindings[id] {
		return g.Membership[id]
	}
	return ""
}
func (g *Group) Manage(a Access, r Request) error {
	if g.Membership == nil {
		g.Membership = map[string]string{}
		g.Bindings = map[string]string{}
	}
	id := r.Target
	var status string
	if r.Action == "join" {
		id = a.ID
		if g.Status(a, id) == "member" {
			return nil
		}
		status = "pending"
		if g.Open || g.Status(a, id) == "invited" {
			status = "member"
		}
	} else {
		if !a.Admin {
			return ErrDenied
		}
		switch r.Action {
		case "access":
			if r.Value != "open" && r.Value != "closed" {
				return ErrDenied
			}
			g.Open = r.Value == "open"
			return nil
		case "link":
			if r.Value == "" {
				g.Link = ""
				return nil
			}
			link, err := PaymentURL(r.Value)
			if err != nil {
				return err
			}
			g.Link = link
			return nil
		case "invite":
			if g.Status(a, id) != "" {
				return ErrDenied
			}
			status = "invited"
		case "approve", "decline":
			if g.Status(a, id) != "pending" {
				return ErrDenied
			}
			if r.Action == "approve" {
				status = "member"
			}
		default:
			return ErrDenied
		}
	}
	if a.Directory[id].User == "" {
		return ErrDenied
	}
	g.Membership[id] = status
	g.Bindings[id] = a.Directory[id].User
	return nil
}

type Payment struct {
	Charge     Charge
	Obligation string
	PaidAt     time.Time
	Method     string
	Settled    bool
}
type Game struct {
	*Session
	Here     map[string]bool
	Walk     map[string]int64
	Payments map[string]*Payment
	Feed     map[string][]Alert
	Credited bool
}

func (g *Group) Game(a Access, space, event, date string, start time.Time) (*Game, error) {
	p, ok := g.Series[event]
	if !ok || a.Directory[p.Collector].User != p.User {
		return nil, ErrDenied
	}
	delay := time.Duration(p.Hours) * time.Hour
	s, err := New(Terms{Space: space, Occurrence: event + "/" + date, Collector: p.Collector, Start: start, Before: &delay, Cost: p.Cost, Floor: p.Floor, Fixed: p.Fixed, Minimum: p.Minimum, Capacity: p.Capacity}, map[string]Person{p.Collector: {p.User, true}})
	if err != nil {
		return nil, err
	}
	return &Game{s, map[string]bool{}, map[string]int64{}, map[string]*Payment{}, map[string][]Alert{}, false}, nil
}
func (b *Game) Apply(g *Group, a Access, r Request, now time.Time) error {
	id := a.ID
	if g.Status(a, id) != "member" {
		return ErrDenied
	}
	for k, c := range a.Directory {
		if g.Status(a, k) == "member" {
			if prev, ok := b.Members[k]; ok && prev.UserID != c.User {
				return ErrDenied
			}
			b.Members[k] = Person{c.User, true}
		}
	}
	b.Tick(now)
	var e Effects
	var err error
	switch r.Action {
	case "view":
		return nil
	case "rsvp":
		if _, ok := b.Walk[id]; ok {
			return ErrDenied
		}
		// Walk-ins already occupy seats even before the organiser finalises debts.
		b.Capacity -= len(b.Walk)
		e, err = b.Respond(id, r.Answer, r.Limit, now)
		b.Capacity += len(b.Walk)
	case "watch":
		return b.WatchFor(id, r.Watch)
	default:
		if !a.Admin || id != b.Collector || b.Cancelled {
			return ErrDenied
		}
		target := r.Target
		switch r.Action {
		case "lock":
			return b.Lock(id, now)
		case "cancel":
			return b.Cancel(id)
		case "walk":
			if !b.StartedAt.IsZero() || g.Status(a, target) != "member" || slices.Contains(b.Players, target) || len(b.Players)+len(b.Walk) >= b.Capacity || r.Limit != b.Ceiling() {
				return ErrDenied
			}
			b.Walk[target] = r.Limit
			b.Here[target] = true
			b.Queue = remove(b.Queue, target)
		case "here":
			if !slices.Contains(b.Players, target) && b.Walk[target] == 0 {
				return ErrDenied
			}
			b.Here[target] = true
		case "start":
			e, err = b.StartGame(id, now, b.Walk)
			if err == nil {
				for _, c := range e.Charges {
					b.Payments[c.From] = &Payment{Charge: c}
				}
			}
		case "pay":
			p := b.Payments[target]
			if p == nil || !p.PaidAt.IsZero() || r.Value != "cash" && r.Value != "revolut" {
				return ErrDenied
			}
			p.PaidAt = now.UTC()
			p.Method = r.Value
			if slices.Contains(b.Players, target) {
				b.Here[target] = true
			}
		case "sync":
			if b.StartedAt.IsZero() {
				return ErrDenied
			}
		default:
			return ErrDenied
		}
	}
	if err != nil {
		return err
	}
	for _, alert := range e.Alerts {
		list := append(b.Feed[alert.Recipient], alert)
		b.Feed[alert.Recipient] = list[max(0, len(list)-12):]
	}
	return nil
}
func (b *Game) Credit(g *Group) {
	if b.Credited || b.StartedAt.IsZero() {
		return
	}
	for _, p := range b.Payments {
		if !p.Settled {
			return
		}
	}
	g.Balance += b.Price*int64(len(b.Committed)) - b.Cost
	b.Credited = true
}

var revtag = regexp.MustCompile("^[A-Za-z0-9_-]{1,60}$")

func PaymentURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	tag := strings.TrimPrefix(raw, "@")
	if revtag.MatchString(tag) {
		return "https://revolut.me/" + tag, nil
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 512 || u.Scheme != "https" || u.User != nil || u.Host != "revolut.me" && u.Host != "revolut.com" && u.Host != "www.revolut.com" || len(u.Path) < 2 || strings.ContainsAny(u.Path, " \\") {
		return "", errors.New("enter a Revtag or a full HTTPS Revolut link")
	}
	if u.Host == "revolut.me" && !revtag.MatchString(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/")) {
		return "", errors.New("check the Revolut.me link")
	}
	if u.Host != "revolut.me" && !strings.HasPrefix(u.Path, "/payment-link/") && !strings.HasPrefix(u.Path, "/pay/") {
		return "", errors.New("use a Revolut payment link")
	}
	return u.String(), nil
}
