package bridge

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"t3pulse/internal/t3"
)

var (
	ErrScratch = errors.New("Scratch identity changed, check managed root and restore mappings before resuming")
	ErrProject = errors.New("incomplete or ambiguous project list")
	nonASCII   = regexp.MustCompile(`[^a-z0-9]+`)
)

func newTopic(prefix, title, id string, used map[string]bool) (string, error) {
	slug := strings.Trim(nonASCII.ReplaceAllString(strings.ToLower(title), "-"), "-")
	if slug == "" {
		slug = "project"
	}
	sum := sha256.Sum256([]byte(id))
	suffix := hex.EncodeToString(sum[:])
	for n := 4; n <= 64-len(prefix)-3; n++ {
		end := min(len(slug), 64-len(prefix)-n-2)
		topic := prefix + "-" + strings.TrimRight(slug[:end], "-") + "-" + suffix[:n]
		if !used[topic] {
			return topic, nil
		}
	}
	return "", ErrProject
}

func (c Config) managed(root string) (bool, error) {
	if !filepath.IsAbs(root) {
		return false, ErrProject
	}
	root = filepath.Clean(root)
	if root == c.ScratchRoot {
		return true, nil
	}
	if c.T3.CLI == "" {
		return false, nil
	}
	if root == filepath.Join(c.T3.BaseDir, "scratch") {
		return true, nil
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil && !os.IsNotExist(err) {
		return false, ErrProject
	}
	return resolved == c.ScratchRoot, nil
}

// Build the whole replacement off to the side so a bad last page cannot leak assignments.
func (s *State) Reconcile(c Config, projects []t3.Project) error {
	if c.Environment != s.Environment || c.Ntfy.Prefix != s.Prefix {
		return ErrState
	}
	byID := make(map[string]t3.Project, len(projects))
	for _, p := range projects {
		if _, dup := byID[p.ID]; dup || !t3.ValidID(p.ID) {
			return ErrProject
		}
		byID[p.ID] = p
	}
	topics := maps.Clone(s.Topics)
	used := map[string]bool{s.Prefix + "-projects": true, s.Prefix + "-system": true, s.Prefix + "-scratch": true}
	for _, topic := range topics {
		used[topic] = true
	}
	active := map[string]string{}
	skipped := 0
	scratch := s.Scratch
	for _, id := range slices.Sorted(maps.Keys(byID)) {
		p := byID[id]
		if p.ArchivedAt != nil || p.DeletedAt != nil {
			continue
		}
		managed, err := c.managed(p.WorkspaceRoot)
		if err != nil {
			skipped++
			continue
		}
		if managed {
			if scratch != "" && scratch != id || topics[id] != "" && scratch != id {
				return ErrScratch
			}
			scratch = id
			topics[id] = s.Prefix + "-scratch"
			if !c.Notifications.Scratch {
				continue
			}
		} else if id == scratch {
			return ErrScratch
		} else if topics[id] == "" {
			topic, err := newTopic(s.Prefix, p.Title, id, used)
			if err != nil {
				return err
			}
			topics[id], used[topic] = topic, true
		}
		active[id] = p.Title
	}
	if !maps.Equal(s.Active, active) {
		s.DirectoryAt = time.Time{}
	}
	s.Skipped = skipped
	s.Topics, s.Active, s.Scratch = topics, active, scratch
	return nil
}

type Row struct {
	ID, Name, Topic string
	Shared          bool
}

func (s *State) Rows() []Row {
	rows := make([]Row, 0, len(s.Active))
	for id, name := range s.Active {
		rows = append(rows, Row{id, name, s.Topics[id], s.Scratch == id})
	}
	slices.SortFunc(rows, func(a, b Row) int {
		if a.Name == b.Name {
			return strings.Compare(a.Topic, b.Topic)
		}
		return strings.Compare(a.Name, b.Name)
	})
	return rows
}
