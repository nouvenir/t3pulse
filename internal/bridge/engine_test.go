package bridge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

type fake struct {
	projects    []t3.Project
	threads     []t3.Thread
	events      []t3.Event
	runs        map[string]t3.Run
	gap, broken bool
}

func (f *fake) Projects(context.Context) ([]t3.Project, error) {
	if f.broken {
		return nil, t3.ErrOffline
	}
	return f.projects, nil
}
func (f *fake) Threads(context.Context) ([]t3.Thread, error)        { return f.threads, nil }
func (f *fake) Latest(_ context.Context, id string) (t3.Run, error) { return f.runs[id], nil }
func (f *fake) Poll(_ context.Context, name, cursor string) (t3.Batch, error) {
	b := t3.Batch{Cursor: "next", Truncated: f.gap}
	for _, e := range f.events {
		if e.Type == name {
			b.Events = append(b.Events, e)
		}
	}
	return b, nil
}

var now = time.Date(2026, 12, 19, 5, 0, 0, 0, time.UTC)

func scenario(t *testing.T) (Config, *State, string, *fake) {
	t.Helper()
	c, s, dir := setup(t)
	f := &fake{projects: []t3.Project{project("a", "Portal"), project("b", "Other")}, threads: []t3.Thread{
		{ProjectID: "a", ThreadID: "one", LatestRunID: "r", Title: "private title", Status: "completed", Link: "https://app.t3.codes/threads/home/one"},
		{ProjectID: "b", ThreadID: "two", LatestRunID: "r2", Status: "running", WaitingForInput: true},
	}}
	return c, s, dir, f
}

func settle(outcome string, age time.Duration) t3.Event {
	return t3.Event{Type: t3.Settled, ThreadID: "one", ProjectID: "a", RunID: "r", Outcome: outcome, OccurredAt: now.Add(-age)}
}

func input(id string) t3.Event {
	return t3.Event{Type: t3.Input, ThreadID: "two", ProjectID: "b", Kind: "user_input", RequestID: id, OccurredAt: now.Add(-30 * time.Minute)}
}

func collect(t *testing.T, c Config, s *State, dir string, threads snapshot, at time.Time, outcome Outcome) []Notice {
	t.Helper()
	var delivered []Notice
	if err := s.dispatch(t.Context(), c, dir, threads, at, func(_ context.Context, n Notice) Outcome {
		delivered = append(delivered, n)
		return outcome
	}, func(string) {}); err != nil {
		t.Fatal(err)
	}
	return delivered
}

func baseline(t *testing.T, c Config, s *State, dir string, f *fake) snapshot {
	t.Helper()
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Save(dir); err != nil {
		t.Fatal(err)
	}
	collect(t, c, s, dir, rows, now, Outcome{})
	return rows
}

func TestBaselineAndRecovery(t *testing.T) {
	c, s, dir, f := scenario(t)
	f.events = []t3.Event{settle("completed", time.Minute), settle("failed", time.Minute), input("old")}
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	notices := collect(t, c, s, dir, rows, now, Outcome{})
	if len(notices) != 3 || notices[0].Kind != "input" || notices[0].Topic != s.Topics["b"] || notices[1].Kind != "directory" || notices[2].Kind != "directory" {
		t.Fatal(notices)
	}
	f.gap = true
	f.events = nil
	f.runs = map[string]t3.Run{"one": {RunID: "r", Status: "completed", CompletedAt: now.Add(-4 * time.Minute)}}
	rows, err = s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	notices = collect(t, c, s, dir, rows, now, Outcome{})
	if len(notices) != 2 || notices[0].Kind != "completed" || notices[1].Kind != "gap" {
		t.Fatal(notices)
	}
	if _, err = s.sync(t.Context(), f, c, now, true); err != nil || len(s.Pending) != 0 {
		t.Fatal("duplicate gap", err)
	}
	resolved := input("old")
	resolved.Type = t3.Resolved
	f.gap = false
	f.events = []t3.Event{resolved}
	f.threads[1].WaitingForInput = false
	if _, err = s.sync(t.Context(), f, c, now, true); err != nil {
		t.Fatal(err)
	}
	f.gap = true
	f.events = nil
	f.threads[1].WaitingForInput = true
	if _, err = s.sync(t.Context(), f, c, now, true); err != nil || s.Pending[waitPrefix("two")].Kind != "input" {
		t.Fatal("fallback never cleared", err)
	}
}

func TestCompletionAndReplay(t *testing.T) {
	for _, tc := range []struct {
		name, outcome string
		age           time.Duration
		want          int
	}{
		{"early", "completed", 9 * time.Second, 0}, {"due", "completed", 10 * time.Second, 1}, {"fresh", "completed", 4 * time.Minute, 1}, {"late", "completed", 6 * time.Minute, 0}, {"newer", "completed", time.Minute, 0}, {"busy", "completed", time.Minute, 0}, {"waiting", "completed", time.Minute, 0}, {"child", "completed", time.Minute, 0}, {"failure", "failed", 0, 1}, {"old failure", "failed", 6 * time.Minute, 0}, {"cancel", "cancelled", 0, 0}, {"stop", "interrupted", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, s, dir, f := scenario(t)
			rows := baseline(t, c, s, dir, f)
			ev := settle(tc.outcome, tc.age)
			th := rows["one"]
			switch tc.name {
			case "child":
				ev.IsSubagentChild = true
			case "newer":
				th.LatestRunID = "new"
			case "busy":
				th.Status = "running"
			case "waiting":
				th.WaitingForInput = true
			}
			rows["one"] = th
			s.apply(c, changes{events: []t3.Event{ev, ev}, cursors: s.Cursors}, rows, now)
			ns := collect(t, c, s, dir, rows, now, Outcome{})
			if len(ns) != tc.want {
				t.Fatal(ns)
			}
			if tc.name == "early" && len(collect(t, c, s, dir, rows, now.Add(time.Second), Outcome{})) != 1 {
				t.Fatal("missing delayed completion")
			}
		})
	}
}

func TestResolutionAndRetry(t *testing.T) {
	c, s, dir, f := scenario(t)
	rows := baseline(t, c, s, dir, f)
	resolved := input("a")
	resolved.Type = t3.Resolved
	other := input("b")
	other.Kind = "approval"
	f.events = []t3.Event{input("a"), resolved, other}
	if _, err := s.sync(t.Context(), f, c, now, false); err != nil {
		t.Fatal(err)
	}
	if len(s.Pending) != 1 {
		t.Fatal(s.Pending)
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "state.json"))
	if err != nil || strings.Contains(string(data), "private title") {
		t.Fatal("state privacy")
	}
	s, err = ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	sent := collect(t, c, s, dir, rows, now, Outcome{Retry: true, After: 2 * time.Minute})
	if len(sent) != 1 || sent[0].Kind != "approval" {
		t.Fatal(sent)
	}
	if len(collect(t, c, s, dir, rows, now.Add(time.Minute), Outcome{})) != 0 {
		t.Fatal("retry early")
	}
	other.Type = t3.Resolved
	f.events = []t3.Event{other}
	if _, err = s.sync(t.Context(), f, c, now, false); err != nil || len(s.Pending) != 0 {
		t.Fatal("resolved retry", err)
	}
	if backoff(99) > 7*time.Minute {
		t.Fatal("uncapped")
	}
}

func TestCursorSafety(t *testing.T) {
	c, s, dir, f := scenario(t)
	f.broken = true
	if _, err := s.sync(t.Context(), f, c, now, false); err == nil || len(s.Cursors) > 0 {
		t.Fatal("partial cursor commit")
	}
	f.broken = false
	rows := baseline(t, c, s, dir, f)
	f.threads[0].Link = "https://app.t3.codes/threads/other/one"
	if _, err := s.sync(t.Context(), f, c, now, false); !errors.Is(err, ErrEnvironment) {
		t.Fatal(err)
	}
	f.threads[0].Link = ""
	f.events = []t3.Event{settle("failed", 0)}
	f.projects = f.projects[1:]
	if _, err := s.sync(t.Context(), f, c, now, true); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Pending["run/one/r"]; ok || s.Topics["a"] == "" {
		t.Fatal("archived routing")
	}
	f.projects = append(f.projects, project("a", "Renamed"))
	if _, err := s.sync(t.Context(), f, c, now, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	ns := collect(t, c, s, dir, rows, now, Outcome{Reject: true})
	if len(ns) != 2 || len(s.Pending) != 0 {
		t.Fatal("reject", ns)
	}
	before, err := ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(collect(t, c, before, dir, rows, now, Outcome{})) != 0 {
		t.Fatal("rejected retried")
	}
}

func TestOperator(t *testing.T) {
	c, s, _, _ := scenario(t)
	v := service{cfg: c, state: s, report: func(string) {}, session: t3.Session{Expires: now.Add(t3.RenewWindow)}}
	if err := v.authorize(t.Context(), now); err != nil || !s.Incidents["expiry"] {
		t.Fatal(err)
	}
	if err := v.authorize(t.Context(), v.session.Expires); !errors.Is(err, t3.ErrAuth) {
		t.Fatal(err)
	}
	v.connection(now, t3.ErrResponse)
	if s.Incidents["offline"] {
		t.Fatal("premature")
	}
	v.connection(now.Add(time.Minute), t3.ErrOffline)
	if !s.Incidents["offline"] {
		t.Fatal("missing incident")
	}
	delete(s.Pending, "system/offline")
	v.connection(now.Add(2*time.Minute), t3.ErrOffline)
	if len(s.Pending) != 1 {
		t.Fatal("repeat")
	}
	v.connection(now.Add(3*time.Minute), nil)
	if s.Pending["system/offline"].Kind != "recovered" {
		t.Fatal("recovery")
	}
}

func TestCrashAfterAccept(t *testing.T) {
	c, s, dir, f := scenario(t)
	rows := baseline(t, c, s, dir, f)
	s.terminal(c, rows["one"], "r", "failed", now, now)
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	calls := 0
	err := s.dispatch(ctx, c, dir, rows, now, func(context.Context, Notice) Outcome { calls++; cancel(); return Outcome{} }, func(string) {})
	if !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatal(err, calls)
	}
	restarted, err := ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	if len(collect(t, c, restarted, dir, rows, now, Outcome{})) != 1 {
		t.Fatal("lost unacknowledged work")
	}
}

func TestLiveService(t *testing.T) {
	if os.Getenv("T3PULSE_TEST_CURSOR") == "" {
		t.Skip("requires isolated server")
	}
	c, err := liveFixture()
	if err != nil {
		t.Fatal(err)
	}
	session, err := c.T3.Login(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "private")
	session.Expires = time.Now().Add(time.Hour)
	if err = session.Save(SessionPath(dir)); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	got := false
	err = Serve(ctx, c, dir, func(_ context.Context, n Notice) Outcome {
		if n.Kind == "directory" {
			saved, err := t3.Load(SessionPath(dir), c.T3)
			if err != nil || saved.Token == session.Token {
				t.Fatal("rotation failed", err)
			}
			bound, err := c.Bind(saved)
			if err != nil {
				t.Fatal(err)
			}
			state, err := ReadState(dir, bound)
			if err != nil || len(state.Cursors) != 3 || len(state.Active) < 2 {
				t.Fatal("uncommitted directory", err)
			}
			got = true
			cancel()
		}
		return Outcome{}
	}, func(s string) { t.Log(s) })
	if !got || !errors.Is(err, context.Canceled) {
		t.Fatal("no durable baseline", err)
	}
}

func TestSingleSubscription(t *testing.T) {
	_, _, dir, src := scenario(t)
	c, err := config(singleConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ReadState(dir, c); !errors.Is(err, ErrState) {
		t.Fatal("missing state must not rotate the subscription", err)
	}
	s := NewState(c)
	topic := s.SingleTopic
	if len(topic) < 32 || !topicPattern.MatchString(topic) || topic == NewState(c).SingleTopic {
		t.Fatal("bad random topic")
	}
	src.projects = append(src.projects, t3.Project{ID: "scratch", WorkspaceRoot: c.ScratchRoot})
	src.threads = append(src.threads, t3.Thread{ProjectID: "scratch", ThreadID: "three", WaitingForInput: true}, t3.Thread{ProjectID: "a", ThreadID: "four", WaitingForInput: true, RelationshipToParent: "subagent"})
	rows, err := s.sync(t.Context(), src, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Topics) != 0 || len(s.Pending) != 1 || !s.DirectoryAt.IsZero() || s.Pending[waitPrefix("two")].Kind != "input" {
		t.Fatal(s)
	}
	s.Pending["directory"] = Delivery{Kind: "directory"}
	s.incident("offline", true, now)
	got := collect(t, c, s, dir, rows, now, Outcome{})
	if len(got) != 2 || got[0].Topic != topic || got[1].Topic != topic || got[0].Kind != "offline" || got[1].Kind != "input" {
		t.Fatal(got)
	}
	s, err = ReadState(dir, c)
	if err != nil || s.SingleTopic != topic {
		t.Fatal(s, err)
	}
	rows, err = s.sync(t.Context(), src, c, now, true)
	if err != nil || len(collect(t, c, s, dir, rows, now, Outcome{})) != 0 {
		t.Fatal("replayed after restart", err)
	}
	c.Ntfy.URL = "https://different.example"
	if _, err = ReadState(dir, c); !errors.Is(err, ErrDestination) {
		t.Fatal("destination mismatch accepted")
	}
}
