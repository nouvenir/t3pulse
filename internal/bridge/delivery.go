package bridge

import (
	"context"
	"maps"
	"math/rand/v2"
	"slices"
	"time"

	"t3pulse/internal/t3"
)

type Notice struct {
	Minimal                                                    bool
	Kind, Topic, Project, Provider, Title, Environment, Thread string
	Rows                                                       []Row
	Created                                                    time.Time
}

type Outcome struct {
	Reject bool
	Retry  bool
	After  time.Duration
}

type Publish func(context.Context, Notice) Outcome

func backoff(attempt int) time.Duration {
	delay := time.Second << min(max(attempt, 0), 8)
	return delay + time.Duration(rand.Int64N(int64(delay/2)))
}

func (s *State) notice(c Config, d Delivery, t t3.Thread, now time.Time) (Notice, bool) {
	strategy := s.strategyFor(d)
	n := Notice{Kind: d.Kind, Created: d.Created}
	if d.Thread == "" {
		if strategy == "single" {
			n.Topic = s.SingleTopic
			return n, d.Kind != "directory"
		}
		if s.Version == 2 && s.Allocation != "prefix" {
			return Notice{}, false
		}
		if d.Kind == "directory" {
			if !c.Routing.Directory {
				return Notice{}, false
			}
			n.Topic = s.Prefix + "-projects"
			n.Rows = s.Rows()
		} else {
			n.Topic = s.Prefix + "-system"
		}
		return n, true
	}
	if d.Project != t.ProjectID || t.ThreadID != d.Thread || !s.allowed(c, t) {
		return Notice{}, false
	}
	if d.Run != "" && now.Sub(d.Created) > c.Notifications.Replay {
		return Notice{}, false
	}
	switch d.Kind {
	case "completed":
		if t.LatestRunID != d.Run || t.Status != "completed" || t.WaitingForInput {
			return Notice{}, false
		}
	case "failed":
	case "approval", "question", "input":
		if !t.WaitingForInput {
			return Notice{}, false
		}
	default:
		return Notice{}, false
	}
	n.Topic = s.Topics[d.Project]
	if strategy == "single" {
		n.Topic = s.SingleTopic
	}
	if n.Topic == "" {
		return Notice{}, false
	}
	n.Project = s.Active[d.Project]
	n.Provider, n.Title = t.ProviderInstanceID, t.Title
	if env := t.Environment(); env == s.Environment {
		n.Environment, n.Thread = env, t.ThreadID
	}
	return n, true
}

func (s *State) dispatch(ctx context.Context, c Config, dir string, threads snapshot, now time.Time, publish Publish, report func(string)) error {
	if s.discardMuted(c, now) {
		if err := s.Save(dir); err != nil {
			return err
		}
	}
	start := time.Now()
	for _, k := range slices.Sorted(maps.Keys(s.Pending)) {
		if time.Since(start) > 3*time.Second {
			break
		}
		d := s.Pending[k]
		if d.Due.After(now) || threads == nil && (d.Thread != "" || d.Kind == "directory") {
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		n, ok := s.notice(c, d, threads[d.Thread], now)
		if !ok {
			if d.Thread == "" && d.Kind != "directory" {
				if text := label(d.Kind, c.Notifications.Language); text != "" {
					report(text)
				}
			}
			delete(s.Pending, k)
			if err := s.Save(dir); err != nil {
				return err
			}
			continue
		}
		result := publish(ctx, n)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if result.Retry {
			d.Due = now.Add(time.Since(start) + max(result.After, backoff(d.Attempts)))

			d.Attempts = min(10, d.Attempts+1)
			s.Pending[k] = d
			if d.Attempts == 1 {
				report("publish unavailable")
			}
		} else {
			if result.Reject {
				report("publish rejected")
			}
			delete(s.Pending, k)
			if d.Thread != "" {
				s.Seen[k] = now
			}
		}
		if err := s.Save(dir); err != nil {
			return err
		}
	}
	return nil
}
