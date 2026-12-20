package t3

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTrustBoundaries(t *testing.T) {
	for _, u := range []string{"http://example.org/mcp", "https://user:pass@host/mcp", "http://localhost/mcp?token=x", "http://localhost/mcp#x", "https://example.org/other"} {
		if _, err := Origin(u, "/mcp"); err == nil {
			t.Fatal("accepted unsafe endpoint")
		}
	}
	d := "http://127.0.0.1:1000/callback"
	auth := "?code=c&state=s&iss=https://local"
	for _, raw := range []string{d + "/else" + auth, d + auth + "x", d + "?code=c&state=bad&iss=https://local", d + auth + "&code=x"} {
		if callback(raw, d, "https://local", "s") != "" {
			t.Fatal("accepted wrong callback")
		}
	}
	if callback(d+auth, d, "https://local", "s") != "c" {
		t.Fatal("valid callback")
	}
	for _, id := range []string{".", "..", "/", "%2f", "a\nb", "x?command"} {
		if ValidID(id) {
			t.Fatal(id)
		}
	}
}

func TestReadOnlyRPC(t *testing.T) {
	if Scope != "orchestration:read" {
		t.Fatal("unexpected grant scope")
	}
	s := Session{URL: "http://127.0.0.1:3773/mcp", Token: "fixture", Scope: Scope, Expires: time.Now().Add(time.Hour)}
	for _, tc := range []struct {
		method, name string
		allowed      bool
	}{
		{"events/list", "", true},
		{"events/poll", Input, true},
		{"events/stream", Settled, true},
		{"tools/call", "t3_project_list", true},
		{"tools/call", "t3_thread_list", true},
		{"tools/call", "t3_thread_read", true},
		{"tools/call", "t3_thread_send", false},
		{"events/poll", "t3_thread_read", false},
		{"events/list", Input, false},
		{"other", "", false},
	} {
		body, headers, err := s.rpc(tc.method, tc.name, args{}, "")
		if (err == nil) != tc.allowed || !tc.allowed && (body != nil || headers != nil) {
			t.Errorf("unexpected authorization for %s %q", tc.method, tc.name)
		}
	}
	s.Scope += " orchestration:write"
	if _, _, err := s.rpc("events/list", "", nil, ""); !errors.Is(err, ErrAuth) {
		t.Fatal("accepted excess scope")
	}
}

func TestRenewRefusesRevocation(t *testing.T) {
	dir := t.TempDir()
	cli := filepath.Join(dir, "cli")
	if err := os.WriteFile(cli, []byte("#!/bin/sh\ntouch "+dir+"/called\n"), 0700); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(401) }))
	defer srv.Close()
	cfg := Config{URL: srv.URL + "/mcp", BaseDir: dir, CLI: cli}
	root := filepath.Join(dir, "userdata")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	for file, value := range map[string]string{"environment-id": "env", "server-runtime.json": `{"origin":"` + srv.URL + `"}`} {
		if err := os.WriteFile(filepath.Join(root, file), []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, ttl := range []time.Duration{-time.Minute, time.Hour} {
		s := Session{cfg.URL, "secret", Scope, "env", time.Now().Add(ttl)}
		if _, err := cfg.Renew(t.Context(), s); !errors.Is(err, ErrAuth) {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "called")); !os.IsNotExist(err) {
			t.Fatal("paired on invalid session")
		}
	}
}

func TestIsolatedServer(t *testing.T) {
	cursor := os.Getenv("T3PULSE_TEST_CURSOR")
	if cursor == "" {
		t.Skip("requires isolated T3 with seeded milestones")
	}
	c := Config{URL: os.Getenv("T3PULSE_TEST_URL"), CLI: os.Getenv("T3PULSE_TEST_CLI"), BaseDir: os.Getenv("T3PULSE_TEST_BASE")}
	if c.CLI == "" {
		t.Fatal("no fixture CLI")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	s, err := c.Login(ctx, nil)
	if err != nil {
		t.Fatal("login", err)
	}
	dir := filepath.Join(t.TempDir(), "private")
	path := filepath.Join(dir, "session")
	if err = s.Save(path); err != nil {
		t.Fatal(err)
	}
	s, err = Load(path, c)
	if err != nil {
		t.Fatal(err)
	}
	projects, err := s.Projects(ctx)
	if err != nil || len(projects) == 0 {
		t.Fatal("projects", err)
	}
	threads, err := s.Threads(ctx)
	if err != nil || len(threads) == 0 {
		t.Fatal("threads", err)
	}
	if threads[0].Environment() != s.Environment {
		t.Fatal("binding")
	}
	if _, err = s.Latest(ctx, threads[0].ThreadID); err != nil {
		t.Fatal("bounded read", err)
	}
	s.Expires = time.Now().Add(time.Hour)
	bad := c
	bad.CLI = "/nonexistent"
	before, _ := os.ReadFile(path)
	if _, err := bad.Renew(ctx, s); err == nil {
		t.Fatal("bad pairing accepted")
	}
	after, _ := os.ReadFile(path)
	if len(before) == 0 || string(before) != string(after) {
		t.Fatal("failed exchange touched file")
	}
	next, err := c.Renew(ctx, s)
	if err != nil || next.Token == s.Token || next.Scope != Scope || next.Environment != s.Environment {
		t.Fatal("renew", err)
	}
	got := map[string]bool{}
	for _, name := range Streams {
		batch, err := s.Poll(ctx, name, cursor)
		if err != nil || batch.Truncated {
			t.Fatal(name, err)
		}
		for _, e := range batch.Events {
			got[e.Type+e.Kind+e.Outcome] = true
		}
		resumed, err := next.Poll(ctx, name, batch.Cursor)
		if err != nil || resumed.Truncated || len(resumed.Events) != 0 {
			t.Fatal("resume", name, err)
		}
	}
	for _, want := range []string{Input + "approval", Input + "user_input", Resolved + "approval", Settled + "completed", Settled + "failed"} {
		if !got[want] {
			t.Fatal("missing", want)
		}
	}
	timeout, stop := context.WithTimeout(ctx, 4*time.Second)
	defer stop()
	err = next.Watch(timeout, Input, cursor, stop)
	if !errors.Is(timeout.Err(), context.Canceled) {
		t.Fatal("no SSE replay", err)
	}
}

func TestThreadDestination(t *testing.T) {
	th := Thread{ThreadID: "mcp:123", Link: "https://app.t3.codes/threads/env/mcp%3A123"}
	if th.Environment() != "env" {
		t.Fatal("valid link")
	}
	th.Link = strings.Replace(th.Link, "app.t3.codes", "example.org", 1)
	if th.Environment() != "" {
		t.Fatal("foreign link")
	}
}
