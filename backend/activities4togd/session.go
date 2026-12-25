// Package activities4togd owns occurrence-level participation.
// The host supplies verified contact bindings, trusted time and a serialized
// transaction over one occurrence. Nothing here directly writes a ledger.
package activities4togd

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"
)

type Reply string

const (
	Yes   Reply = "yes"
	No    Reply = "no"
	Maybe Reply = "maybe"
)

type Terms struct {
	Space, Occurrence, Collector string
	Start                        time.Time
	// A nil offset means manual lock only. Start is always a hard stop.
	Before             *time.Duration
	Cost, Floor, Fixed int64 // EUR cents; zero Fixed selects a shared price
	Minimum, Capacity  int
}
type Person struct {
	UserID  string
	Visible bool // authorised for the group roster, including alerts
}
type Watch struct {
	Replies      bool
	People       []string // empty selects any other visible member
	Answers      []Reply  // empty selects any changed response
	Above, Below *int
}
type Alert struct {
	ID, Recipient, Subject string
	Answer                 Reply
	Count                  int
	Kind                   string
}
type Charge struct {
	Key, Space, Actor, From, To, Reason string
	Minor                               int64
}
type Session struct {
	Terms
	Members                   map[string]Person
	Replies                   map[string]Reply
	Watches                   map[string]Watch
	Players, Queue, Committed []string
	Holds                     map[string]int64
	LockedAt, StartedAt       time.Time
	Price                     int64
	Revision                  uint64
	Cancelled                 bool
}
type Effects struct {
	Charges []Charge
	Alerts  []Alert
}

func key(parts ...any) string {
	encoded, _ := json.Marshal(parts)
	return fmt.Sprintf("%x", sha256.Sum256(encoded))
}
func New(t Terms, members map[string]Person) (*Session, error) {
	if t.Space == "" || t.Occurrence == "" || t.Start.IsZero() || members[t.Collector].UserID == "" || t.Before != nil && *t.Before < 0 || t.Capacity < t.Minimum || t.Capacity > 100 || t.Minimum < 1 || t.Cost < 0 || t.Floor < 0 || t.Fixed < 0 || max(t.Cost, t.Floor, t.Fixed) > 10000000 {
		return nil, errors.New("invalid session terms")
	}
	seen := map[string]bool{}
	for id, p := range members {
		if id == "" || p.UserID == "" || seen[p.UserID] {
			return nil, errors.New("invalid contact binding")
		}
		seen[p.UserID] = true
	}
	return &Session{Terms: t, Members: members, Replies: map[string]Reply{}, Watches: map[string]Watch{}, Holds: map[string]int64{}}, nil
}

func (s *Session) Cutoff() time.Time {
	if !s.LockedAt.IsZero() {
		return s.LockedAt
	}
	if s.Before == nil {
		return s.Start
	}
	return s.Start.Add(-*s.Before)
}
func (s *Session) Quote(n int) int64 {
	if n <= 0 {
		return 0
	}
	rate := s.Fixed
	if rate == 0 {
		rate = max(s.Floor, (s.Cost+int64(n)-1)/int64(n))
	}
	return (rate + 99) / 100 * 100
}

// The largest possible share at a viable turnout. Every Yes, including a
// waitlisted Yes, consents to this ceiling under immutable occurrence terms.
func (s *Session) Ceiling() int64 { return s.Quote(s.Minimum) }

func (s *Session) WatchFor(id string, w Watch) error {
	if s.Members[id].UserID == "" {
		return errors.New("unknown member")
	}
	for _, p := range w.People {
		if p == id || !s.Members[p].Visible {
			return errors.New("member unavailable")
		}
	}
	for _, r := range w.Answers {
		if r != Yes && r != No && r != Maybe {
			return errors.New("invalid reply filter")
		}
	}
	for _, n := range []*int{w.Above, w.Below} {
		if n != nil && (*n < 0 || *n > s.Capacity) {
			return errors.New("invalid threshold")
		}
	}
	if !w.Replies && w.Above == nil && w.Below == nil {
		delete(s.Watches, id)
	} else {
		s.Watches[id] = w
	}
	return nil
}

// Check both when enqueuing and before delivery. Only the group-visible
// admitted roster contributes to alerts. No payment information is included.
func (s *Session) Allows(a Alert) bool {
	w, ok := s.Watches[a.Recipient]
	if !ok || s.Members[a.Recipient].UserID == "" {
		return false
	}
	switch a.Kind {
	case "reply":
		return w.Replies && a.Subject != a.Recipient && s.Members[a.Subject].Visible && (len(w.People) == 0 || slices.Contains(w.People, a.Subject)) && (len(w.Answers) == 0 || slices.Contains(w.Answers, a.Answer))
	case "above":
		return w.Above != nil && a.Count > *w.Above
	case "below":
		return w.Below != nil && a.Count < *w.Below
	}
	return false
}
func (s *Session) visibleCount() int {
	n := 0
	for _, p := range s.Players {
		if s.Members[p].Visible {
			n++
		}
	}
	return n
}
func (s *Session) notify(e *Effects, id string, before int) {
	n := s.visibleCount()
	for recipient, w := range s.Watches {
		add := func(kind, subject string, r Reply) {
			a := Alert{key(s.Space, s.Occurrence, s.Revision, recipient, kind), recipient, subject, r, n, kind}
			if s.Allows(a) {
				e.Alerts = append(e.Alerts, a)
			}
		}
		if id != "" {
			add("reply", id, s.Replies[id])
		}
		if w.Above != nil && before <= *w.Above && n > *w.Above {
			add("above", "", "")
		}
		if w.Below != nil && before >= *w.Below && n < *w.Below {
			add("below", "", "")
		}
	}
}

// Tick fixes cancellation liability only. A timer must never bill a game
// that may not take place or whose walk-ins have not yet been registered.
func (s *Session) Tick(now time.Time) {
	if !s.Cancelled && s.LockedAt.IsZero() && !now.Before(s.Cutoff()) {
		s.freeze(s.Cutoff())
	}
}

func (s *Session) Lock(actor string, now time.Time) error {
	if actor != s.Collector || now.IsZero() || s.Cancelled {
		return errors.New("organiser required for active game")
	}
	s.Tick(now)
	if !s.LockedAt.IsZero() {
		return nil
	}
	if len(s.Players) < s.Minimum {
		return errors.New("minimum turnout not reached")
	}
	s.freeze(now)
	return nil
}

func (s *Session) freeze(at time.Time) {
	s.LockedAt = at
	s.Revision++
	s.Committed = slices.Clone(s.Players)
	for _, p := range s.Queue {
		delete(s.Holds, p)
	}
	s.Queue = nil
}

// Cancel before the organiser starts play releases even locked commitments.
// Reversing an already applied obligation requires a separate Debtus flow.
func (s *Session) Cancel(actor string) error {
	if actor != s.Collector || !s.StartedAt.IsZero() {
		return errors.New("cannot cancel")
	}
	if !s.Cancelled {
		s.Cancelled = true
		s.Revision++
		s.Players = nil
		s.Queue = nil
		s.Committed = nil
		clear(s.Holds)
	}
	return nil
}

// StartGame receives the final, consented walk-ins in the same transaction
// as the start decision. Keys are verified group contact IDs and values are
// their accepted EUR-cent limits. No participant is inferred from a headcount.
// Keep the returned charges in a transactional outbox with the session.
func (s *Session) StartGame(actor string, now time.Time, walkIns map[string]int64) (Effects, error) {
	var e Effects
	if actor != s.Collector || s.Cancelled || now.Before(s.Start) {
		return e, errors.New("only the organiser can start a scheduled game at or after start time")
	}
	if !s.StartedAt.IsZero() {
		return e, errors.New("already started")
	}
	s.Tick(now)
	roster := slices.Clone(s.Players)
	payers := slices.Clone(s.Committed)
	var arrivals []string
	for id := range walkIns {
		if _, ok := s.Members[id]; !ok || slices.Contains(roster, id) {
			return e, errors.New("unknown or duplicate walk-in")
		}
		arrivals = append(arrivals, id)
	}
	slices.Sort(arrivals)
	for _, id := range arrivals {
		roster = append(roster, id)
		// A participant who withdrew after cutoff and came back pays only once.
		if !slices.Contains(payers, id) {
			payers = append(payers, id)
		}
	}
	if len(roster) < s.Minimum || len(roster) > s.Capacity {
		return e, errors.New("check final turnout and venue capacity")
	}
	price := s.Quote(len(payers))
	for _, id := range payers {
		limit, ok := s.Holds[id]
		if walkLimit, arrived := walkIns[id]; arrived {
			if !ok || walkLimit < limit {
				limit = walkLimit
			}
			ok = true
		}
		if !ok || price > limit {
			return Effects{}, errors.New("share exceeds participant consent")
		}
		if id == s.Collector || price == 0 {
			continue
		}
		e.Charges = append(e.Charges, Charge{key(s.Space, s.Occurrence, id, "game-start"), s.Space, s.Members[s.Collector].UserID, id, s.Collector, "game-start", price})
	}
	before := s.visibleCount()
	s.StartedAt = now
	s.Revision++
	s.Price = price
	s.Players = roster
	s.Committed = payers
	clear(s.Holds)
	s.notify(&e, "", before)
	return e, nil
}

func remove(list []string, p string) []string {
	if i := slices.Index(list, p); i >= 0 {
		return slices.Delete(list, i, i+1)
	}
	return list
}

// actor is the authenticated participant's contact, never a request-supplied
// impersonation. The host checks consent and stores state and effects atomically.
func (s *Session) Respond(actor string, r Reply, agreedMax int64, now time.Time) (Effects, error) {
	if s.Members[actor].UserID == "" || now.IsZero() || r != Yes && r != Maybe && r != No {
		return Effects{}, errors.New("invalid RSVP")
	}
	var e Effects
	s.Tick(now)
	if s.Cancelled || !now.Before(s.Start) {
		return e, errors.New("session closed")
	}
	if s.Replies[actor] == r {
		return e, nil
	}
	if r == Yes && !s.LockedAt.IsZero() {
		return e, errors.New("roster locked")
	}
	if r == Yes && agreedMax != s.Ceiling() {
		return e, errors.New("confirm the current maximum share")
	}
	before := s.visibleCount()
	s.Revision++
	s.Replies[actor] = r
	s.Queue = remove(s.Queue, actor)
	if s.LockedAt.IsZero() {
		delete(s.Holds, actor)
	}
	if r == Yes {
		s.Holds[actor] = agreedMax
		if len(s.Players) < s.Capacity {
			s.Players = append(s.Players, actor)
		} else {
			s.Queue = append(s.Queue, actor)
		}
	} else if slices.Contains(s.Players, actor) {
		s.Players = remove(s.Players, actor)
		if s.LockedAt.IsZero() {
			if len(s.Queue) > 0 {
				next := s.Queue[0]
				s.Queue = s.Queue[1:]
				s.Players = append(s.Players, next)
			}
		}
	}
	s.notify(&e, actor, before)
	return e, nil
}
