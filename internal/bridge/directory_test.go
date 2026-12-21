package bridge

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

const directoryConfig = manual + "version: 2\nrouting: {strategy: per-project, allocation: prefix, directory: true}\n"

func TestPhoneOrigin(t *testing.T) {
	for _, raw := range []string{"", "http://ntfy.example", "https://ntfy.sh", "https://localhost", "https://LOCALHOST.", "https://127.0.0.2", "https://[::1]", "https://[::]", "https://0.0.0.0", "https://ntfy.example:65536", "https://ntfy.example:0", "https://ntfy.example/", "https://secret@ntfy.example", "https://ntfy.example?a=secret", "https://ntfy.example#secret"} {
		_, err := config(directoryConfig+fmt.Sprintf("ntfy: {subscriptionUrl: %q}", raw), nil)
		if err == nil || strings.Contains(err.Error(), "secret") {
			t.Errorf("invalid address %q: %v", raw, err)
		}
	}
	for _, raw := range []string{"https://notify.example", "https://[fd00::a]:8443", "https://10.0.0.1"} {
		c, err := config(directoryConfig+"ntfy: {url: '"+raw+"'}", nil)
		if err != nil || c.SubscriptionURL() != raw {
			t.Fatal(raw, err)
		}
	}
}

func TestDirectoryDeltas(t *testing.T) {
	c, s, dir, f := scenario(t)
	c.Ntfy.SubscriptionURL = "https://phone.example"
	f.threads = nil
	scan := func(age time.Duration, count int) []Notice {
		t.Helper()
		at := now.Add(age)
		rows, err := s.sync(t.Context(), f, c, at, true)
		if err != nil {
			t.Fatal(err)
		}
		got := collect(t, c, s, dir, rows, at, Outcome{})
		if len(got) != count {
			t.Fatalf("at %v expected %d, got %+v", age, count, got)
		}
		return got
	}
	scan(0, 4)
	topic := s.Topics["a"]
	f.projects[0].Title = "Portal  "
	scan(time.Hour, 0)
	f.projects[0].Title = "New name"
	for _, n := range scan(2*time.Hour, 2) {
		if n.Row.Topic != topic || n.Row.Name != "New name" {
			t.Fatal(n)
		}
	}
	f.projects[0].ArchivedAt = &now
	scan(3*time.Hour, 0)
	f.projects[0].ArchivedAt = nil
	scan(4*time.Hour, 2)
	f.projects = append(f.projects, project("c", "Three"))
	scan(23*time.Hour, 2)
	scan(24*time.Hour, 6)
	c.Ntfy.SubscriptionURL = "https://new.example"
	for _, n := range scan(25*time.Hour, 3) {
		if n.Topic != "t3-projects-android" || n.SubscriptionURL != c.Ntfy.SubscriptionURL {
			t.Fatal(n)
		}
	}
	c.Ntfy.SubscriptionURL = ""
	scan(26*time.Hour, 0)
	if _, err := s.TestTopic(c, "t3-projects-android"); err == nil {
		t.Fatal("Android directory still active")
	}
	c.Routing.Directory = false
	scan(27*time.Hour, 0)
	c.Routing.Directory = true
	scan(28*time.Hour, 3)
}

func TestDirectoryRetry(t *testing.T) {
	c, s, dir, f := scenario(t)
	c.Ntfy.SubscriptionURL = "https://notify.example"
	f.threads = nil
	f.projects = append(f.projects, project("c", "Three"))
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	err = s.dispatch(t.Context(), c, dir, rows, now, func(_ context.Context, n Notice) Outcome {
		if n.Topic == "t3-projects-android" {
			count++
			if n.Row.ID == "b" {
				return Outcome{Retry: true, After: 10 * time.Minute}
			}
		}
		return Outcome{}
	}, func(string) {})
	if err != nil || count != 2 || len(s.Pending) != 2 {
		t.Fatal(count, s.Pending, err)
	}
	s, err = ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	f.projects[1].Title = "Updated"
	f.projects = append(f.projects, project("d", "Four"))
	resume := func(at time.Time) []Notice {
		t.Helper()
		rows, err := s.sync(t.Context(), f, c, at, true)
		if err != nil {
			t.Fatal(err)
		}
		return collect(t, c, s, dir, rows, at, Outcome{})
	}
	if got := resume(now.Add(8 * time.Minute)); len(got) != 2 || got[0].Topic != "t3-projects" || got[0].Row.ID != "b" || got[1].Row.ID != "d" {
		t.Fatal(got)
	}
	got := resume(now.Add(11 * time.Minute))
	if len(got) != 3 {
		t.Fatal(got)
	}
	for _, n := range got {
		if n.Topic != "t3-projects-android" || n.Row.ID == "a" || n.Row.ID == "b" && n.Row.Name != "Updated" {
			t.Fatal(n)
		}
	}
	got = resume(now.Add(24 * time.Hour))
	if len(got) != 4 {
		t.Fatal(got)
	}
	for _, n := range got {
		if n.Topic != "t3-projects" {
			t.Fatal(n)
		}
	}
	if got := resume(now.Add(24*time.Hour + 11*time.Minute)); len(got) != 4 || got[0].Topic != "t3-projects-android" {
		t.Fatal(got)
	}
}

func TestDirectoryPassEnds(t *testing.T) {
	for _, archive := range []bool{true, false} {
		c, s, dir, f := scenario(t)
		f.threads = nil
		rows, err := s.sync(t.Context(), f, c, now, true)
		if err != nil {
			t.Fatal(err)
		}
		if archive {
			f.projects = nil
			if _, err = s.sync(t.Context(), f, c, now, true); err != nil {
				t.Fatal(err)
			}
		}
		collect(t, c, s, dir, rows, now, Outcome{Reject: true})
		if len(s.Pending) != 0 || !s.Seen[c.directories()[0].key()].Equal(now) {
			t.Fatal(s.Pending, s.Seen)
		}
	}
}

func TestDirectoryYieldsToAlert(t *testing.T) {
	c, s, dir, f := scenario(t)
	for i := 0; i < 50; i++ {
		f.projects = append(f.projects, project(fmt.Sprint(i), "Example"))
	}
	rows, err := s.sync(t.Context(), f, c, now, true)
	if err != nil {
		t.Fatal(err)
	}
	got := collect(t, c, s, dir, rows, now, Outcome{Retry: true, After: time.Minute})
	if len(got) != 1 || got[0].Kind != "input" {
		t.Fatal(got)
	}
	got = collect(t, c, s, dir, rows, now.Add(time.Second), Outcome{Retry: true, After: time.Minute})
	if len(got) != 1 || got[0].Kind != "directory" {
		t.Fatal(got)
	}
	for _, item := range s.Pending {
		if item.Due.Before(now.Add(time.Minute)) {
			t.Fatal(item)
		}
	}
}

func TestDirectoryUpgrade(t *testing.T) {
	for _, legacy := range []bool{true, false} {
		path, dir, s := legacyFiles(t)
		delete(s.Pending, "system/offline")
		s.DirectoryAt = now
		s.Pending["directory"] = Delivery{Kind: "directory", Created: now, Due: now}
		if !legacy {
			s.Version, s.Origin, s.Allocation, s.Strategy, s.SingleTopic = 2, "https://file.example", "prefix", "per-project", "t3-"+strings.Repeat("0", 32)
			writeConfig := directoryConfig + "ntfy: {url: 'https://file.example'}"
			if err := os.WriteFile(path, []byte(writeConfig), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := s.Save(dir); err != nil {
			t.Fatal(err)
		}
		if legacy {
			if err := Migrate(path, dir, approve); err != nil {
				t.Fatal(err)
			}
		}
		c, err := ReadConfig(path)
		if err != nil {
			t.Fatal(err)
		}
		s, err = ReadState(dir, c)
		if err != nil {
			t.Fatal(err)
		}
		f := &fake{projects: []t3.Project{project("alpha", "Portal")}}
		rows, err := s.sync(t.Context(), f, c, now, true)
		if err != nil {
			t.Fatal(err)
		}
		got := collect(t, c, s, dir, rows, now, Outcome{})
		if len(got) != 2 || got[0].Topic == got[1].Topic || got[0].Row.Topic != s.Topics["alpha"] {
			t.Fatal(got)
		}
	}
}

type failedRecovery struct{ *fake }

func (failedRecovery) Latest(context.Context, string) (t3.Run, error) { return t3.Run{}, t3.ErrAuth }

func TestDirectoryRecoveryFailure(t *testing.T) {
	c, s, _, f := scenario(t)
	for _, stream := range t3.Streams {
		s.Cursors[stream] = "old"
	}
	f.gap = true
	if _, err := s.sync(t.Context(), failedRecovery{f}, c, now, true); !errors.Is(err, t3.ErrAuth) || len(s.Seen) != 0 {
		t.Fatal(err, s.Seen)
	}
}
