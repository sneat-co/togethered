package api4togd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	qr "github.com/skip2/go-qrcode"
	"github.com/sneat-co/sneat-go-core/facade"
	ac "github.com/sneat-co/togethered/backend/activities4togd"
	"github.com/sneat-co/togethered/backend/facade4togd"
)

const ActivitiesPath = "/v0/api4togd/activities"

type ActivityProvider func(context.Context) (facade4togd.Activities, error)

func ActivitiesHandler(provider ActivityProvider, identity Identity) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		if r.Method != "POST" {
			writeError(w, 405, "POST required")
			return
		}
		user, ok := identity.UserID(r.Context(), bearerToken(r))
		if !ok || user == "" {
			writeError(w, 401, "Sign in required")
			return
		}
		var cmd facade4togd.Command
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		dec.DisallowUnknownFields()
		if dec.Decode(&cmd) != nil {
			writeError(w, 400, "Invalid activity command")
			return
		}
		svc, err := provider(r.Context())
		if err != nil {
			writeError(w, 503, "Activities unavailable")
			return
		}
		v, err := svc.Execute(facade.NewContextWithUserID(r.Context(), user), user, cmd, time.Now().UTC())
		if errors.Is(err, ac.ErrDenied) {
			writeError(w, 403, "Check group membership and event permissions")
			return
		}
		if err != nil {
			writeError(w, 409, "Could not complete the action. Refresh and check the schedule, cutoff and turnout.")
			return
		}
		if v.Link != "" {
			if png, e := qr.Encode(v.Link, qr.Medium, 480); e == nil {
				v.QR = "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
			}
		}
		writeJSON(w, 200, v)
	}
}
