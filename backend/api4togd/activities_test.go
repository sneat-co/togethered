package api4togd

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	ac "github.com/sneat-co/togethered/backend/activities4togd"
	f "github.com/sneat-co/togethered/backend/facade4togd"
)

func TestActivitiesAPI(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	svc := f.Activities{Facade: f.NewFacade(db, nil, nil, nil, nil), Directory: func(context.Context, dal.ReadSession, string, string) (ac.Access, error) {
		return ac.Access{ID: "c", Admin: true, Directory: map[string]ac.Contact{"c": {User: "user"}}}, nil
	}}
	for _, tc := range []struct {
		method, user, body string
		status             int
	}{
		{"GET", "user", "", 405}, {"POST", "", "", 401}, {"POST", "user", `{"Admin":true}`, 400}, {"POST", "error", "{}", 503}, {"POST", "user", "{}", 403},
		{"POST", "user", `{"Space":"s","Action":"link","Value":"bad link"}`, 409},
		{"POST", "user", `{"Space":"s","Action":"link","Value":"@sample"}`, 200}} {
		w := httptest.NewRecorder()
		ActivitiesHandler(func(context.Context) (f.Activities, error) {
			if tc.user == "error" {
				return svc, ac.ErrDenied
			}
			return svc, nil
		}, testIdentity(tc.user))(w, httptest.NewRequest(tc.method, ActivitiesPath, strings.NewReader(tc.body)))
		if w.Code != tc.status || w.Code == 200 && !strings.Contains(w.Body.String(), "data:image/png;base64,") {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
