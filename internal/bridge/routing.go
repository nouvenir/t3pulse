package bridge

import (
	"errors"
	"maps"
	"time"

	"t3pulse/internal/t3"
)

func validStrategy(strategy string) bool {
	return strategy == "single" || strategy == "per-project"
}

func (c Config) validateRouting() error {
	r, n := c.Routing, c.Notifications
	if !validStrategy(r.Strategy) || n.Content != "minimal" && n.Content != "detailed" || n.Preference != "all" && n.Preference != "action-required" && n.Preference != "input-only" {
		return ErrConfig
	}
	if r.Directory && (r.Allocation != "prefix" || r.Strategy != "per-project") {
		return errors.New("a directory requires per-project routing with a protected prefix")
	}
	if (r.Allocation == "random") != c.Ntfy.Anonymous {
		return ErrConfig
	}
	if r.Allocation != "reserved" && (r.SingleTopic != "" || len(r.Assignments) > 0) {
		return errors.New("manual topics require reserved allocation")
	}
	switch r.Allocation {
	case "random":
		if n.Content == "detailed" && !n.AllowPublicDetails {
			return errors.New("public alerts can expose names, titles and links. Set notifications.allowPublicDetails to true to accept this risk")
		}
	case "prefix":
		if hostedOrigin(c.Ntfy.URL) {
			return errors.New("protected prefixes require self-hosted ntfy, use a separate setup for ntfy.sh")
		}
	case "reserved":
		if r.Strategy == "single" && r.SingleTopic == "" {
			return errors.New("supply the reserved topic with --topic or routing.singleTopic")
		}
		if !validReservations(r.SingleTopic, r.Assignments) {
			return errors.New("use unique reserved topics and valid project IDs")
		}
	default:
		return ErrConfig
	}
	return nil
}

func validReservations(single string, assignments map[string]string) bool {
	if single != "" && !topicPattern.MatchString(single) {
		return false
	}
	used := map[string]bool{single: true}
	for id, topic := range assignments {
		if !t3.ValidID(id) || used[topic] || !topicPattern.MatchString(topic) {
			return false
		}
		used[topic] = true
	}
	return true
}

var ErrRestart = errors.New("routing changes pending. Start or restart t3pulse serve before listing or testing topics")
var errBinding = errors.New("saved reservations cannot be changed. Restore the original mappings or use a separate setup")

func (s *State) RoutingPending(c Config) bool {
	r := c.Routing
	return s.Version == 2 && (s.Strategy != r.Strategy || s.Allocation == "reserved" && (s.SingleTopic != r.SingleTopic || !maps.Equal(s.Topics, r.Assignments)))
}

func (s *State) checkReservations(c Config) error {
	r := c.Routing
	if s.SingleTopic != "" && s.SingleTopic != r.SingleTopic {
		return errBinding
	}
	for id, topic := range s.Topics {
		if r.Assignments[id] != topic {
			return errBinding
		}
	}
	for id := range r.Assignments {
		if s.Topics[id] != "" {
			continue
		}
		if _, ok := s.Active[id]; !ok || r.Strategy == "single" {
			return errors.New("assign only discovered project IDs in per-project mode. Restore the previous settings and run t3pulse projects")
		}
	}
	return nil
}

func (s *State) activate(c Config, dir string) error {
	changed := s.discardMuted(c, time.Now())
	if !s.RoutingPending(c) && !changed {
		return nil
	}
	if s.Allocation == "reserved" {
		if err := s.checkReservations(c); err != nil {
			return err
		}
		s.SingleTopic = c.Routing.SingleTopic
		maps.Copy(s.Topics, c.Routing.Assignments)
	}
	if s.Strategy != c.Routing.Strategy {
		for k, d := range s.Pending {
			if d.Strategy == "" {
				d.Strategy = s.Strategy
				s.Pending[k] = d
			}
		}
		s.Strategy = c.Routing.Strategy
		s.DirectoryAt = time.Time{}
		if s.Strategy == "per-project" && s.Allocation != "reserved" {
			// The first scan will populate active projects and assign missing topics together.
			s.Active = map[string]string{}
		}
	}
	return s.Save(dir)
}

func (s *State) strategyFor(d Delivery) string {
	if d.Strategy != "" {
		return d.Strategy
	}
	return s.Strategy
}

func (s *State) discardMuted(c Config, now time.Time) bool {
	changed := false
	for key, d := range s.Pending {
		muted := false
		switch d.Kind {
		case "completed":
			muted = c.Notifications.Preference != "all"
		case "failed":
			muted = c.Notifications.Preference == "input-only"
		case "directory":
			muted = !c.Routing.Directory
		}
		if d.Thread != "" && s.strategyFor(d) == "per-project" && s.Topics[d.Project] == "" {
			muted = true
		}
		if !muted {
			continue
		}
		if d.Run != "" {
			s.Seen[key] = now
		}
		delete(s.Pending, key)
		changed = true
	}
	return changed
}
