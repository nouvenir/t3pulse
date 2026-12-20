package bridge

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

func TestRoutingPolicy(t *testing.T) {
	for _, tc := range []struct {
		routing, options string
		valid            bool
	}{
		{"strategy: single, allocation: reserved, singleTopic: A_b-9", "", true},
		{"strategy: single, allocation: reserved", "", false},
		{"strategy: per-project, allocation: reserved, assignments: {a: A, b: A}", "", false},
		{"strategy: per-project, allocation: reserved, assignments: {a: 'a/b'}", "", false},
		{"strategy: per-project, allocation: reserved, assignments: {a: A}, singleTopic: A", "", false},
		{"strategy: per-project, allocation: reserved, directory: true", "", false},
		{"strategy: single, allocation: prefix, directory: true", "", false},
		{"strategy: per-project, allocation: prefix, directory: true", "preference: input-only, content: minimal", true},
		{"strategy: per-project, allocation: random", "preference: action-required", true},
		{"strategy: per-project, allocation: random", "preference: unknown", false},
		{"strategy: single, allocation: random", "content: detailed", false},
		{"strategy: single, allocation: random", "content: detailed, allowPublicDetails: true", true},
	} {
		text := manual + "version: 2\nrouting: {" + tc.routing + "}\nnotifications: {" + tc.options + "}\n"
		if strings.Contains(tc.routing, "random") {
			text += "ntfy: {anonymous: true}\n"
		}
		if _, err := config(text, nil); (err == nil) != tc.valid {
			t.Errorf("%v: %v", tc, err)
		}
	}
}

func TestAllocationLifecycle(t *testing.T) {
	for _, kind := range []string{"random", "prefix", "reserved"} {
		t.Run(kind, func(t *testing.T) {
			c, _ := config(singleConfig, nil)
			c.Routing.Allocation = kind
			c.Ntfy.Anonymous = kind == "random"
			c.Ntfy.URL = "https://example.org"
			if kind == "reserved" {
				c.Routing.SingleTopic = "One"
			}
			dir := filepath.Join(t.TempDir(), "state")
			s := NewState(c)
			projects := []t3.Project{project("a", "Portal"), project("b", "Other"), {ID: "s", WorkspaceRoot: c.ScratchRoot}}
			c.Notifications.Scratch = true
			if err := s.Reconcile(c, projects); err != nil || len(s.Topics) != 0 {
				t.Fatal(err, s.Topics)
			}
			single := s.SingleTopic
			s.Pending["retry"] = Delivery{Kind: "input", Project: "a", Thread: "one", Attempts: 1, Due: now}
			c.Routing.Strategy = "per-project"
			if kind == "reserved" {
				c.Routing.Assignments = map[string]string{"a": "Team_A"}
			}
			if err := s.activate(c, dir); err != nil {
				t.Fatal(err)
			}
			s, err := ReadState(dir, c)
			if err != nil {
				t.Fatal("restart before the first per-project scan", err)
			}
			if s.RoutingPending(c) {
				t.Fatal("restart lost the routing change")
			}
			if kind == "reserved" && len(s.Rows()) != len(projects) {
				t.Fatal("restart hid projects awaiting reservations", s.Rows())
			}
			if err := s.Reconcile(c, projects); err != nil {
				t.Fatal(err)
			}
			a := s.Topics["a"]
			if kind == "random" && (!randomTopicPattern.MatchString(a) || !randomTopicPattern.MatchString(s.Topics["s"]) || a == single || len(s.Topics) != 3) {
				t.Fatal(s.Topics)
			}
			if kind == "prefix" && (!strings.HasPrefix(a, "t3-portal-") || s.Topics["s"] != "t3-scratch" || !strings.HasPrefix(single, "t3-")) {
				t.Fatal(s.Topics)
			}
			if kind == "reserved" && (a != "Team_A" || len(s.Topics) != 1 || len(s.Rows()) != 3) {
				t.Fatal(s.Rows())
			}
			if err := s.Save(dir); err != nil {
				t.Fatal(err)
			}
			s, err = ReadState(dir, c)
			if err != nil {
				t.Fatal(err)
			}
			s.incident("offline", true, now)
			threads := snapshot{"one": {ProjectID: "a", ThreadID: "one", WaitingForInput: true}}
			got := collect(t, c, s, dir, threads, now, Outcome{})
			if len(got) == 0 || got[0].Topic != single || kind == "prefix" && (len(got) != 2 || got[1].Topic != "t3-system") || kind != "prefix" && len(got) != 1 {
				t.Fatal(got)
			}
			s.Pending["delayed"] = Delivery{Kind: "completed", Project: "a", Thread: "two", Run: "run", Created: now, Due: now.Add(time.Second)}
			c.Routing.Strategy = "single"
			if err = s.activate(c, dir); err != nil {
				t.Fatal(err)
			}
			threads["two"] = t3.Thread{ProjectID: "a", ThreadID: "two", Status: "completed", LatestRunID: "run"}
			got = collect(t, c, s, dir, threads, now.Add(time.Second), Outcome{})
			if len(got) != 1 || got[0].Topic != a || s.SingleTopic != single {
				t.Fatal(got)
			}
			projects[0].Title = "Renamed"
			c.Routing.Strategy = "per-project"
			if err = s.activate(c, dir); err != nil {
				t.Fatal(err)
			}
			if err = s.Reconcile(c, projects); err != nil || s.Topics["a"] != a {
				t.Fatal(err, s.Topics)
			}
		})
	}
}

func TestPreferencesLiveReplayAndRetries(t *testing.T) {
	for _, pref := range []string{"all", "action-required", "input-only"} {
		for _, kind := range []string{"completed", "failed"} {
			t.Run(pref+"/"+kind, func(t *testing.T) {
				c, s, dir, f := scenario(t)
				c.Notifications.Preference = pref
				f.threads[0].Status = kind
				baseline(t, c, s, dir, f)
				f.events = []t3.Event{settle(kind, time.Minute), input("ask")}
				rows, err := s.sync(t.Context(), f, c, now, true)
				if err != nil {
					t.Fatal(err)
				}
				got := collect(t, c, s, dir, rows, now, Outcome{Retry: true})
				want := 1
				if pref == "all" || pref == "action-required" && kind == "failed" {
					want++
				}
				if len(got) != want || got[want-1].Kind != "question" {
					t.Fatal(got)
				}
				c.Notifications.Preference = "input-only"
				s, err = ReadState(dir, c)
				if err != nil {
					t.Fatal(err)
				}
				got = collect(t, c, s, dir, rows, now.Add(5*time.Second), Outcome{})
				if len(got) != 1 || got[0].Kind != "question" {
					t.Fatal(got)
				}
				c.Notifications.Preference = "all"
				f.gap = true
				f.events = nil
				f.runs = map[string]t3.Run{"one": {RunID: "r", Status: kind, CompletedAt: now.Add(-time.Minute)}}
				rows, err = s.sync(t.Context(), f, c, now, true)
				if err != nil {
					t.Fatal(err)
				}
				got = collect(t, c, s, dir, rows, now, Outcome{})
				for _, n := range got {
					if n.Kind == kind {
						t.Fatal("muted work replayed")
					}
				}
			})
		}
	}
}

func TestReservationAssignment(t *testing.T) {
	_, _, dir, f := scenario(t)
	c, err := config(manual+"version: 2\nrouting: {strategy: per-project, allocation: reserved}\n", nil)
	if err != nil {
		t.Fatal(err)
	}
	s := NewState(c)
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil || len(s.Pending) > 0 || len(s.Active) != 2 || len(s.Topics) != 0 {
		t.Fatal(err, s)
	}
	c.Routing.Assignments = map[string]string{"b": "Team_B"}
	if _, err = s.TestTopic(c, "Team_B"); err != ErrRestart {
		t.Fatal("untested binding", err)
	}
	if err = s.activate(c, dir); err != nil {
		t.Fatal(err)
	}
	f.events = []t3.Event{input("first"), settle("completed", time.Minute)}
	rows, err = s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	got := collect(t, c, s, dir, rows, now, Outcome{})
	if len(got) != 1 || got[0].Topic != "Team_B" {
		t.Fatal(got)
	}
	c.Routing.Assignments["b"] = "different"
	if _, err = ReadState(dir, c); err != errBinding {
		t.Fatal(err)
	}
	c.Routing.Assignments["b"] = "Team_B"
	c.Routing.SingleTopic = "All"
	c.Routing.Strategy = "single"
	if err = s.activate(c, dir); err != nil {
		t.Fatal(err)
	}
	c.Routing.SingleTopic = "Other"
	if _, err = ReadState(dir, c); err != errBinding {
		t.Fatal(err)
	}
}

func TestSwitchAcrossRetries(t *testing.T) {
	c, _ := config(singleConfig, nil)
	dir := filepath.Join(t.TempDir(), "state")
	s := NewState(c)
	projects := []t3.Project{project("a", "Portal")}
	if err := s.Reconcile(c, projects); err != nil {
		t.Fatal(err)
	}
	threads := snapshot{"one": {ProjectID: "a", ThreadID: "one", WaitingForInput: true}}
	s.Pending["retry"] = Delivery{Kind: "question", Project: "a", Thread: "one", Created: now, Due: now}
	collect(t, c, s, dir, threads, now, Outcome{Retry: true})
	for _, strategy := range []string{"per-project", "single", "per-project"} {
		c.Routing.Strategy = strategy
		next, err := ReadState(dir, c)
		if err != nil {
			t.Fatal(err)
		}
		s = next
		if err := s.activate(c, dir); err != nil {
			t.Fatal(err)
		}
		if err := s.Reconcile(c, projects); err != nil {
			t.Fatal(err)
		}
		if err := s.Save(dir); err != nil {
			t.Fatal(err)
		}
	}
	s.Pending["new"] = Delivery{Kind: "approval", Project: "a", Thread: "one", Due: now}
	got := collect(t, c, s, dir, threads, now.Add(time.Minute), Outcome{})
	if len(got) != 2 || got[0].Topic != s.Topics["a"] || got[1].Topic != s.SingleTopic || got[0].Topic == got[1].Topic {
		t.Fatal(got)
	}
}
