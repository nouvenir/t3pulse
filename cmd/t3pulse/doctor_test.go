package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"t3pulse/internal/bridge"
)

func TestDoctorJSON(t *testing.T) {
	i := localInstall(t)
	var topic string
	check := func(failure string) map[string]any {
		t.Helper()
		var out, diag bytes.Buffer
		err := run(t.Context(), []string{"doctor", "--json"}, &out, &diag)
		var got map[string]any
		if (err == nil) != (failure == "") || diag.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil || got["version"] != float64(1) || got["failure"] != failure || got["publish"] != "unchecked" || got["phone"] != "unverified" {
			t.Fatalf("%s: %s %v", failure, out.String(), err)
		}
		for _, v := range []string{i.origin, i.dir, i.path, "session-secret", "wrong-token", topic} {
			if v != "" && strings.Contains(out.String(), v) {
				t.Fatal("disclosure")
			}
		}
		if len(i.published) != 0 {
			t.Fatal("published")
		}
		return got
	}
	check("config")
	command(t, true, "init", "--ntfy-url", i.origin, "--non-interactive")
	topic = strings.Fields(command(t, true, "projects"))[4]
	got := check("")
	if got["t3"] != "ok" || got["ntfy"] != "ok" || got["routing"] != "current" || got["sessionExpires"] == nil || got["sessionExpires"] == "" {
		t.Fatal(got)
	}
	t.Run("conflict", func(t *testing.T) { t.Setenv("T3PULSE_NTFY_TOKEN", "wrong-token"); check("config") })
	b, _ := os.ReadFile(i.path)
	writeFixture(t, i.path, strings.Replace(string(b), "strategy: single", "strategy: per-project", 1))
	if check("")["routing"] != "pending" {
		t.Fatal("missing restart")
	}
	writeFixture(t, bridge.StatePath(i.dir), "{}")
	check("state")
}

func TestDoctorOffline(t *testing.T) {
	for _, kind := range []string{"t3", "ntfy"} {
		t.Run(kind, func(t *testing.T) {
			i := localInstall(t)
			srv := httptest.NewServer(http.NotFoundHandler())
			srv.Close()
			command(t, true, "init", "--ntfy-url", srv.URL, "--non-interactive")
			if kind == "t3" {
				i.offline.Store(true)
			}
			var b bytes.Buffer
			err := run(t.Context(), []string{"doctor", "--json"}, &b, &b)
			var v map[string]any
			if err == nil || json.Unmarshal(b.Bytes(), &v) != nil || v["failure"] != kind {
				t.Fatal(err, b.String())
			}
		})
	}
}
