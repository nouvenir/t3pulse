package t3

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"t3pulse/internal/private"
)

const Scope = "orchestration:read"
const RenewWindow = 72 * time.Hour

var ErrLocal = errors.New("cannot verify local T3 instance or pairing")

type Config struct {
	URL     string `yaml:"url"`
	CLI     string `yaml:"cli"`
	BaseDir string `yaml:"baseDir"`
}

type Session struct {
	URL, Token, Scope, Environment string
	Expires                        time.Time
}

func (c Config) Validate() error {
	if _, err := Origin(c.URL, "/mcp"); err != nil {
		return err
	}
	if c.CLI == "" && c.BaseDir == "" {
		return nil
	}
	u, _ := url.Parse(c.URL)
	if !filepath.IsAbs(c.CLI) || !filepath.IsAbs(c.BaseDir) || u.Hostname() != "127.0.0.1" || u.Port() == "" {
		return ErrLocal
	}
	return nil
}

func Discover(cli, base string) (Config, error) {
	b, err := os.ReadFile(filepath.Join(base, "userdata", "server-runtime.json"))
	var rt struct{ Origin string }
	if err != nil || json.Unmarshal(b, &rt) != nil {
		return Config{}, ErrLocal
	}
	c := Config{CLI: cli, BaseDir: base, URL: rt.Origin + "/mcp"}
	if c.Validate() != nil {
		return Config{}, ErrLocal
	}
	return c, nil
}

func (c Config) LocalID() (string, error) {
	local, err := Discover(c.CLI, c.BaseDir)
	if err != nil || local.URL != c.URL {
		return "", ErrLocal
	}
	b, err := os.ReadFile(filepath.Join(c.BaseDir, "userdata", "environment-id"))
	id := strings.TrimSpace(string(b))
	if err != nil || !ValidID(id) {
		return "", ErrLocal
	}
	return id, nil
}

func Load(path string, c Config) (Session, error) {
	b, err := private.Read(path)
	if err != nil {
		return Session{}, err
	}
	var s Session
	if json.Unmarshal(b, &s) != nil || s.URL != c.URL || s.Scope != Scope || !validToken(s.Token) || s.Expires.IsZero() || c.Validate() != nil || c.CLI != "" && !ValidID(s.Environment) {
		return Session{}, ErrAuth
	}
	return s, nil
}

func (s Session) Save(path string) error {
	b, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return private.Write(path, b)
}

func (c Config) cliEnv(path string) []string {
	return []string{"HOME=" + os.Getenv("HOME"), "PATH=" + path, "T3CODE_HOME=" + c.BaseDir, "DO_NOT_TRACK=1", "T3CODE_TELEMETRY_ENABLED=false"}
}

func (c Config) CheckRuntime(ctx context.Context, path string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.CLI, "--version")
	cmd.WaitDelay = time.Second
	cmd.Env = c.cliEnv(path)
	if cmd.Run() != nil {
		return errors.New("T3 CLI runtime unavailable. Put it beside the CLI or use a wrapper with absolute paths")
	}
	return nil
}

func (c Config) pair(ctx context.Context, env string) (string, error) {
	if id, err := c.LocalID(); err != nil || id != env {
		return "", ErrLocal
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, c.CLI, "auth", "pairing", "create", "--scope", Scope, "--json", "--base-dir", c.BaseDir)
	cmd.WaitDelay = time.Second
	cmd.Env = c.cliEnv(os.Getenv("PATH"))
	b, err := cmd.Output()
	if err != nil {
		return "", ErrLocal
	}
	if i := bytes.LastIndex(b, []byte("\n{")); i >= 0 {
		b = b[i+1:]
	}
	var pair struct {
		Credential string
		Scopes     []string
	}
	if json.Unmarshal(b, &pair) != nil || len(pair.Scopes) != 1 || pair.Scopes[0] != Scope || !validToken(pair.Credential) {
		return "", ErrLocal
	}
	return pair.Credential, nil
}

func random() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

type OpenURL func(string) error

func (c Config) Login(ctx context.Context, open OpenURL) (Session, error) {
	if err := c.Validate(); err != nil {
		return Session{}, err
	}
	var env string
	if c.CLI != "" {
		var err error
		env, err = c.LocalID()
		if err != nil {
			return Session{}, err
		}
	}
	return c.exchange(ctx, env, open)
}

func (c Config) Renew(ctx context.Context, s Session) (Session, error) {
	if c.Validate() != nil || c.CLI == "" || s.URL != c.URL || s.Scope != Scope || !ValidID(s.Environment) || time.Until(s.Expires) > RenewWindow {
		return Session{}, ErrAuth
	}
	if err := s.Check(ctx); err != nil {
		return Session{}, err
	}
	ctx, cancel := context.WithDeadline(ctx, s.Expires)
	defer cancel()
	next, err := c.exchange(ctx, s.Environment, nil)
	if err != nil {
		return Session{}, err
	}
	// Revocation may have raced with the local CLI.
	if err = s.Check(ctx); err != nil {
		return Session{}, err
	}
	return next, nil
}

func (c Config) exchange(ctx context.Context, env string, open OpenURL) (Session, error) {
	origin, _ := Origin(c.URL, "/mcp")
	h := http.Header{"Origin": {origin}}
	listen, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return Session{}, ErrLocal
	}
	defer listen.Close()
	redirect := "http://" + listen.Addr().String() + "/callback"
	var reg struct {
		ID string `json:"client_id"`
	}
	if err = request(ctx, origin+"/oauth/mcp/register", map[string]any{"client_name": "t3pulse", "redirect_uris": []string{redirect}, "token_endpoint_auth_method": "none"}, h, &reg); err != nil {
		return Session{}, err
	}
	if !validToken(reg.ID) {
		return Session{}, ErrResponse
	}
	state, verifier := random(), random()
	hash := sha256.Sum256([]byte(verifier))
	params := map[string]string{"response_type": "code", "client_id": reg.ID, "redirect_uri": redirect, "resource": c.URL, "state": state, "code_challenge": base64.RawURLEncoding.EncodeToString(hash[:]), "code_challenge_method": "S256"}
	var code string
	if c.CLI != "" {
		pair, e := c.pair(ctx, env)
		if e != nil {
			return Session{}, e
		}
		var response struct{ RedirectTo string }
		body := map[string]any{"authorization": params, "decision": map[string]string{"_tag": "pairing-code", "code": pair, "access": "read-only"}}
		if err = request(ctx, origin+"/oauth/mcp/decision", body, h, &response); err != nil {
			return Session{}, err
		}
		code = callback(response.RedirectTo, redirect, origin, state)
	} else {
		if open == nil {
			return Session{}, ErrAuth
		}
		code = browser(ctx, listen, open, origin+"/oauth/mcp/authorize?"+values(params).Encode(), redirect, origin, state)
	}
	if !validToken(code) {
		return Session{}, ErrAuth
	}
	var result struct {
		Token   string `json:"access_token"`
		Seconds int64  `json:"expires_in"`
		Scope   string
	}
	form := url.Values{"grant_type": {"authorization_code"}, "code": {code}, "client_id": {reg.ID}, "code_verifier": {verifier}, "redirect_uri": {redirect}, "resource": {c.URL}}
	issued := time.Now()
	if err = request(ctx, origin+"/oauth/mcp/token", form, h, &result); err != nil {
		return Session{}, err
	}
	if result.Scope != Scope || result.Seconds <= 0 || result.Seconds > 365*86400 || !validToken(result.Token) {
		return Session{}, ErrAuth
	}
	s := Session{c.URL, result.Token, Scope, env, issued.Add(time.Duration(result.Seconds) * time.Second)}
	return s, s.Check(ctx)
}

func callback(raw, redirect, origin, state string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Fragment != "" || !strings.HasPrefix(raw, redirect+"?") {
		return ""
	}
	q := u.Query()
	if q.Get("state") != state || q.Get("iss") != origin || q.Has("error") || len(q["code"]) != 1 {
		return ""
	}
	return q.Get("code")
}

func browser(ctx context.Context, l net.Listener, open OpenURL, auth, redirect, origin, state string) string {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	result := make(chan string, 1)
	srv := &http.Server{ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		code := callback("http://"+r.Host+r.URL.RequestURI(), redirect, origin, state)
		if r.Method != "GET" || code == "" {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(204)
		select {
		case result <- code:
		default:
		}
	})}
	go srv.Serve(l)
	defer srv.Close()
	if open(auth) != nil {
		return ""
	}
	select {
	case code := <-result:
		return code
	case <-ctx.Done():
		return ""
	}
}
