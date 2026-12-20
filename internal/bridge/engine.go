package bridge

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"t3pulse/internal/t3"
)

var ErrEnvironment = errors.New("T3 environment mismatch")

type source interface {
	Poll(context.Context, string, string) (t3.Batch, error)
	Threads(context.Context) ([]t3.Thread, error)
	Projects(context.Context) ([]t3.Project, error)
	Latest(context.Context, string) (t3.Run, error)
}

type snapshot map[string]t3.Thread

func indexThreads(c Config, rows []t3.Thread) (snapshot, error) {
	result := make(snapshot, len(rows))
	for _, t := range rows {
		if env := t.Environment(); env != "" && env != c.Environment {
			return nil, ErrEnvironment
		}
		if _, dup := result[t.ThreadID]; dup || !t3.ValidThreadID(t.ThreadID) || !t3.ValidID(t.ProjectID) {
			return nil, t3.ErrResponse
		}
		result[t.ThreadID] = t
	}
	return result, nil
}

type changes struct {
	events    []t3.Event
	cursors   map[string]string
	cold, gap bool
}

func drain(ctx context.Context, src source, old map[string]string) (changes, error) {
	ch := changes{cursors: maps.Clone(old), cold: len(old) == 0}
	for _, name := range t3.Streams {
		for page := 0; ; page++ {
			if page >= 1000 {
				return changes{}, t3.ErrResponse
			}
			b, err := src.Poll(ctx, name, ch.cursors[name])
			if err != nil {
				return changes{}, err
			}
			ch.cursors[name] = b.Cursor
			ch.gap = ch.gap || b.Truncated
			if !ch.cold {
				ch.events = append(ch.events, b.Events...)
			}
			if !b.HasMore {
				break
			}
		}
	}
	return ch, nil
}

func waitPrefix(id string) string { return "wait/" + id + "/" }

func (s *State) queue(key string, d Delivery) {
	if _, seen := s.Seen[key]; seen {
		return
	}
	if _, exists := s.Pending[key]; !exists {
		s.Pending[key] = d
	}
}

func (s *State) incident(name string, on bool, now time.Time) {
	if s.Incidents[name] == on {
		return
	}
	key := "system/" + name
	if !on && name == "gap" {
		delete(s.Incidents, name)
		return
	}
	delete(s.Pending, key)
	if on {
		s.Incidents[name] = true
	} else {
		delete(s.Incidents, name)
		if name != "offline" {
			return
		}
		name = "recovered"
	}
	s.Pending[key] = Delivery{Kind: name, Created: now, Due: now}
}

func (s *State) terminal(c Config, t t3.Thread, run, outcome string, at, now time.Time) {
	if run == "" || at.IsZero() || at.After(now.Add(time.Minute)) || now.Sub(at) > c.Notifications.Replay {
		return
	}
	due := at
	switch outcome {
	case "completed":
		due = at.Add(c.Notifications.Delay)
	case "failed":
	default:
		return
	}
	s.queue("run/"+t.ThreadID+"/"+run, Delivery{Kind: outcome, Project: t.ProjectID, Thread: t.ThreadID, Run: run, Created: at, Due: due})
}

func (s *State) allowed(c Config, t t3.Thread) bool {
	_, active := s.Active[t.ProjectID]
	return active && (t.RelationshipToParent != "subagent" || c.Notifications.Subagents) && (t.ProjectID != s.Scratch || c.Notifications.Scratch)
}

func (s *State) clearFallback(id string) {
	key := waitPrefix(id)
	delete(s.Seen, key)
	delete(s.Pending, key)
}

func (s *State) apply(c Config, ch changes, threads snapshot, now time.Time) {
	s.Cursors = ch.cursors
	for _, e := range ch.events {
		key := waitPrefix(e.ThreadID) + e.RequestID
		if e.Type == t3.Resolved {
			delete(s.Pending, key)
			delete(s.Seen, key)
			s.Seen["resolved/"+key] = now
			s.clearFallback(e.ThreadID)
			continue
		}
		t, ok := threads[e.ThreadID]
		if !ok || t.ProjectID != e.ProjectID || !s.allowed(c, t) || e.IsSubagentChild && !c.Notifications.Subagents {
			continue
		}
		switch e.Type {
		case t3.Settled:
			if !t.WaitingForInput {
				s.clearFallback(e.ThreadID)
			}
			s.terminal(c, t, e.RunID, e.Outcome, e.OccurredAt, now)
		case t3.Input:
			if _, done := s.Seen["resolved/"+key]; done || !t.WaitingForInput {
				continue
			}
			if ch.gap {
				continue
			}
			kind := "input"
			switch e.Kind {
			case "approval":
				kind = "approval"
			case "user_input":
				kind = "question"
			}
			delete(s.Pending, waitPrefix(t.ThreadID))
			s.queue(key, Delivery{Kind: kind, Project: t.ProjectID, Thread: t.ThreadID, Request: e.RequestID, Created: e.OccurredAt, Due: now})
		}
	}
	waiting := map[string]bool{}
	for k, at := range s.Seen {
		if strings.HasPrefix(k, "wait/") {
			id, _, _ := strings.Cut(k[len("wait/"):], "/")
			if !threads[id].WaitingForInput {
				delete(s.Seen, k)
			} else {
				waiting[id] = true
			}
		} else if now.Sub(at) > c.Notifications.Replay+time.Minute {
			delete(s.Seen, k)
		}
	}
	for k, d := range s.Pending {
		if d.Thread == "" {
			continue
		}
		t := threads[d.Thread]
		if d.Project != t.ProjectID || !s.allowed(c, t) || d.Run != "" && now.Sub(d.Created) > c.Notifications.Replay {
			delete(s.Pending, k)
			continue
		}
		if d.Run == "" {
			if !t.WaitingForInput || ch.gap && d.Request != "" {
				delete(s.Pending, k)
			} else {
				waiting[d.Thread] = true
			}
		}
	}
	if ch.cold || ch.gap {
		for _, t := range threads {
			if t.WaitingForInput && s.allowed(c, t) && !waiting[t.ThreadID] {
				s.queue(waitPrefix(t.ThreadID), Delivery{Kind: "input", Project: t.ProjectID, Thread: t.ThreadID, Created: now, Due: now})
			}
		}
	}
	s.incident("gap", ch.gap, now)
	s.discardMuted(c, now)
}

func (s *State) recoverRuns(ctx context.Context, src source, c Config, threads snapshot, now time.Time) error {
	for _, t := range threads {
		if !s.allowed(c, t) || t.LatestRunID == "" || t.Status != "completed" && t.Status != "failed" {
			continue
		}
		if !t.UpdatedAt.IsZero() && now.Sub(t.UpdatedAt) > c.Notifications.Replay {
			continue
		}
		run, err := src.Latest(ctx, t.ThreadID)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, t3.ErrAuth) {
			return err
		}
		if err == nil && run.RunID == t.LatestRunID && run.Status == t.Status {
			s.terminal(c, t, run.RunID, run.Status, run.CompletedAt, now)
		}
	}
	return nil
}

func (s *State) sync(ctx context.Context, src source, c Config, now time.Time, scan bool) (snapshot, error) {
	ch, err := drain(ctx, src, s.Cursors)
	if err != nil {
		return nil, err
	}
	rows, err := src.Threads(ctx)
	if err != nil {
		return nil, err
	}
	threads, err := indexThreads(c, rows)
	if err != nil {
		return nil, err
	}
	if scan || ch.cold || ch.gap || len(ch.events) > 0 || len(s.Pending) > 0 {
		projects, err := src.Projects(ctx)
		if err != nil {
			return nil, err
		}
		if err = s.Reconcile(c, projects); err != nil {
			return nil, err
		}
		s.incident("skipped", s.Skipped > 0, now)
	}
	if ch.gap && !ch.cold {
		if err = s.recoverRuns(ctx, src, c, threads, now); err != nil {
			return nil, err
		}
	}
	s.apply(c, ch, threads, now)
	if c.Routing.Directory && (s.DirectoryAt.IsZero() || now.Sub(s.DirectoryAt) >= 6*time.Hour) {
		s.Pending["directory"] = Delivery{Kind: "directory", Created: now, Due: now}
		s.DirectoryAt = now
	}
	return threads, nil
}
