package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"t3pulse/internal/private"
	"t3pulse/internal/t3"
)

type Delivery struct {
	Kind, Project, Thread, Run, Request string
	Created, Due                        time.Time
	Attempts                            int
}

type State struct {
	Skipped                      int `json:"-"`
	Version                      int
	Environment, Prefix, Scratch string
	Topics, Active               map[string]string
	Cursors                      map[string]string
	Pending                      map[string]Delivery
	Seen                         map[string]time.Time
	Incidents                    map[string]bool
	DirectoryAt                  time.Time
}

var (
	ErrState      = errors.New("incompatible or corrupt state, check environment and restore a private backup")
	topicPattern  = regexp.MustCompile(`^[a-z0-9_-]{1,64}$`)
	projectSuffix = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*-[0-9a-f]{4,}$`)
)

func Lock(dir string) (*os.File, error) {
	if err := private.Directory(dir); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "writer.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, errors.New("cannot lock state directory, check for another writer")
	}
	return f, nil
}

func ReadState(dir string, c Config) (*State, error) {
	if !t3.ValidID(c.Environment) || !prefixPattern.MatchString(c.Ntfy.Prefix) {
		return nil, ErrConfig
	}
	data, err := private.Read(filepath.Join(dir, "state.json"))
	if errors.Is(err, os.ErrNotExist) {
		return &State{Version: 1, Environment: c.Environment, Prefix: c.Ntfy.Prefix,
			Topics: map[string]string{}, Active: map[string]string{}, Cursors: map[string]string{},
			Pending: map[string]Delivery{}, Seen: map[string]time.Time{}, Incidents: map[string]bool{}}, nil
	}
	if err != nil {
		return nil, err
	}
	var s State
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF || s.Environment != c.Environment || s.Prefix != c.Ntfy.Prefix || !s.valid() {
		return nil, ErrState
	}
	return &s, nil
}

func (s *State) valid() bool {
	if s.Version != 1 || !t3.ValidID(s.Environment) || !prefixPattern.MatchString(s.Prefix) || s.Topics == nil || s.Active == nil || s.Pending == nil || s.Seen == nil || s.Cursors == nil || s.Incidents == nil {
		return false
	}
	used := map[string]bool{s.Prefix + "-projects": true, s.Prefix + "-system": true}
	for id, topic := range s.Topics {
		if !t3.ValidID(id) || used[topic] || !topicPattern.MatchString(topic) || !strings.HasPrefix(topic, s.Prefix+"-") || (id == s.Scratch) != (topic == s.Prefix+"-scratch") {
			return false
		}
		if id != s.Scratch && !projectSuffix.MatchString(strings.TrimPrefix(topic, s.Prefix+"-")) {
			return false
		}
		used[topic] = true
	}
	if s.Scratch != "" && s.Topics[s.Scratch] == "" {
		return false
	}
	for id := range s.Active {
		if s.Topics[id] == "" {
			return false
		}
	}
	if len(s.Cursors) > 0 {
		if len(s.Cursors) != len(t3.Streams) {
			return false
		}
		for _, k := range t3.Streams {
			if s.Cursors[k] == "" {
				return false
			}
		}
	}
	return true
}

func (s *State) Save(dir string) error {
	if !s.valid() {
		return ErrState
	}
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return private.Write(filepath.Join(dir, "state.json"), b)
}
