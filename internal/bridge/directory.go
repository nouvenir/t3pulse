package bridge

import (
	"maps"
	"slices"
	"strings"
	"time"
)

type directory struct {
	topic, origin string
}

func (c Config) directories() []directory {
	if !c.Routing.Directory {
		return nil
	}
	topic := c.Routing.Prefix + "-projects"
	dirs := []directory{{topic: topic}}
	if origin := c.SubscriptionURL(); origin != "" {
		dirs = append(dirs, directory{topic + "-android", origin})
	}
	return dirs
}

func (d directory) key() string {
	if d.origin == "" {
		return "directory/" + d.topic + "/"
	}
	return "directory/" + d.topic + "/" + strings.TrimPrefix(d.origin, "https://") + "/"
}

func (s *State) scheduleDirectories(c Config, previous map[string]string, now time.Time) {
	dirs := c.directories()
	maps.DeleteFunc(s.Seen, func(key string, _ time.Time) bool {
		return strings.HasPrefix(key, "directory/") && !slices.ContainsFunc(dirs, func(d directory) bool { return key == d.key() })
	})
	maps.DeleteFunc(s.Pending, func(key string, item Delivery) bool {
		if item.Kind != "directory" {
			return false
		}
		_, active := s.Active[item.Project]
		return !active || !slices.ContainsFunc(dirs, func(d directory) bool { return strings.HasPrefix(key, d.key()) })
	})
	for _, d := range dirs {
		key := d.key()
		last, exists := s.Seen[key]
		full := !exists || !last.IsZero() && now.Sub(last) >= 24*time.Hour
		if full {
			s.Seen[key] = time.Time{}
		}
		due := now
		for k, item := range s.Pending {
			if strings.HasPrefix(k, key) && item.Due.After(due) {
				due = item.Due
			}
		}
		for id, name := range s.Active {
			fullKey, deltaKey := key+"full/"+id, key+"delta/"+id
			if full {
				if item, ok := s.Pending[deltaKey]; ok {
					s.Pending[fullKey] = item
					delete(s.Pending, deltaKey)
				}
				s.queue(fullKey, Delivery{Kind: "directory", Project: id, Created: now, Due: due})
				continue
			}
			if _, pending := s.Pending[fullKey]; pending {
				continue
			}
			old, known := previous[id]
			if known && (old == name || id == s.Scratch || projectLabel(old) == projectLabel(name)) {
				continue
			}
			s.queue(deltaKey, Delivery{Kind: "directory", Project: id, Created: now, Due: due})
		}
	}
	s.finishDirectories(dirs, now)
}

func (s *State) finishDirectories(dirs []directory, now time.Time) bool {
	changed := false
next:
	for _, d := range dirs {
		key := d.key()
		if last, ok := s.Seen[key]; !ok || !last.IsZero() {
			continue
		}
		for k := range s.Pending {
			if strings.HasPrefix(k, key+"full/") {
				continue next
			}
		}
		s.Seen[key] = now
		changed = true
	}
	return changed
}
