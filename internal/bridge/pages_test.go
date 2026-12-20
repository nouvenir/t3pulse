package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

func TestCheckpointBeforePublish(t *testing.T) {
	c, err := config(singleConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch name := r.Header.Get("Mcp-Name"); name {
		case "t3_thread_list":
			fmt.Fprint(w, `{"result":{"structuredContent":{"threads":[{"threadId":"one","projectId":"a","waitingForInput":true}],"nextCursor":null}}}`)
		case "t3_project_list":
			fmt.Fprint(w, `{"result":{"structuredContent":{"projects":[{"id":"a","title":"Portal","workspaceRoot":"/src"}],"nextCursor":null}}}`)
		default:
			fmt.Fprintf(w, `{"result":{"events":[],"cursor":%q}}`, "tail-"+name)
		}
	}))
	defer srv.Close()
	at := time.Now()
	v := service{
		cfg: c, dir: filepath.Join(t.TempDir(), "state"), state: NewState(c), report: func(string) {},
		session: t3.Session{URL: srv.URL + "/mcp", Token: "fixture", Scope: t3.Scope, Expires: at.Add(2 * t3.RenewWindow)},
	}
	published := false
	v.publish = func(_ context.Context, n Notice) Outcome {
		saved, err := ReadState(v.dir, c)
		if err != nil || saved.Pending[waitPrefix("one")].Kind != "input" || n.Topic != saved.SingleTopic {
			t.Fatal("delivery was not durable at publish time", err)
		}
		for _, stream := range t3.Streams {
			if saved.Cursors[stream] != "tail-"+stream {
				t.Errorf("missing checkpoint for %s", stream)
			}
		}
		published = true
		return Outcome{}
	}
	if err := v.cycle(t.Context(), at); err != nil || !published {
		t.Fatal("missing delivery", err)
	}
}

func TestDelegatedThreadID(t *testing.T) {
	const id = "thread:delegated-task:command%3Amcp%3Aabc"
	const path = "home/thread%3Adelegated-task%3Acommand%253Amcp%253Aabc"
	c, s, _, f := scenario(t)
	child := t3.Thread{ProjectID: "a", ThreadID: id, Link: "https://app.t3.codes/threads/" + path, RelationshipToParent: "subagent", WaitingForInput: true}
	f.threads = append(f.threads, child)
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil || rows[id].Environment() != "home" || len(rows) != 3 {
		t.Fatal("delegated thread blocked discovery or changed ID", err)
	}
	if _, ok := s.Pending[waitPrefix(id)]; ok {
		t.Fatal("subagent should stay silent")
	}
	msgs, err := format(Notice{Topic: "t3-demo-1234", Kind: "input", Thread: id, Environment: "home"}, "en")
	if err != nil || len(msgs) != 1 || msgs[0].Click != "t3code://threads/"+path {
		t.Fatal("incorrect delegated thread link", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"result":{"cursor":"next","events":[{"data":{"type":"thread.needs_input","id":"e","projectId":"a","threadId":%q,"requestId":"r","occurredAt":"2026-12-19T00:00:00Z"}}]}}`, id)
	}))
	defer srv.Close()
	session := t3.Session{URL: srv.URL + "/mcp", Token: "fixture", Scope: t3.Scope, Expires: time.Now().Add(time.Hour)}
	b, err := session.Poll(t.Context(), t3.Input, "previous")
	if err != nil || len(b.Events) != 1 || b.Events[0].ThreadID != id {
		t.Fatal("delegated event blocked cursor advancement", err)
	}
	for _, bad := range []string{"a%2Fb", "a%252fb", "a%00", "a%zz", "a%"} {
		child.ThreadID = bad
		if _, err := indexThreads(c, []t3.Thread{child}); err == nil {
			t.Fatal("unsafe thread ID accepted", bad)
		}
	}
}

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
