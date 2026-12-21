package bridge

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"t3pulse/internal/t3"
)

const manual = "environment: home\nscratchRoot: /t3/scratch\n"

func config(text string, env map[string]string) (Config, error) {
	return parse([]byte(text), func(k string) (string, bool) { v, ok := env[k]; return v, ok })
}

func setup(t *testing.T) (Config, *State, string) {
	t.Helper()
	c, err := config(manual, nil)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "data")
	s, err := ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	return c, s, dir
}

func TestConfig(t *testing.T) {
	for _, s := range []string{"unknown: 1", "ntfy: {token: secret}", "ntfy: {url: 'http://example.org'}", "ntfy: {topicPrefix: '../evil'}", "notifications: {language: fr}", "notifications: {completionDelay: 10m}", "---\nx: 1", "t3: {cli: /t3}"} {
		if _, err := config(manual+s, nil); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal(s)
		}
	}
	if _, err := config("environment: home\nnotifications: {includeScratch: false}", nil); err == nil {
		t.Fatal("ambiguous root")
	}
	c, err := config(manual+"notifications: {language: en}", map[string]string{"T3PULSE_LANGUAGE": "zh", "T3PULSE_INCLUDE_SCRATCH": "false", "T3PULSE_COMPLETION_DELAY": "3s"})
	if err != nil || c.Notifications.Language != "zh" || c.Notifications.Delay != 3*time.Second || c.Notifications.Scratch {
		t.Fatal("overrides", err)
	}
	t.Setenv("T3PULSE_NTFY_TOKEN", "unsafe\nvalue")
	if _, err := c.Token(); err == nil {
		t.Fatal("bad credential")
	}
}

func TestConfigurationGuide(t *testing.T) {
	guide := string(readBytes(t, "../../docs/configuration.md"))
	typ := reflect.TypeFor[Config]()
	for i := 0; i < typ.NumField(); i++ {
		section := typ.Field(i)
		name, _, _ := strings.Cut(section.Tag.Get("yaml"), ",")
		if section.Type.Kind() != reflect.Struct {
			if !strings.Contains(guide, "`"+name) {
				t.Errorf("missing setting %s", name)
			}
			continue
		}
		for j := 0; j < section.Type.NumField(); j++ {
			field := section.Type.Field(j)
			if field.Name == "LegacyPrefix" {
				continue
			}
			key, _, _ := strings.Cut(field.Tag.Get("yaml"), ",")
			if !strings.Contains(guide, "`"+name+"."+key) {
				t.Errorf("missing setting %s.%s", name, key)
			}
		}
	}
}

func TestExampleConfig(t *testing.T) {
	data := readBytes(t, "../../deploy/config.example.yml")
	c, err := config(string(data), map[string]string{"T3PULSE_T3_BASE_DIR": t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	if c.Version != 2 || c.Ntfy.Anonymous || c.Ntfy.TokenFile == "" || c.Routing.Strategy != "per-project" || c.Routing.Allocation != "prefix" {
		t.Fatal("expected an authenticated per-project installation")
	}
}

func project(id, name string) t3.Project {
	return t3.Project{ID: id, Title: name, WorkspaceRoot: "/fixture/" + id}
}

func TestDirectory(t *testing.T) {
	c, s, dir := setup(t)
	first := project("id", "portal")
	if err := s.Reconcile(c, []t3.Project{first, project("2", "portal"), project("3", "中文"), project("4", strings.Repeat("long_", 100))}); err != nil {
		t.Fatal(err)
	}
	topic := s.Topics[first.ID]
	if len(s.Rows()) != 4 || topic == s.Topics["2"] || !strings.HasPrefix(s.Topics["3"], "t3-project-") || len(s.Topics["4"]) > 64 {
		t.Fatal(s.Rows())
	}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	first.Title = "renamed"
	s, err := ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for _, arch := range []*time.Time{&now, nil} {
		first.ArchivedAt = arch
		if err := s.Reconcile(c, []t3.Project{first}); err != nil {
			t.Fatal(err)
		}
		_, active := s.Active[first.ID]
		if active != (arch == nil) || s.Topics[first.ID] != topic {
			t.Fatal(s.Rows())
		}
	}
	before := maps.Clone(s.Active)
	if err := s.Reconcile(c, []t3.Project{project("new", "portal"), {}}); err == nil || !maps.Equal(before, s.Active) || s.Topics["new"] != "" {
		t.Fatal("partial update")
	}
	if err := s.Reconcile(c, []t3.Project{project("new", "portal")}); err != nil || s.Topics["new"] == topic || s.Topics["id"] != topic {
		t.Fatal("reused assignment", err)
	}
	colliding, err := newTopic("t3", "portal", "id", map[string]bool{topic: true})
	if err != nil || !strings.HasPrefix(colliding, topic) || len(colliding) != len(topic)+1 {
		t.Fatal("collision", err)
	}
}

func TestManagedScratch(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "scratch"), 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(base, alias); err != nil {
		t.Fatal(err)
	}
	c, err := config(fmt.Sprintf("t3: {baseDir: %q, cli: /usr/bin/t3}", alias), nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.Bind(t3.Session{URL: c.T3.URL, Environment: "home"})
	if err != nil {
		t.Fatal(err)
	}
	s, err := ReadState(t.TempDir(), c)
	if err != nil {
		t.Fatal(err)
	}
	real := t3.Project{ID: "real", Title: "No project", WorkspaceRoot: filepath.Join(base, "scratch")}
	other := project("other", "No project")
	for _, enabled := range []bool{false, true} {
		c.Notifications.Scratch = enabled
		if err := s.Reconcile(c, []t3.Project{real, other}); err != nil {
			t.Fatal(err)
		}
		_, found := s.Active["real"]
		if found != enabled || s.Topics["real"] != "t3-scratch" || s.Topics["other"] == "t3-scratch" {
			t.Fatal(s.Rows())
		}
	}
	topics, active := maps.Clone(s.Topics), maps.Clone(s.Active)
	real.ID = "replacement"
	if !errors.Is(s.Reconcile(c, []t3.Project{project("new", "Portal"), real}), ErrScratch) {
		t.Fatal("Scratch identity drift")
	}
	if !maps.Equal(s.Topics, topics) || !maps.Equal(s.Active, active) {
		t.Fatal("Scratch conflict changed topic assignments or active projects")
	}
}

func TestPrivateState(t *testing.T) {
	c, s, dir := setup(t)
	lock, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	if err = s.Save(dir); err != nil {
		t.Fatal(err)
	}
	if other, err := Lock(dir); err == nil {
		other.Close()
		t.Fatal("lost lock on rename")
	}
	file := filepath.Join(dir, "state.json")
	info, err := os.Stat(file)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("mode", err)
	}
	backup, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = ReadState(dir, c); err != nil {
		t.Fatal("concurrent read", err)
	}
	wrong := c
	wrong.Environment = "other"
	if _, err = ReadState(dir, wrong); !errors.Is(err, ErrState) {
		t.Fatal("wrong environment", err)
	}
	for _, bad := range []string{"{", strings.Replace(string(backup), `"Version":1`, `"Version":2`, 1), strings.Replace(string(backup), `"Topics":{}`, `"Topics":{"x":"t3-system"}`, 1)} {
		if err = os.WriteFile(file, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err = ReadState(dir, c); !errors.Is(err, ErrState) {
			t.Fatal("bad state", err)
		}
	}
	if err = os.WriteFile(file, backup, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = ReadState(dir, c); err != nil {
		t.Fatal(err)
	}
	if err = os.Chmod(file, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err = ReadState(dir, c); err == nil {
		t.Fatal("public permissions")
	}
}

func TestLiveDirectory(t *testing.T) {
	if os.Getenv("T3PULSE_TEST_CURSOR") == "" {
		t.Skip("requires disposable T3")
	}
	c, err := liveFixture()
	if err != nil {
		t.Fatal(err)
	}
	session, err := c.T3.Login(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err = c.Bind(session)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := session.Projects(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	s, err := ReadState(t.TempDir(), c)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Reconcile(c, rows); err != nil || s.Scratch == "" || len(s.Rows()) < 2 {
		t.Fatal("managed and ordinary projects", err)
	}
}

func TestUnresolvableRoot(t *testing.T) {
	c, s, _ := setup(t)
	root := t.TempDir()
	c.T3.CLI = "/usr/bin/t3"
	c.T3.BaseDir = root
	c.ScratchRoot = filepath.Join(root, "scratch")
	loop := filepath.Join(root, "cycle")
	if err := os.Symlink(loop, loop); err != nil {
		t.Fatal(err)
	}
	good := t3.Project{ID: "good", Title: "Portal", WorkspaceRoot: root}
	for _, bad := range []string{loop, "relative"} {
		if err := s.Reconcile(c, []t3.Project{good, {ID: "bad", WorkspaceRoot: bad}}); err != nil {
			t.Fatalf("healthy project lost due to sibling: %v", err)
		}
		if s.Skipped != 1 || len(s.Active) != 1 || s.Topics["good"] == "" || s.Topics["bad"] != "" {
			t.Fatal(s.Rows())
		}
	}
}

func liveFixture() (Config, error) {
	return config("{}", map[string]string{"T3PULSE_T3_CLI": os.Getenv("T3PULSE_TEST_CLI"), "T3PULSE_T3_URL": os.Getenv("T3PULSE_TEST_URL"), "T3PULSE_T3_BASE_DIR": os.Getenv("T3PULSE_TEST_BASE")})
}
