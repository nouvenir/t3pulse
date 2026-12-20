package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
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
		if (err == nil) != (failure == "") || diag.Len() != 0 || json.Unmarshal(out.Bytes(), &got) != nil {
			t.Fatalf("unexpected diagnostic result for %q", failure)
		}
		fields := strings.Fields("config failure ntfy phone publish routing sessionExpires t3 version")
		if !slices.Equal(slices.Sorted(maps.Keys(got)), fields) || got["version"] != float64(1) || got["failure"] != failure {
			t.Fatalf("unexpected diagnostic schema or failure category for %q", failure)
		}
		if got["publish"] != "unchecked" || got["phone"] != "unverified" {
			t.Fatal("doctor claimed delivery")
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
	_, subscription, ok := strings.Cut(command(t, true, "projects"), "\n")
	topic = strings.TrimSpace(subscription)
	if !ok || topic == "" || topic == i.origin {
		t.Fatal("missing subscription")
	}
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
