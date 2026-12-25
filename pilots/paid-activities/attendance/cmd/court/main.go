// Private, stateless court-side demo. The browser supplies a simulated command
// history, never an authenticated identity. No connection to a real ledger.
package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	qr "github.com/skip2/go-qrcode"
	debt "github.com/sneat-co/sneat-ext-contracts/debtus/contract4debtus"
	game "github.com/sneat-co/togethered/pilots/paid-activities/attendance"
)

//go:embed index.html
var page []byte

type row struct {
	ID, Name      string
	WalkIn, Here  bool
	Cash, Applied int64
}
type action struct {
	Kind, ID, Name string
	Hours          int
	Watch          game.Watch
	Answer         game.Reply
}
type board struct {
	Rows            []*row
	Started, Locked bool
	Price           int64
	Alerts          []game.Alert
	Watch           game.Watch
	GuestAnswer     game.Reply
	Cutoff          string
}

var start = time.Date(2026, 12, 22, 21, 0, 0, 0, time.UTC)
var names = []string{"Aoife Byrne", "Ben Walsh", "Cian Murphy", "Dara Ryan", "Eva Collins", "Finn Hayes", "Grace Kelly"}

// fake is restricted to this executable. It returns contract-shaped sample
// receipts so every simulated payment exercises the real adapter's validators.
type fake struct {
	lines map[string]debt.ObligationLine
}

func (f fake) ReconcileSourceObligations(_ context.Context, r debt.ReconcileSourceObligationsRequest) (debt.ReconcileSourceObligationsResult, error) {
	if err := r.Validate(); err != nil {
		return debt.ReconcileSourceObligationsResult{}, err
	}
	line := r.DesiredLines[0]
	f.lines[r.OperationKey] = line
	return debt.ReconcileSourceObligationsResult{PostingStatus: debt.PostingStatusApplied, AppliedReceipt: &debt.SourceObligationsReceipt{ReceiptID: r.OperationKey, Source: r.Source, Revision: 1, OperationKey: r.OperationKey, InputDigest: r.InputDigest, Obligations: []debt.ObligationResult{{LineID: line.LineID, ObligationIDs: []string{r.OperationKey}}}}}, nil
}
func (f fake) RecordSourceObligationRepayment(_ context.Context, r debt.RecordSourceObligationRepaymentRequest) (debt.RecordSourceObligationRepaymentResult, error) {
	l := f.lines[r.ObligationID]
	if err := r.Validate(); err != nil {
		return debt.RecordSourceObligationRepaymentResult{}, err
	}
	if fmt.Sprint(l.AmountMinor) != string(r.AmountMinor) {
		return debt.RecordSourceObligationRepaymentResult{}, errors.New("expected exact cash")
	}
	return debt.RecordSourceObligationRepaymentResult{
		ContractVersion: 1, Source: r.Source, OperationKey: r.OperationKey,
		Obligation: debt.SourceObligationStatus{LineID: l.LineID, ObligationIDs: []string{r.ObligationID}, Debtor: l.Debtor, Creditor: l.Creditor, Currency: "EUR", PrincipalMinor: l.AmountMinor, RepaidMinor: l.AmountMinor, Status: debt.SettlementStatusSettled, RepaymentCapability: &debt.SourceObligationRepaymentCapability{CanRecordRepayment: true}},
		Repayment:  debt.SourceObligationActivity{ActivityID: r.OperationKey, RootActivityID: r.ObligationID, LineIDs: []string{l.LineID}, Kind: debt.SourceActivityRepayment, From: l.Debtor, To: l.Creditor, Currency: "EUR", AmountMinor: l.AmountMinor, ActorUserID: r.ActorUserID, OccurredAt: r.RepaidAt},
	}, nil
}

func replay(actions []action) (board, error) {
	var b board
	hours := 3
	if len(actions) > 0 && actions[0].Kind == "policy" {
		hours = actions[0].Hours
		actions = actions[1:]
	}
	if hours < 0 || hours > 24 {
		return b, errors.New("Use 0–24 hours")
	}
	delay := time.Duration(hours) * time.Hour
	before := start.Add(-25 * time.Hour)
	members := map[string]game.Person{"host": {UserID: "host", Visible: true}, "guest": {UserID: "guest", Visible: true}}
	for j, name := range names {
		id := fmt.Sprint(j + 1)
		members[id] = game.Person{UserID: id, Visible: true}
		b.Rows = append(b.Rows, &row{ID: id, Name: name})
	}
	s, err := game.New(game.Terms{Space: "social-basketball", Occurrence: "pilot-tuesday", Collector: "host", Cost: 3000, Floor: 400, Minimum: 6, Capacity: 12, Start: start, Before: &delay}, members)
	if err != nil {
		return b, err
	}
	b.Cutoff = s.Cutoff().Format("Mon 15:04")
	for _, p := range b.Rows {
		if _, err = s.Respond(p.ID, game.Yes, s.Ceiling(), before); err != nil {
			return b, err
		}
	}
	walk := map[string]int64{}
	provider := fake{map[string]debt.ObligationLine{}}
	posted := map[string]game.Applied{}
	b.Price = s.Quote(len(b.Rows))
	for i, a := range actions {
		var target *row
		for _, p := range b.Rows {
			if p.ID == a.ID {
				target = p
			}
		}
		switch a.Kind {
		case "lock":
			if b.Locked {
				return b, errors.New("Already locked")
			}
			if err = s.Lock("host", before.Add(time.Minute)); err != nil {
				return b, err
			}
			b.Locked = true
		case "walk", "walkPaid":
			name := strings.TrimSpace(a.Name)
			if b.Started || len(b.Rows) >= s.Capacity || len(name) == 0 || len([]rune(name)) > 50 {
				return b, errors.New("Check name, capacity and start status")
			}
			for _, p := range b.Rows {
				if strings.EqualFold(name, p.Name) {
					return b, errors.New("Already on the list. Add an initial to distinguish players.")
				}
			}
			id := fmt.Sprintf("w%d", i)
			s.Members[id] = game.Person{UserID: id, Visible: true}
			walk[id] = s.Ceiling()
			target = &row{ID: id, Name: name, Here: true, WalkIn: true}
			b.Rows = append(b.Rows, target)
			b.Price = s.Quote(len(b.Rows))
			if a.Kind == "walkPaid" {
				target.Cash = b.Price
			}
		case "here", "pay", "return", "absent":
			if target == nil {
				return b, errors.New("Unknown player")
			}
			switch a.Kind {
			case "pay":
				if target.Cash != 0 {
					return b, errors.New("Cash already recorded")
				}
				target.Here = true
				target.Cash = b.Price
			case "here":
				target.Here = true
			case "absent":
				target.Here = false
			case "return":
				if !b.Started || target.Cash <= b.Price {
					return b, errors.New("No change due")
				}
				target.Cash = b.Price
			}
		case "start":
			if b.Started {
				return b, errors.New("Already started")
			}
			effects, err := s.StartGame("host", start, walk)
			if err != nil {
				return b, err
			}
			b.Started = true
			b.Locked = true
			b.Price = s.Price
			for _, charge := range effects.Charges {
				applied, err := charge.Post(context.Background(), provider)
				if err != nil {
					return b, err
				}
				posted[charge.From] = applied
			}
		case "watch":
			if err = s.WatchFor("1", a.Watch); err != nil {
				return b, err
			}
			b.Watch = a.Watch
		case "guest":
			if a.ID != "guest" || b.Locked {
				return b, errors.New("Use the alerts example before locking")
			}
			e, err := s.Respond("guest", a.Answer, s.Ceiling(), before)
			if err != nil {
				return b, err
			}
			b.GuestAnswer = a.Answer
			b.Alerts = append(b.Alerts, e.Alerts...)
			if a.Answer == game.Yes && target == nil {
				if len(b.Rows) >= s.Capacity {
					return b, errors.New("Session full")
				}
				b.Rows = append(b.Rows, &row{ID: "guest", Name: "Jamie Lee"})
			} else if a.Answer != game.Yes && target != nil {
				if target.Cash != 0 || target.Here {
					return b, errors.New("Undo Jamie’s check-in first")
				}
				for _, p := range b.Rows {
					if p.Cash > 0 && p.Cash < s.Quote(len(b.Rows)-1) {
						return b, errors.New("Undo the early payment before testing a higher share")
					}
				}
				for j, p := range b.Rows {
					if p.ID == "guest" {
						b.Rows = append(b.Rows[:j], b.Rows[j+1:]...)
						break
					}
				}
			}
			b.Price = s.Quote(len(b.Rows))
		default:
			return b, errors.New("Unknown action")
		}
		if b.Started {
			for _, p := range b.Rows {
				if p.Cash >= b.Price && p.Applied == 0 {
					_, err = posted[p.ID].RecordCash(context.Background(), provider, "host", "cash-"+p.ID, b.Price, start)
					if err != nil {
						return b, err
					}
					p.Applied = b.Price
				}
			}
		}
	}
	return b, nil
}

var revtag = regexp.MustCompile("^[A-Za-z0-9_-]{1,60}$")

func paymentURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	tag := strings.TrimPrefix(raw, "@")
	if revtag.MatchString(tag) {
		return "https://revolut.me/" + tag, nil
	}
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 512 || u.Scheme != "https" || u.User != nil || u.Host != "revolut.me" && u.Host != "revolut.com" && u.Host != "www.revolut.com" || len(u.Path) < 2 || strings.ContainsAny(u.Path, " \\") {
		return "", errors.New("Enter a Revtag or a full HTTPS Revolut link")
	}
	if u.Host == "revolut.me" && !revtag.MatchString(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/")) {
		return "", errors.New("Check the Revolut.me link")
	}
	if u.Host != "revolut.me" && !strings.HasPrefix(u.Path, "/payment-link/") && !strings.HasPrefix(u.Path, "/pay/") {
		return "", errors.New("Use a Revolut payment link")
	}
	return u.String(), nil
}
func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Robots-Tag", "noindex, nofollow")
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/", "/court", "/court/":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(page)
		case "/court/qr":
			var input struct{ Value string }
			if r.Method != "POST" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048)).Decode(&input) != nil {
				http.Error(w, "Invalid input", 400)
				return
			}
			link, err := paymentURL(input.Value)
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			png, err := qr.Encode(link, qr.Medium, 480)
			if err != nil {
				http.Error(w, "Could not generate code", 400)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{"link": link, "image": png})
		case "/court/replay":
			var actions []action
			if r.Method != "POST" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&actions) != nil || len(actions) > 200 {
				http.Error(w, "Invalid demo history", 400)
				return
			}
			b, err := replay(actions)
			if err != nil {
				http.Error(w, err.Error(), 422)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(b)
		case "/caherconlish", "/caherconlish-centre", "/caherconlish/social-basketball":
			if p := os.Getenv("NOTICEBOARD_PREVIEW_FILE"); p != "" {
				http.ServeFile(w, r, p)
				return
			}
			http.NotFound(w, r)
		default:
			http.NotFound(w, r)
		}
	})
	addr := os.Getenv("COURT_ADDR")
	if addr == "" {
		addr = "127.0.0.1:3000"
	}
	server := http.Server{Addr: addr, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
