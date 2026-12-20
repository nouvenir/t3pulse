package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

type installation struct {
	path, dir, origin string
	requests          atomic.Int32
	offline           atomic.Bool
	tokenIssued       atomic.Bool
	published         chan string
}

func writeFixture(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatal(err)
	}
}

func localInstall(t *testing.T) *installation {
	t.Helper()
	home := t.TempDir()
	i := &installation{path: filepath.Join(home, "config", "config.yml"), dir: filepath.Join(home, "data"), published: make(chan string, 5)}
	for _, key := range []string{"NTFY_TOKEN", "NTFY_TOKEN_FILE", "T3_URL", "NTFY_URL", "T3_CLI", "T3_BASE_DIR", "INCLUDE_SCRATCH", "INCLUDE_SUBAGENTS", "TOPIC_PREFIX"} {
		t.Setenv("T3PULSE_"+key, "")
		os.Unsetenv("T3PULSE_" + key)
	}
	t.Setenv("T3PULSE_CONFIG", i.path)
	t.Setenv("T3PULSE_DATA_DIR", i.dir)
	t.Setenv("HOME", home)
	t.Setenv("PATH", home)
	writeFixture(t, filepath.Join(home, "t3"), "#!/bin/sh\necho '{\"credential\":\"fake\",\"scopes\":[\"orchestration:read\"]}'\n")
	if err := os.Chmod(filepath.Join(home, "t3"), 0700); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		i.requests.Add(1)
		switch r.URL.Path {
		case "/oauth/mcp/register":
			fmt.Fprint(w, `{"client_id":"fake"}`)
		case "/oauth/mcp/decision":
			var body struct{ Authorization map[string]string }
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error("bad decision")
				return
			}
			a := body.Authorization
			fmt.Fprintf(w, `{"redirectTo":"%s?code=ok&state=%s&iss=%s"}`, a["redirect_uri"], a["state"], url.QueryEscape("http://"+r.Host))
		case "/oauth/mcp/token":
			i.tokenIssued.Store(true)
			fmt.Fprint(w, `{"access_token":"session-secret","scope":"orchestration:read","expires_in":900000}`)
		case "/mcp":
			if i.tokenIssued.Load() && r.Header.Get("Authorization") == "Bearer old-session" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			if i.offline.Load() {
				w.WriteHeader(503)
				return
			}
			fmt.Fprint(w, `{"result":{"events":[{"name":"thread.input_resolved","delivery":["poll"]},{"name":"thread.needs_input","delivery":["poll"]},{"name":"thread.run_settled","delivery":["poll"]}]}}`)
		case "/", "/v1/health":
			if r.Header.Get("Authorization") != "" {
				t.Error("unexpected credential")
			}
			if r.Method == "GET" {
				fmt.Fprint(w, `{"healthy":true}`)
				return
			}
			var body struct{ Topic string }
			if json.NewDecoder(r.Body).Decode(&body) != nil {
				t.Error("bad publish")
				return
			}
			i.published <- body.Topic
			fmt.Fprintf(w, `{"id":"accepted","topic":"%s"}`, body.Topic)
		default:
			t.Error("unexpected request")
		}
	}))
	t.Cleanup(server.Close)
	i.origin = server.URL
	ud := filepath.Join(home, ".t3", "userdata")
	writeFixture(t, filepath.Join(ud, "server-runtime.json"), fmt.Sprintf(`{"origin":"%s"}`, server.URL))
	writeFixture(t, filepath.Join(ud, "environment-id"), "home")
	return i
}

func command(t *testing.T, ok bool, args ...string) string {
	t.Helper()
	var out bytes.Buffer
	err := run(t.Context(), args, &out, &out)
	if (err == nil) != ok {
		t.Fatalf("%v: %v %s", args, err, out.String())
	}
	if err != nil {
		out.WriteString(err.Error())
	}
	if strings.Contains(out.String(), "session-secret") {
		t.Fatal("session exposed")
	}
	return out.String()
}

func TestFreshInstall(t *testing.T) {
	i := localInstall(t)
	args := []string{"init", "--ntfy-url", i.origin, "--non-interactive"}
	output := command(t, true, args...)
	if !strings.Contains(output, "upstream-base-url") {
		t.Fatal(output)
	}
	config, err := bridge.ReadConfig(i.path)
	if err != nil || config.Notifications.Scratch || config.Notifications.Subagents {
		t.Fatal("bad generated config", err)
	}
	config.Environment = "home"
	state, err := bridge.ReadState(i.dir, config)
	if err != nil {
		t.Fatal(err)
	}
	topic := state.SingleTopic
	if !strings.Contains(command(t, true, "projects"), topic) {
		t.Fatal("missing subscription")
	}
	before := i.requests.Load()
	command(t, false, args...)
	command(t, false, "test", "t3-system")
	command(t, false, "test", "t3-projects")
	if before != i.requests.Load() {
		t.Fatal("duplicate grant or unintended publish")
	}
	output += command(t, true, "test") + command(t, true, "doctor")
	if strings.Contains(output, topic) || len(i.published) != 1 || <-i.published != topic {
		t.Fatal("incorrect destination or disclosure")
	}
	before = i.requests.Load()
	for _, key := range []string{"NTFY_URL", "NTFY_TOKEN", "NTFY_TOKEN_FILE"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv("T3PULSE_"+key, map[string]string{"NTFY_URL": "https://other.example", "NTFY_TOKEN": "private", "NTFY_TOKEN_FILE": "/missing"}[key])
			for _, cmd := range []string{"serve", "doctor", "test"} {
				command(t, false, cmd)
			}
		})
	}
	if before != i.requests.Load() {
		t.Fatal("network access with incompatible settings")
	}
}

func TestRenewRefusesRevocationDuringExchange(t *testing.T) {
	i := localInstall(t)
	home := os.Getenv("HOME")
	cfg, err := t3.Discover(filepath.Join(home, "t3"), filepath.Join(home, ".t3"))
	if err != nil {
		t.Fatal(err)
	}
	old := t3.Session{URL: cfg.URL, Token: "old-session", Scope: t3.Scope, Environment: "home", Expires: time.Now().Add(time.Hour)}
	_, err = cfg.Renew(t.Context(), old)
	if !i.tokenIssued.Load() || !errors.Is(err, t3.ErrAuth) {
		t.Fatalf("expected renewal to fail after the old grant was revoked, got %v", err)
	}
}

func TestSetupPreflight(t *testing.T) {
	i := localInstall(t)
	args := []string{"init", "--ntfy-url", "https://ntfy.sh", "--non-interactive"}
	command(t, false, "init", "--non-interactive")
	t.Run("ambient", func(t *testing.T) { t.Setenv("T3PULSE_NTFY_TOKEN", ""); command(t, false, args...) })
	if err := os.MkdirAll(filepath.Dir(i.path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Dir(i.path), 0755); err != nil {
		t.Fatal(err)
	}
	if out := command(t, false, args...); !strings.Contains(out, "0700") {
		t.Fatal(out)
	}
	if err := os.Chmod(filepath.Dir(i.path), 0700); err != nil {
		t.Fatal(err)
	}
	if i.requests.Load() != 0 {
		t.Fatal("preflight issued a grant")
	}
	if out := command(t, true, args...); strings.Contains(out, "upstream-base-url") {
		t.Fatal(out)
	}
}

func TestExistingFiles(t *testing.T) {
	for _, which := range []string{"config", "session", "state"} {
		t.Run(which, func(t *testing.T) {
			i := localInstall(t)
			path := map[string]string{"config": i.path, "session": bridge.SessionPath(i.dir), "state": bridge.StatePath(i.dir)}[which]
			writeFixture(t, path, "existing")
			command(t, false, "init", "--non-interactive", "--ntfy-url", i.origin)
			if b, err := os.ReadFile(path); err != nil || string(b) != "existing" || i.requests.Load() != 0 {
				t.Fatal("not preserved")
			}
		})
	}
}

func TestLegacyStateWithNewConfig(t *testing.T) {
	i := localInstall(t)
	command(t, true, "init", "--non-interactive", "--ntfy-url", i.origin)
	before := i.requests.Load()
	path := bridge.StatePath(i.dir)
	old := `{"Version":1,"Environment":"home","Prefix":"t3","Topics":{},"Active":{},"Cursors":{},"Pending":{},"Seen":{},"Incidents":{}}`
	writeFixture(t, path, old)
	for _, cmd := range []string{"login", "test", "serve", "doctor"} {
		command(t, false, cmd)
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != old || before != i.requests.Load() {
		t.Fatal("legacy state changed or used")
	}
}

func TestConflictingSetupPaths(t *testing.T) {
	i := localInstall(t)
	t.Setenv("T3PULSE_CONFIG", bridge.SessionPath(i.dir))
	command(t, false, "init", "--non-interactive", "--ntfy-url", i.origin)
	if i.requests.Load() != 0 {
		t.Fatal("unusable installation authorized")
	}
}

func TestNoReplacementAtCommit(t *testing.T) {
	i := localInstall(t)
	writeFixture(t, i.path, "concurrent edit")
	if err := install(i.path, i.dir, t3.Session{}, &bridge.State{}, []byte("replacement")); err == nil {
		t.Fatal("overwrote existing config")
	}
	if b, err := os.ReadFile(i.path); err != nil || string(b) != "concurrent edit" {
		t.Fatal("lost edit")
	}
}
