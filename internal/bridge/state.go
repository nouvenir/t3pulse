package bridge

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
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
	Strategy                            string `json:",omitempty"`
	Kind, Project, Thread, Run, Request string
	Created, Due                        time.Time
	Attempts                            int
}

type State struct {
	Skipped                                   int `json:"-"`
	Version                                   int
	Environment, Prefix, Scratch              string
	Origin, Allocation, Strategy, SingleTopic string
	Topics, Active                            map[string]string
	Cursors                                   map[string]string
	Pending                                   map[string]Delivery
	Seen                                      map[string]time.Time
	Incidents                                 map[string]bool
	DirectoryAt                               time.Time
}

var (
	ErrDestination     = errors.New("ntfy destination changed. Restore the confirmed URL or use separate config, data and credentials for a new server")
	ErrState           = errors.New("missing or incompatible state, check destination and environment or restore a private backup")
	randomTopicPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)
	topicPattern       = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
	projectSuffix      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*-[0-9a-f]{4,}$`)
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

func randomTopic() string {
	var b [16]byte
	rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func NewState(c Config) *State {
	single := c.Routing.SingleTopic
	switch c.Routing.Allocation {
	case "random":
		single = randomTopic()
	case "prefix":
		single = c.Routing.Prefix + "-" + randomTopic()
	}
	return &State{Version: 2, Environment: c.Environment, Prefix: c.Routing.Prefix,
		Origin: c.Ntfy.URL, Strategy: c.Routing.Strategy, Allocation: c.Routing.Allocation, SingleTopic: single,
		Topics: map[string]string{}, Active: map[string]string{}, Cursors: map[string]string{},
		Pending: map[string]Delivery{}, Seen: map[string]time.Time{}, Incidents: map[string]bool{}}
}

func StatePath(dir string) string { return filepath.Join(dir, "state.json") }

func ReadState(dir string, c Config) (*State, error) {
	if !t3.ValidID(c.Environment) || !prefixPattern.MatchString(c.Routing.Prefix) {
		return nil, ErrConfig
	}
	data, err := private.Read(StatePath(dir))
	if errors.Is(err, os.ErrNotExist) {
		if c.Version == 2 {
			return nil, ErrState
		}
		return &State{Version: 1, Environment: c.Environment, Prefix: c.Routing.Prefix,
			Topics: map[string]string{}, Active: map[string]string{}, Cursors: map[string]string{},
			Pending: map[string]Delivery{}, Seen: map[string]time.Time{}, Incidents: map[string]bool{}}, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeState(data, c)
}

func decodeState(data []byte, c Config) (*State, error) {
	var s State
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF || s.Environment != c.Environment || s.Prefix != c.Routing.Prefix || !s.valid() {
		return nil, ErrState
	}
	if c.Version == 2 {
		if s.Version == 2 && s.Origin != c.Ntfy.URL {
			return nil, ErrDestination
		}
		if s.Version != 2 || s.Allocation != c.Routing.Allocation {
			return nil, ErrState
		}
		if s.Allocation == "reserved" {
			if err := s.checkReservations(c); err != nil {
				return nil, err
			}
		}
	} else if s.Version != 1 {
		return nil, ErrState
	}
	return &s, nil
}

func (s *State) valid() bool {
	if s.Version == 2 {
		if _, err := t3.Origin(s.Origin, ""); err != nil || !validStrategy(s.Strategy) {
			return false
		}
		switch s.Allocation {
		case "random":
			if !randomTopicPattern.MatchString(s.SingleTopic) {
				return false
			}
		case "reserved":
			if s.Strategy == "single" && s.SingleTopic == "" || !validReservations(s.SingleTopic, s.Topics) {
				return false
			}
		case "prefix":
			suffix, ok := strings.CutPrefix(s.SingleTopic, s.Prefix+"-")
			if hostedOrigin(s.Origin) || !ok || !randomTopicPattern.MatchString(suffix) {
				return false
			}
		default:
			return false
		}
	} else if s.Version != 1 || s.Origin != "" || s.SingleTopic != "" || s.Strategy != "" || s.Allocation != "" {
		return false
	}
	if !t3.ValidID(s.Environment) || !prefixPattern.MatchString(s.Prefix) || s.Topics == nil || s.Active == nil || s.Pending == nil || s.Seen == nil || s.Cursors == nil || s.Incidents == nil {
		return false
	}
	for _, d := range s.Pending {
		if d.Strategy != "" && (s.Version != 2 || !validStrategy(d.Strategy) || d.Strategy == "single" && s.SingleTopic == "") {
			return false
		}
	}
	if s.Allocation != "reserved" {
		used := map[string]bool{s.SingleTopic: true}
		for id, topic := range s.Topics {
			if !t3.ValidID(id) || used[topic] || !topicPattern.MatchString(topic) {
				return false
			}
			if s.Allocation == "random" {
				if !randomTopicPattern.MatchString(topic) {
					return false
				}
			} else if id == s.Scratch {
				if topic != s.Prefix+"-scratch" {
					return false
				}
			} else if suffix, ok := strings.CutPrefix(topic, s.Prefix+"-"); !ok || !projectSuffix.MatchString(suffix) {
				return false
			}
			used[topic] = true
		}
	}
	if s.Scratch != "" && (!t3.ValidID(s.Scratch) || s.Version == 1 && s.Topics[s.Scratch] == "") {
		return false
	}
	for id := range s.Active {
		if !t3.ValidID(id) || s.Strategy != "single" && s.Allocation != "reserved" && s.Topics[id] == "" {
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
	return private.Write(StatePath(dir), b)
}
