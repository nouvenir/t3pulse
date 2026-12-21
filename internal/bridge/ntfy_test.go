package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

func TestFormat(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		for _, kind := range strings.Fields("approval question input completed failed expiry offline recovered gap auth binding skipped test") {
			n := Notice{Topic: "t3-portal-aaa1", Kind: kind, Project: "Portal\n\x1b[5m", Provider: "codex", Title: "修复\r\n登录\u202e", Environment: "home", Thread: "mcp:abc"}
			m, err := format(n, lang)
			if err != nil {
				t.Fatal(kind, err)
			}
			if m.Body == "" || m.Title == "" || strings.ContainsAny(m.Body+m.Title, "\x1b\r\n\u202e") {
				t.Fatal(kind, m)
			}
			if kind == "approval" && (m.Click != "t3code://threads/home/mcp%3Aabc" || !strings.Contains(m.Body, "修复 登录")) {
				t.Fatal(m)
			}
		}
	}
	if _, err := format(Notice{Kind: "unrecognized", Topic: "t3-system"}, "en"); err == nil {
		t.Fatal("unknown kind")
	}
	n := Notice{Topic: "t3-portal-1111", Kind: "question", Thread: "../../other", Environment: "server", Project: strings.Repeat("界", 400), Title: strings.Repeat("&", 1000), Provider: strings.Repeat("x", 1024)}
	ms, err := format(n, "en")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := json.Marshal(ms)
	if ms.Click != "" || len(ms.Title) > 512 || !utf8.ValidString(ms.Title) || len(b) > 8192 {
		t.Fatal("budget or URL")
	}
}

func TestThreadPayloadFields(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		for _, kind := range strings.Fields("approval question input completed failed") {
			n := Notice{Topic: "demo", Kind: kind, Project: "Portal", Provider: "codex", Title: "Fix login", Environment: "home", Thread: "one"}
			for _, minimal := range []bool{false, true} {
				n.Minimal = minimal
				ms, err := format(n, lang)
				if err != nil {
					t.Fatal(kind, err)
				}
				want := map[string]string{"topic": "demo", "title": "t3pulse", "message": label(kind, lang)}
				if !minimal {
					want["title"] = "Portal · Codex"
					want["message"] += " · Fix login"
					want["click"] = "t3code://threads/home/one"
				}
				data, err := json.Marshal(ms)
				var got map[string]string
				if err != nil || json.Unmarshal(data, &got) != nil || !maps.Equal(got, want) {
					t.Errorf("unexpected %s payload for %s, minimal=%t", kind, lang, minimal)
				}
			}
		}
	}
}

func TestDirectoryPayload(t *testing.T) {
	for _, lang := range []string{"en", "zh"} {
		for _, row := range []Row{
			{Topic: "t3-scratch", Shared: true},
			{Topic: "t3-t3pulse-f44a", Name: "t3pulse"},
			{Topic: "t3-portal-1111", Name: "设计 & C++ / #1?\n=✓"},
			{Topic: "t3-long-1111", Name: strings.Repeat("中文<>&", 100)},
		} {
			n := Notice{Kind: "directory", Topic: "t3-projects", Row: row, Minimal: true}
			plain, err := format(n, lang)
			if err != nil || plain.Title != row.Label(lang) || plain.Body != row.Topic || plain.Priority != 1 || plain.Click != "" || plain.Actions != nil {
				t.Fatal(plain, err)
			}
			n.Topic += "-android"
			n.SubscriptionURL = "https://notify.example:8443"
			m, err := format(n, lang)
			if err != nil || m.Topic != n.Topic || m.Body != plain.Body || m.Title != plain.Title || m.Click != "" || m.Priority != 1 || len(m.Actions) != 1 {
				t.Fatal(m, err)
			}
			a := m.Actions[0]
			u, err := url.Parse(a.URL)
			if err != nil || u.Scheme != "ntfy" || u.Host != "notify.example:8443" || u.Path != "/"+row.Topic || u.Query().Get("display") != m.Title || len(u.Query()) != 1 || a.Action != "view" || a.Label != map[string]string{"en": "Subscribe", "zh": "订阅"}[lang] {
				t.Fatal(a, err)
			}
			if data, err := json.Marshal(m); err != nil || len(data) > 8192 || !utf8.ValidString(m.Title) || len(m.Title) > 180 {
				t.Fatal("payload budget")
			}
		}
	}
}

func TestPublisher(t *testing.T) {
	for _, code := range []int{200, 201, 301, 400, 401, 403, 404, 408, 413, 429, 500, 503} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Error("redirect followed") }))
			defer target.Close()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Authorization") != "Bearer private" || r.URL.Path != "/" || r.Method != "POST" {
					t.Error("request")
				}
				var payload map[string]any
				if json.NewDecoder(r.Body).Decode(&payload) != nil || len(payload) != 3 || payload["topic"] != "t3-test" {
					t.Error("fields")
				}
				w.Header().Set("Location", target.URL)
				w.Header().Set("Retry-After", "60")
				w.WriteHeader(code)
				fmt.Fprint(w, `{"id":"saved","topic":"t3-test"}`)
			}))
			defer srv.Close()
			c, _, _ := setup(t)
			c.Ntfy.URL = srv.URL
			t.Setenv("T3PULSE_NTFY_TOKEN", "private")
			p, err := NewPublisher(c)
			if err != nil {
				t.Fatal(err)
			}
			out := p.Publish(t.Context(), Notice{Kind: "test", Topic: "t3-test"})
			rejected := code == 400 || code == 413
			if out.Reject != rejected || out.Retry != (!rejected && code >= 300) || out.Retry && out.After != time.Minute {
				t.Fatal(out)
			}
		})
	}
}

func TestNtfyResponseBounds(t *testing.T) {
	for _, tc := range []struct {
		name, suffix string
		padding      bool
		valid        bool
	}{
		{"newline", "\n", false, true},
		{"second object", "{}", false, false},
		{"junk", "x", false, false},
		{"exact limit", "", true, true},
		{"over limit", " ", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, limit := `{"id":"saved","topic":"demo"}`, 16<<10
				if r.Method == http.MethodGet {
					body, limit = `{"healthy":true}`, 4096
				}
				if tc.padding {
					body += strings.Repeat(" ", limit-len(body))
				}
				w.Header().Set("Retry-After", "30")
				fmt.Fprint(w, body+tc.suffix)
			}))
			defer srv.Close()
			p := Publisher{origin: srv.URL, client: srv.Client()}
			if err := p.Health(t.Context()); (err == nil) != tc.valid {
				t.Errorf("health error = %v", err)
			}
			want := Outcome{}
			if !tc.valid {
				want = Outcome{Retry: true, After: 30 * time.Second}
			}
			if got := p.Publish(t.Context(), Notice{Kind: "test", Topic: "demo"}); got != want {
				t.Errorf("publish = %+v, want %+v", got, want)
			}
		})
	}
}

func TestBadAcknowledgement(t *testing.T) {
	for _, body := range []string{`<html>`, `{"topic":"t3-test"}`, `{"id":"msg","topic":"other"}`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, body) }))
		p := Publisher{origin: srv.URL, client: srv.Client()}
		n := Notice{Kind: "test", Topic: "t3-test"}
		if !p.Publish(t.Context(), n).Retry {
			t.Fatal(body)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if !p.Publish(ctx, n).Retry {
			t.Fatal("cancellation")
		}
		srv.Close()
	}
	if retryAfter("9999999999999") != 10*time.Minute || retryAfter(time.Now().Add(time.Minute).UTC().Format(http.TimeFormat)) < 55*time.Second {
		t.Fatal("Retry-After")
	}
}

func TestLocalCache(t *testing.T) {
	dir := os.Getenv("T3PULSE_TEST_NTFY")
	if dir == "" {
		t.Skip("requires isolated ntfy on loopback")
	}
	c, err := ReadConfig(filepath.Join(dir, "live.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Ntfy.URL != "http://127.0.0.1:46439" {
		t.Fatal("isolated fixture required")
	}
	c.Notifications.Language = "zh"
	pub, err := NewPublisher(c)
	if err != nil {
		t.Fatal(err)
	}
	if err = pub.Health(t.Context()); err != nil {
		t.Fatal(err)
	}
	n := Notice{Kind: "directory", Row: Row{Topic: "t3-scratch", Shared: true}}
	n.Topic = fmt.Sprintf("t3-dir-%d", time.Now().UnixNano())
	if got := pub.Publish(t.Context(), n); got != (Outcome{}) {
		t.Fatal(got)
	}
	b, err := os.ReadFile(filepath.Join(dir, "phone.token"))
	if err != nil {
		t.Fatal(err)
	}
	reader := *pub
	reader.token = strings.TrimSpace(string(b))
	r, err := reader.request(t.Context(), "GET", "/"+n.Topic+"/json?poll=1&since=all", nil)
	if err != nil {
		t.Fatal("read failed")
	}
	defer r.Body.Close()
	decoder := json.NewDecoder(r.Body)
	want, err := format(n, "zh")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		message
		Attachment any
	}
	if decoder.Decode(&got) != nil || got.Attachment != nil || !reflect.DeepEqual(got.message, want) {
		t.Fatal("cache mismatch")
	}
	if decoder.More() {
		t.Fatal("unexpected extra part")
	}
	t.Log(n.Topic)
}

const singleConfig = manual + `version: 2
routing: {strategy: single, allocation: random}
ntfy: {anonymous: true, url: https://ntfy.sh}
`

func TestAnonymousPublisher(t *testing.T) {
	t.Setenv("T3PULSE_NTFY_TOKEN", "")
	c, err := config(singleConfig, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []string{"", "old-secret"} {
		t.Setenv("T3PULSE_NTFY_TOKEN", value)
		if _, err = NewPublisher(c); err == nil {
			t.Fatal("accepted ambient token")
		}
	}
	os.Unsetenv("T3PULSE_NTFY_TOKEN")
	c.Ntfy.TokenFile = "/does-not-exist"
	if _, err = NewPublisher(c); err == nil {
		t.Fatal("accepted token file")
	}
	c.Ntfy.TokenFile = ""
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.Header.Values("Authorization")) != 0 {
			t.Error("unexpected auth header")
		}
		if r.Method == "GET" {
			fmt.Fprint(w, `{"healthy":true}`)
			return
		}
		var msg message
		if json.NewDecoder(r.Body).Decode(&msg) != nil || !reflect.DeepEqual(msg, message{Topic: "abc", Title: "t3pulse", Body: "Question"}) {
			t.Error("not minimal", msg)
		}
		fmt.Fprint(w, `{"id":"1","topic":"abc"}`)
	}))
	defer server.Close()
	c.Ntfy.URL = server.URL
	p, err := NewPublisher(c)
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Health(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := p.Publish(t.Context(), Notice{Topic: "abc", Kind: "question", Project: "private", Provider: "codex", Title: "secret", Thread: "one", Environment: "home"}); got != (Outcome{}) {
		t.Fatal(got)
	}
}
