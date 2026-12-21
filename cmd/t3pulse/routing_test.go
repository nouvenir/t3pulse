package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

func TestExplicitPublisherCredential(t *testing.T) {
	i := localInstall(t)
	var count atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		if r.Header.Get("Authorization") != "Bearer selected" {
			t.Error("foreign credential")
		}
		if r.Method == "GET" {
			fmt.Fprint(w, `{"healthy":true}`)
			return
		}
		var b struct{ Topic string }
		if json.NewDecoder(r.Body).Decode(&b) != nil || b.Topic != "Team_A" {
			t.Error("wrong route")
		}
		fmt.Fprint(w, `{"id":"ok","topic":"Team_A"}`)
	}))
	defer server.Close()
	file := filepath.Join(filepath.Dir(i.path), "ntfy.token")
	writeFixture(t, file, "selected")
	args := []string{"init", "--non-interactive", "--allocation", "reserved", "--topic", "Team_A", "--ntfy-url", server.URL}
	command(t, false, args...)
	args = append(args, "--token-file", file)
	for _, installed := range []bool{false, true} {
		before := i.requests.Load()
		for key, value := range map[string]string{"T3PULSE_NTFY_TOKEN": "foreign", "T3PULSE_NTFY_TOKEN_FILE": "/foreign"} {
			t.Run(key, func(t *testing.T) {
				t.Setenv(key, value)
				checks := [][]string{args}
				if installed {
					checks = [][]string{{"serve"}, {"test"}, {"doctor"}}
				}
				for _, cmd := range checks {
					out := command(t, false, cmd...)
					if !strings.Contains(out, key) || strings.Contains(out, "foreign") {
						t.Fatal(out)
					}
				}
			})
		}
		if count.Load() != 0 || i.requests.Load() != before {
			t.Fatal("request with conflicting credential")
		}
		if !installed && strings.Contains(command(t, true, args...), "Team_A") {
			t.Fatal("printed topic")
		}
	}
	command(t, true, "doctor")
	command(t, true, "test")
	if count.Load() != 2 {
		t.Fatal("unexpected request count")
	}
}

func TestRoutingCLI(t *testing.T) {
	i := localInstall(t)
	args := []string{"init", "--non-interactive", "--ntfy-url", i.origin, "--strategy", "per-project", "--content", "detailed", "--preference", "action-required"}
	command(t, false, args...)
	if i.requests.Load() != 0 {
		t.Fatal("authorized before consent")
	}
	command(t, true, append(args, "--allow-public-details")...)
	c, err := bridge.ReadConfig(i.path)
	if err != nil || c.Notifications.Preference != "action-required" || !c.Notifications.AllowPublicDetails {
		t.Fatal(err)
	}
	if !strings.Contains(command(t, true, "projects"), "No saved projects") {
		t.Fatal("missing discovery instructions")
	}
	c.Routing.Strategy = "single"
	b, err := c.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(i.path, b, 0600); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"projects", "test"} {
		if !strings.Contains(command(t, false, cmd), "restart") {
			t.Fatal("missing activation guidance")
		}
	}
	session, err := t3.Load(bridge.SessionPath(i.dir), c.T3)
	if err != nil {
		t.Fatal(err)
	}
	session.Expires = time.Now().Add(-time.Hour)
	if err = session.Save(bridge.SessionPath(i.dir)); err != nil {
		t.Fatal(err)
	}
	command(t, true, "login")
	command(t, true, "doctor")
}

func TestDirectoryCLI(t *testing.T) {
	for _, origin := range []string{"", "https://notify.example:8443"} {
		t.Run(origin, func(t *testing.T) {
			i := localInstall(t)
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer fixture" {
					t.Error("publish credential")
				}
				if r.Method == "GET" {
					fmt.Fprint(w, `{"healthy":true}`)
					return
				}
				var m struct{ Topic string }
				if json.NewDecoder(r.Body).Decode(&m) != nil || m.Topic != "t3-projects-android" {
					t.Error("wrong topic")
				}
				fmt.Fprint(w, `{"id":"ack","topic":"t3-projects-android"}`)
			}))
			defer srv.Close()
			file := filepath.Join(filepath.Dir(i.path), "ntfy.token")
			writeFixture(t, file, "fixture")
			args := []string{"init", "--non-interactive", "--ntfy-url", srv.URL, "--token-file", file, "--strategy", "per-project", "--allocation", "prefix", "--directory"}
			if origin != "" {
				args = append(args, "--subscription-url", origin)
			}
			init := command(t, true, args...)
			doctor := command(t, true, "doctor")
			topics := command(t, true, "projects")
			if !strings.Contains(doctor, srv.URL) || strings.Contains(topics, "t3-projects-android") != (origin != "") || !strings.Contains(topics, "t3-projects ") {
				t.Fatal(doctor, topics)
			}
			if origin == "" {
				if !strings.Contains(init, "ntfy.subscriptionUrl") || !strings.Contains(doctor, "Android directory disabled") {
					t.Fatal(init, doctor)
				}
			} else if !strings.Contains(doctor, origin+" (explicit)") || !strings.Contains(doctor, "Android directory enabled") {
				t.Fatal(doctor)
			}
			if raw := command(t, true, "doctor", "--json"); strings.Contains(raw, "https://") || strings.Contains(raw, srv.URL) {
				t.Fatal("diagnostics disclosure")
			}
			command(t, origin != "", "test", "t3-projects-android")
		})
	}
}
