package bridge

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"t3pulse/internal/private"
	"t3pulse/internal/t3"
)

type Config struct {
	T3          t3.Config `yaml:"t3"`
	Environment string    `yaml:"environment"`
	ScratchRoot string    `yaml:"scratchRoot"`
	Ntfy        struct {
		URL       string `yaml:"url"`
		Prefix    string `yaml:"topicPrefix"`
		TokenFile string `yaml:"tokenFile"`
	} `yaml:"ntfy"`
	Notifications struct {
		Language  string        `yaml:"language"`
		Delay     time.Duration `yaml:"completionDelay"`
		Replay    time.Duration `yaml:"maxReplayAge"`
		Subagents bool          `yaml:"includeSubagents"`
		Scratch   bool          `yaml:"includeScratch"`
	} `yaml:"notifications"`
}

var prefixPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,23}$`)
var ErrConfig = errors.New("invalid configuration, check the example and environment overrides")

func ReadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	return parse(b, os.LookupEnv)
}

func parse(b []byte, lookup func(string) (string, bool)) (Config, error) {
	var c Config
	c.T3.URL = "http://127.0.0.1:3773/mcp"
	c.Ntfy.URL = "http://127.0.0.1:8080"
	c.Ntfy.Prefix = "t3"
	n := &c.Notifications
	n.Language, n.Delay, n.Replay, n.Scratch = "en", 10*time.Second, 5*time.Minute, true
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
		return Config{}, ErrConfig
	}
	for name, field := range map[string]any{
		"T3_URL": &c.T3.URL, "T3_CLI": &c.T3.CLI, "T3_BASE_DIR": &c.T3.BaseDir,
		"ENVIRONMENT": &c.Environment, "SCRATCH_ROOT": &c.ScratchRoot,
		"NTFY_URL": &c.Ntfy.URL, "TOPIC_PREFIX": &c.Ntfy.Prefix, "NTFY_TOKEN_FILE": &c.Ntfy.TokenFile,
		"LANGUAGE": &n.Language, "COMPLETION_DELAY": &n.Delay, "MAX_REPLAY_AGE": &n.Replay,
		"INCLUDE_SCRATCH": &n.Scratch, "INCLUDE_SUBAGENTS": &n.Subagents,
	} {
		raw, ok := lookup("T3PULSE_" + name)
		if !ok {
			continue
		}
		var err error
		switch p := field.(type) {
		case *string:
			*p = raw
		case *bool:
			*p, err = strconv.ParseBool(raw)
		case *time.Duration:
			*p, err = time.ParseDuration(raw)
		}
		if err != nil {
			return Config{}, ErrConfig
		}
	}
	if err := c.T3.Validate(); err != nil {
		return Config{}, err
	}
	if _, err := t3.Origin(c.Ntfy.URL, ""); err != nil {
		return Config{}, err
	}
	if !prefixPattern.MatchString(c.Ntfy.Prefix) || c.Ntfy.TokenFile != "" && !filepath.IsAbs(c.Ntfy.TokenFile) {
		return Config{}, ErrConfig
	}
	if n.Language != "en" && n.Language != "zh" || n.Delay < 0 || n.Replay <= n.Delay || n.Replay > 24*time.Hour {
		return Config{}, ErrConfig
	}
	if c.T3.CLI == "" {
		if !t3.ValidID(c.Environment) || !filepath.IsAbs(c.ScratchRoot) {
			return Config{}, errors.New("manual login requires environment and absolute scratchRoot")
		}
		c.ScratchRoot = filepath.Clean(c.ScratchRoot)
	} else {
		if c.ScratchRoot != "" || c.Environment != "" {
			return Config{}, errors.New("local mode derives environment and scratchRoot from T3")
		}
		base, err := filepath.EvalSymlinks(c.T3.BaseDir)
		if err != nil {
			return Config{}, t3.ErrLocal
		}
		c.ScratchRoot = filepath.Join(base, "scratch")
	}
	return c, nil
}

func (c Config) Token() (string, error) {
	token, ok := os.LookupEnv("T3PULSE_NTFY_TOKEN")
	if !ok && c.Ntfy.TokenFile != "" {
		b, err := private.Read(c.Ntfy.TokenFile)
		if err != nil {
			return "", err
		}
		token = strings.TrimSpace(string(b))
	}
	if token == "" || len(token) > 4096 || strings.ContainsAny(token, " \r\n\t") {
		return "", errors.New("set T3PULSE_NTFY_TOKEN or a private ntfy.tokenFile")
	}
	return token, nil
}

func (c Config) Bind(s t3.Session) (Config, error) {
	if c.T3.CLI != "" {
		c.Environment = s.Environment
	}
	if !t3.ValidID(c.Environment) || s.Environment != "" && s.Environment != c.Environment || s.URL != c.T3.URL {
		return Config{}, t3.ErrAuth
	}
	return c, nil
}
