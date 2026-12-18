package activities4togd

import (
	"testing"
	"time"
)

func TestAdmission(t *testing.T) {
	dir := map[string]Contact{"host": {"u", "host"}, "a": {"a", "player"}}
	h := Access{"host", true, dir}
	p := Access{"a", false, dir}
	var g Group
	do := func(a Access, action, value, want string, ok bool) {
		t.Helper()
		err := g.Manage(a, Request{Action: action, Value: value, Target: "a"})
		if (err == nil) != ok || g.Status(p, "a") != want {
			t.Fatalf("%s %v %+v", action, err, g)
		}
	}
	do(p, "access", "open", "", false)
	do(h, "access", "bad", "", false)
	do(h, "oops", "", "", false)
	do(h, "approve", "", "", false)
	do(p, "join", "", "pending", true)
	do(h, "invite", "", "pending", false)
	do(h, "decline", "", "", true)
	do(h, "invite", "", "invited", true)
	do(p, "join", "", "member", true)
	do(p, "join", "", "member", true)
	dir["a"] = Contact{"new", "new"}
	do(p, "join", "", "pending", true)
	do(h, "approve", "", "member", true)
	do(h, "access", "open", "member", true)
	do(h, "link", "@test", "member", true)
	do(h, "link", "bad link", "member", false)
	do(h, "link", "", "member", true)
	delete(dir, "a")
	do(p, "join", "", "", false)
	for _, link := range []string{"https://revolut.me/a/b", "https://revolut.me.example.org/demo", "https://revolut.com/help", "http://revolut.me/demo"} {
		if _, e := PaymentURL(link); e == nil {
			t.Fatal(link)
		}
	}
	if u, e := PaymentURL("https://revolut.me/test"); e != nil || u != "https://revolut.me/test" {
		t.Fatal(u, e)
	}
}
func TestControls(t *testing.T) {
	d := map[string]Contact{"host": {"user-host", "host"}, "a": {"user-a", "A"}, "b": {"user-b", "B"}}
	h := Access{"host", true, d}
	a := Access{"a", false, d}
	b := Access{"b", false, d}
	g := Group{Open: true, Series: map[string]Series{"game": {Policy{3000, 400, 0, 2, 3, 3}, "host", "user-host"}}}
	if _, err := g.Game(h, "s", "no", "d", start); err == nil {
		t.Fatal("missing series")
	}
	if _, err := g.Game(h, "", "game", "d", start); err == nil {
		t.Fatal("missing space")
	}
	s, err := g.Game(h, "s", "game", "d", start)
	if err != nil {
		t.Fatal(err)
	}
	now := early
	do := func(w Access, action, id string, ok bool) {
		t.Helper()
		err := s.Apply(&g, w, Request{Action: action, Target: id, Value: "cash", Limit: 1500, Answer: Yes, Watch: Watch{Replies: true}}, now)
		if (err == nil) != ok {
			t.Fatalf("%s %v", action, err)
		}
	}
	do(a, "view", "", false)
	for _, p := range []Access{a, b} {
		if err = g.Manage(p, Request{Action: "join"}); err != nil {
			t.Fatal(err)
		}
	}
	do(a, "view", "", true)
	do(a, "start", "", false)
	do(h, "unknown", "", false)
	do(h, "sync", "", false)
	do(h, "here", "a", false)
	do(b, "watch", "", true)
	do(a, "rsvp", "", true)
	do(h, "here", "a", true)
	do(h, "walk", "a", false)
	do(h, "walk", "b", true)
	do(b, "rsvp", "", false)
	do(h, "lock", "", false)
	do(h, "start", "", false)
	now = start
	do(h, "start", "", true)
	do(h, "sync", "", true)
	do(h, "pay", "a", true)
	do(h, "pay", "a", false)
	s.Credit(&g)
	for _, p := range s.Payments {
		p.Settled = true
	}
	s.Credit(&g)
	s.Credit(&g)
	if !s.Credited || len(s.Feed["b"]) == 0 {
		t.Fatal("missing effects")
	}
	s.Members["a"] = Person{"changed", true}
	do(h, "view", "", false)
	s, _ = g.Game(h, "s", "game", "d", start)
	do(h, "cancel", "", true)
}
func TestRejectInvalid(t *testing.T) {
	s := pilot(t)
	if s.Quote(0) != 0 {
		t.Fatal()
	}
	m := map[string]Person{"host": {"u", true}, "dup": {"u", true}}
	if _, e := New(s.Terms, m); e == nil {
		t.Fatal()
	}
	n := -1
	for _, w := range []Watch{{Above: &n}, {Answers: []Reply{"x"}}, {People: []string{"a"}}, {}} {
		_ = s.WatchFor("missing", w)
		_ = s.WatchFor("a", w)
	}
	_ = s.Allows(Alert{})
	_, _ = s.Respond("bad", Yes, 0, early)
	_, _ = s.Respond("a", Yes, 0, early)
	_, _ = s.Respond("a", Yes, 500, start)
	_ = s.Lock("host", start)
	_, _ = s.StartGame("host", start, map[string]int64{"bad": 10})
	s = pilot(t)
	join(t, s, "abcdef")
	s.Holds["b"] = 1
	_, _ = s.StartGame("host", start, nil)
	_, _ = s.StartGame("host", start, map[string]int64{"a": 1})
	_ = s.Cancel("bad")
	if _, err := (Applied{}).RecordCash(t.Context(), nil, "", "", 0, time.Time{}); err == nil {
		t.Fatal()
	}
	if _, err := (Charge{}).Post(t.Context(), nil); err == nil {
		t.Fatal()
	}
}
