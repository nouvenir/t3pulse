package bridge

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

func TestPagedDiscovery(t *testing.T) {
	c, s, _ := setup(t)
	for _, broken := range []bool{false, true} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var rpc struct {
				Params struct{ Arguments struct{ Cursor int } }
			}
			if json.NewDecoder(r.Body).Decode(&rpc) != nil {
				w.WriteHeader(400)
				return
			}
			offset := rpc.Params.Arguments.Cursor
			next := "1"
			if offset == 1 {
				if broken {
					w.WriteHeader(503)
					return
				}
				next = "null"
			}
			fmt.Fprintf(w, `{"result":{"structuredContent":{"projects":[{"id":"p%d","title":"Test","workspaceRoot":"/src"}],"nextCursor":%s}}}`, offset, next)
		}))
		session := t3.Session{URL: srv.URL + "/mcp", Token: "fixture", Scope: t3.Scope, Expires: time.Now().Add(time.Hour)}
		rows, err := session.Projects(t.Context())
		srv.Close()
		if broken {
			if err == nil || len(rows) != 0 || len(s.Active) != 2 {
				t.Fatal("partial snapshot")
			}
		} else if err != nil || s.Reconcile(c, rows) != nil || len(s.Active) != 2 {
			t.Fatal("complete snapshot", err)
		}
	}
}
