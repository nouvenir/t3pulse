package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

func TestMigratedCommands(t *testing.T) {
	i := localInstall(t)
	var calls atomic.Int32
	var last atomic.Value
	publisher := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") != "Bearer private-token" {
			t.Error("missing token")
		}
		if r.Method == "GET" {
			fmt.Fprint(w, `{"healthy":true}`)
			return
		}
		var body struct{ Topic string }
		if json.NewDecoder(r.Body).Decode(&body) != nil {
			t.Error("invalid message")
		}
		last.Store(body.Topic)
		fmt.Fprintf(w, `{"id":"accepted","topic":"%s"}`, body.Topic)
	}))
	defer publisher.Close()
	t.Setenv("T3PULSE_NTFY_TOKEN", "private-token")
	writeFixture(t, i.path, fmt.Sprintf("environment: home\nscratchRoot: /scratch\nt3: {url: %s/mcp}\nntfy: {url: %s}\nnotifications: {includeScratch: false}\n", i.origin, publisher.URL))
	session := t3.Session{URL: i.origin + "/mcp", Scope: t3.Scope, Token: "session-secret", Expires: time.Now().Add(time.Hour)}
	if err := session.Save(bridge.SessionPath(i.dir)); err != nil {
		t.Fatal(err)
	}
	writeFixture(t, bridge.StatePath(i.dir), `{"Version":1,"Environment":"home","Prefix":"t3","Topics":{"a":"t3-portal-aaaa","b":"t3-archived-bbbb","scratch":"t3-scratch"},"Active":{"a":"Renamed"},"Scratch":"scratch","Cursors":{},"Pending":{},"Seen":{},"Incidents":{}}`)
	out := command(t, false, "migrate")
	if !strings.Contains(out, publisher.URL) || !strings.Contains(out, "T3PULSE_NTFY_TOKEN") || strings.Contains(out, "private-token") {
		t.Fatal("unsafe or incomplete preview", out)
	}
	if err := bridge.Migrate(i.path, i.dir, func(bridge.Config, []string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	if i.requests.Load() != 0 || calls.Load() != 0 {
		t.Fatal("migration made network requests")
	}
	c, err := bridge.ReadConfig(i.path)
	if err != nil || c.Notifications.Scratch {
		t.Fatal("lost explicit exclusion", err)
	}
	s, err := bridge.ReadState(i.dir, c)
	if err != nil {
		t.Fatal(err)
	}
	command(t, false, "migrate")
	command(t, false, "test")
	for _, topic := range []string{"t3-scratch", "t3-archived-bbbb", "t3-unknown-cccc", s.SingleTopic} {
		command(t, false, "test", topic)
	}
	if calls.Load() != 0 {
		t.Fatal("published to inactive topic")
	}
	for _, topic := range []string{"t3-portal-aaaa", "t3-system", "t3-projects"} {
		if strings.Contains(command(t, true, "test", topic), topic) || last.Load() != topic {
			t.Fatal("wrong test destination")
		}
	}
	command(t, true, "doctor")
	if calls.Load() != 4 {
		t.Fatal("expected tests and health")
	}
	before := i.requests.Load()
	t.Setenv("T3PULSE_NTFY_URL", i.origin)
	for _, args := range [][]string{{"serve"}, {"doctor"}, {"test", "t3-system"}} {
		if out := command(t, false, args...); !strings.Contains(out, "destination changed") {
			t.Fatal(out)
		}
	}
	if calls.Load() != 4 || i.requests.Load() != before {
		t.Fatal("contacted a server on mismatch")
	}
}
