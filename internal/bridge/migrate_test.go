package bridge

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"t3pulse/internal/t3"
)

func legacyFiles(t *testing.T) (string, string, *State) {
	t.Helper()
	for _, key := range []string{"T3_URL", "T3_CLI", "T3_BASE_DIR", "NTFY_URL", "NTFY_TOKEN_FILE", "TOPIC_PREFIX", "ENVIRONMENT", "SCRATCH_ROOT", "INCLUDE_SCRATCH", "INCLUDE_SUBAGENTS", "LANGUAGE"} {
		t.Setenv("T3PULSE_"+key, "")
		os.Unsetenv("T3PULSE_" + key)
	}
	c, s, dir := setup(t)
	if err := s.Reconcile(c, []t3.Project{project("alpha", "Portal")}); err != nil {
		t.Fatal(err)
	}
	for _, stream := range t3.Streams {
		s.Cursors[stream] = "position"
	}
	s.Pending["system/offline"] = Delivery{Kind: "offline", Created: now, Due: now, Attempts: 2}
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "config.yml")
	if err := os.WriteFile(path, []byte(manual+"ntfy: {url: 'https://file.example', topicPrefix: t3}\nnotifications: {includeSubagents: true}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	return path, dir, s
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func approve(Config, []string) bool { return true }

func TestMigrateLegacy(t *testing.T) {
	path, dir, before := legacyFiles(t)
	original := map[string][]byte{path: readBytes(t, path), StatePath(dir): readBytes(t, StatePath(dir))}
	t.Setenv("T3PULSE_NTFY_URL", "https://confirmed.example")
	t.Setenv("T3PULSE_NTFY_TOKEN", "private-token")
	t.Setenv("T3PULSE_LANGUAGE", "zh")
	t.Setenv("T3PULSE_INCLUDE_SCRATCH", "false")
	if err := Migrate(path, dir, func(c Config, overrides []string) bool {
		if c.Ntfy.URL != "https://confirmed.example" || c.Notifications.Scratch || !slices.Contains(overrides, "T3PULSE_NTFY_TOKEN") || !slices.Contains(overrides, "T3PULSE_LANGUAGE") {
			t.Fatal("incomplete preview")
		}
		return false
	}); err == nil {
		t.Fatal("accepted cancellation")
	}
	for name, data := range original {
		if !bytes.Equal(readBytes(t, name), data) {
			t.Fatal("cancel changed input")
		}
		if _, err := os.Stat(name + ".v1.bak"); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("unexpected backup")
		}
	}
	if err := Migrate(path, dir, approve); err != nil {
		t.Fatal(err)
	}
	for name, data := range original {
		if !bytes.Equal(readBytes(t, name+".v1.bak"), data) {
			t.Fatal("backup differed")
		}
		for _, file := range []string{name, name + ".v1.bak"} {
			if st, err := os.Stat(file); err != nil || st.Mode().Perm() != 0600 {
				t.Fatal("unsafe permissions", file)
			}
		}
	}
	c, err := ReadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	s, err := ReadState(dir, c)
	if err != nil {
		t.Fatal(err)
	}
	if s.Strategy != "per-project" || s.Allocation != "prefix" || !strings.HasPrefix(s.SingleTopic, "t3-") || !randomTopicPattern.MatchString(s.SingleTopic[3:]) {
		t.Fatal("wrong routing")
	}
	before.Version, before.Origin, before.Strategy, before.Allocation, before.SingleTopic = 2, "https://confirmed.example", "per-project", "prefix", s.SingleTopic
	if !reflect.DeepEqual(before, s) {
		t.Fatal("changed saved subscriptions or queue")
	}
	if err = s.Reconcile(c, []t3.Project{project("alpha", "Renamed")}); err != nil || s.Topics["alpha"] != before.Topics["alpha"] {
		t.Fatal("lost topic on rename")
	}
	for _, k := range []string{"NTFY_TOKEN", "NTFY_TOKEN_FILE", "NTFY_URL", "LANGUAGE", "INCLUDE_SCRATCH"} {
		os.Unsetenv("T3PULSE_" + k)
	}
	c, err = ReadConfig(path)
	n := c.Notifications
	if err != nil || c.Ntfy.URL != "https://file.example" || c.Ntfy.TokenFile != "" || !c.Routing.Directory || n.Language != "en" || n.Preference != "all" || n.Content != "detailed" || !n.Scratch || !n.Subagents || bytes.Contains(readBytes(t, path), []byte("private-token")) {
		t.Fatal("wrong file defaults or persisted shell overrides", err)
	}
	if _, err = ReadState(dir, c); err == nil {
		t.Fatal("accepted unconfirmed origin")
	}
	if _, err = NewPublisher(c); err == nil {
		t.Fatal("authenticated setup lost token requirement")
	}
}

func TestMigrationPreflight(t *testing.T) {
	for _, name := range []string{"existing config backup", "existing state backup", "0755", "missing state", "malformed state", "malformed config", "v2 keys", "hosted", "symlink", "lock", "environment drift"} {
		t.Run(name, func(t *testing.T) {
			path, dir, _ := legacyFiles(t)
			sp := StatePath(dir)
			switch name {
			case "existing config backup":
				mustWrite(t, path+".v1.bak", []byte("keep"))
			case "existing state backup":
				mustWrite(t, sp+".v1.bak", []byte("keep"))
			case "0755":
				if err := os.Chmod(dir, 0755); err != nil {
					t.Fatal(err)
				}
			case "missing state":
				if err := os.Rename(sp, sp+".save"); err != nil {
					t.Fatal(err)
				}
			case "malformed state":
				mustWrite(t, sp, []byte("{"))
			case "malformed config":
				mustWrite(t, path, []byte("bad: 1"))
			case "v2 keys":
				mustWrite(t, path, []byte(manual+"notifications: {content: minimal}\n"))
			case "hosted":
				t.Setenv("T3PULSE_NTFY_URL", "https://NTFY.SH.:443")
			case "symlink":
				if err := os.Rename(path, path+".saved"); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(path+".saved", path); err != nil {
					t.Fatal(err)
				}
			case "lock":
				lock, err := Lock(dir)
				if err != nil {
					t.Fatal(err)
				}
				defer lock.Close()
			case "environment drift":
				t.Setenv("T3PULSE_ENVIRONMENT", "another")
			}
			readAll := func() map[string]string {
				result := map[string]string{}
				for _, p := range []string{path, sp, path + ".v1.bak", sp + ".v1.bak"} {
					if b, err := os.ReadFile(p); err == nil {
						result[p] = string(b)
					}
				}
				return result
			}
			before := readAll()
			if err := Migrate(path, dir, func(Config, []string) bool { t.Fatal("unsafe preview"); return true }); err == nil || !reflect.DeepEqual(before, readAll()) {
				t.Fatal("unsafe migration", err)
			}
		})
	}
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

func TestInterruptedMigration(t *testing.T) {
	path, dir, _ := legacyFiles(t)
	if err := Migrate(path, dir, approve); err != nil {
		t.Fatal(err)
	}
	// Recreate the durable boundary between the state and config renames.
	mustWrite(t, path, readBytes(t, path+".v1.bak"))
	if _, err := ReadConfig(path); err == nil {
		t.Fatal("accepted mixed state")
	}
	if err := Migrate(path, dir, approve); !errors.Is(err, errBackups) {
		t.Fatal(err)
	}
	for _, p := range []string{path, StatePath(dir)} {
		mustWrite(t, p, readBytes(t, p+".v1.bak"))
		if err := os.Rename(p+".v1.bak", p+".archive"); err != nil {
			t.Fatal(err)
		}
	}
	if err := Migrate(path, dir, approve); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadConfig(path); err != nil {
		t.Fatal(err)
	}
}

func TestCredentialSelection(t *testing.T) {
	path, dir, _ := legacyFiles(t)
	token := filepath.Join(dir, "publisher.token")
	mustWrite(t, token, []byte("selected"))
	for _, tc := range []struct{ file, token, override string }{
		{token, "foreign", "-"}, {token, "", "-"}, {token, "-", ""}, {token, "-", "/other"}, {"", "foreign", "/other"},
	} {
		t.Run("conflict", func(t *testing.T) {
			mustWrite(t, path, []byte(manual+"ntfy: {tokenFile: '"+tc.file+"'}\n"))
			if tc.token != "-" {
				t.Setenv("T3PULSE_NTFY_TOKEN", tc.token)
			}
			if tc.override != "-" {
				t.Setenv("T3PULSE_NTFY_TOKEN_FILE", tc.override)
			}
			if err := Migrate(path, dir, func(Config, []string) bool { t.Fatal("previewed mixed credentials"); return true }); err == nil || !strings.Contains(err.Error(), "T3PULSE_NTFY") || strings.Contains(err.Error(), "foreign") {
				t.Fatal(err)
			}
		})
	}
	mustWrite(t, path, []byte(manual+"ntfy: {tokenFile: '"+token+"'}\n"))
	if err := Migrate(path, dir, approve); err != nil {
		t.Fatal(err)
	}
	c, err := ReadConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if value, err := c.Token(); err != nil || value != "selected" {
		t.Fatal("wrong credential", err)
	}
}
