package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

func TestLegacyRefusal(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "data")
	config := filepath.Join(base, "config.yml")
	t.Setenv("T3PULSE_CONFIG", config)
	t.Setenv("T3PULSE_DATA_DIR", dir)
	t.Setenv("T3PULSE_NTFY_TOKEN", "test-secret")
	const legacy = "environment: home\nscratchRoot: /t3/scratch\n"
	if err := os.WriteFile(config, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}
	s := t3.Session{URL: "http://127.0.0.1:3773/mcp", Scope: t3.Scope, Token: "test-secret", Expires: time.Now().Add(time.Hour)}
	if err := s.Save(bridge.SessionPath(dir)); err != nil {
		t.Fatal(err)
	}
	lock, err := bridge.Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer lock.Close()
	for _, tc := range []struct {
		args  string
		want  string
		fails bool
	}{
		{"--help", "doctor", false}, {"projects", "legacy", true}, {"login", "legacy", true}, {"test ../x", "legacy", true}, {"test", "legacy", true}, {"doctor", "legacy", true}, {"serve", "legacy", true},
	} {
		var output bytes.Buffer
		err := run(t.Context(), strings.Fields(tc.args), &output, &output)
		if err != nil {
			output.WriteString(err.Error())
		}
		if (err != nil) != tc.fails || !strings.Contains(output.String(), tc.want) || strings.Contains(output.String(), "test-secret") {
			t.Fatal(tc.args)
		}
	}
	if data, err := os.ReadFile(config); err != nil || string(data) != legacy {
		t.Fatal("legacy configuration changed")
	}
	if _, err := os.Stat(filepath.Join(dir, "state.json")); !os.IsNotExist(err) {
		t.Fatal("unexpected state mutation")
	}
}
