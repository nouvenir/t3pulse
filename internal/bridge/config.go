package bridge

import (
	"bytes"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"t3pulse/internal/private"
	"t3pulse/internal/t3"
)

type Config struct {
	Version int `yaml:"version,omitempty"`
	Routing struct {
		SingleTopic string            `yaml:"singleTopic,omitempty"`
		Assignments map[string]string `yaml:"assignments,omitempty"`
		Strategy    string            `yaml:"strategy"`
		Allocation  string            `yaml:"allocation"`
		Prefix      string            `yaml:"topicPrefix"`
		Directory   bool              `yaml:"directory"`
	} `yaml:"routing"`
	T3          t3.Config `yaml:"t3"`
	Environment string    `yaml:"environment,omitempty"`
	ScratchRoot string    `yaml:"scratchRoot,omitempty"`
	Ntfy        struct {
		URL             string `yaml:"url"`
		SubscriptionURL string `yaml:"subscriptionUrl,omitempty"`
		LegacyPrefix    string `yaml:"topicPrefix,omitempty"`
		Anonymous       bool   `yaml:"anonymous"`
		TokenFile       string `yaml:"tokenFile,omitempty"`
	} `yaml:"ntfy"`
	Notifications struct {
		AllowPublicDetails bool          `yaml:"allowPublicDetails,omitempty"`
		Content            string        `yaml:"content"`
		Preference         string        `yaml:"preference"`
		Language           string        `yaml:"language"`
		Delay              time.Duration `yaml:"completionDelay"`
		Replay             time.Duration `yaml:"maxReplayAge"`
		Subagents          bool          `yaml:"includeSubagents"`
		Scratch            bool          `yaml:"includeScratch"`
	} `yaml:"notifications"`
}

var prefixPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,23}$`)
var ErrConfig = errors.New("invalid configuration, check the example and environment overrides")

func ReadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Config{}, err
	}
	c, err := parse(b, os.LookupEnv)
	if err == nil && c.Version != 2 {
		return Config{}, errors.New("legacy configuration, stop serve and run t3pulse migrate")
	}
	return c, err
}

func defaults(version int) Config {
	c := Config{Version: version}
	c.T3.URL = "http://127.0.0.1:3773/mcp"
	c.Ntfy.URL = "http://127.0.0.1:8080"
	c.Routing.Prefix = "t3"
	n := &c.Notifications
	n.Language, n.Delay, n.Replay, n.Scratch = "en", 10*time.Second, 5*time.Minute, version == 0
	n.Preference = "all"
	n.Content = "minimal"
	return c
}

func InitialConfig(local t3.Config, origin string) Config {
	c := defaults(2)
	c.T3 = local
	c.Ntfy.URL, c.Ntfy.Anonymous = origin, true
	c.Routing.Strategy, c.Routing.Allocation = "single", "random"
	return c
}

func (c Config) Encode() ([]byte, error) {
	if c.T3.CLI != "" {
		c.Environment, c.ScratchRoot = "", ""
	}
	b, err := yaml.Marshal(c)
	if err != nil {
		return nil, ErrConfig
	}
	effective, err := parse(b, os.LookupEnv)
	if err != nil {
		return nil, err
	}
	if effective.T3.CLI != "" {
		effective.ScratchRoot = ""
	}
	if !reflect.DeepEqual(effective, c) {
		return nil, errors.New("configuration conflicts with T3PULSE environment overrides")
	}
	return b, nil
}

func decodeConfig(b []byte) (Config, error) {
	var header struct {
		Version int
		Routing yaml.Node
		Ntfy    struct {
			Anonymous       yaml.Node
			SubscriptionURL yaml.Node `yaml:"subscriptionUrl"`
		}
		Notifications struct{ Content, Preference, AllowPublicDetails yaml.Node }
	}
	if yaml.Unmarshal(b, &header) != nil || header.Version != 0 && header.Version != 2 {
		return Config{}, ErrConfig
	}
	c := defaults(header.Version)
	n := &c.Notifications
	d := yaml.NewDecoder(bytes.NewReader(b))
	d.KnownFields(true)
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
		return Config{}, ErrConfig
	}
	if header.Ntfy.SubscriptionURL.Kind != 0 && c.Ntfy.SubscriptionURL == "" {
		return Config{}, errors.New("omit ntfy.subscriptionUrl or provide the phone HTTPS origin")
	}
	if c.Version == 0 {
		if header.Routing.Kind != 0 || header.Ntfy.Anonymous.Kind != 0 || header.Notifications.Content.Kind != 0 || header.Notifications.Preference.Kind != 0 || header.Notifications.AllowPublicDetails.Kind != 0 {
			return Config{}, ErrConfig
		}
		if c.Ntfy.LegacyPrefix != "" {
			c.Routing.Prefix = c.Ntfy.LegacyPrefix
		}
		c.Routing.Strategy, c.Routing.Allocation, c.Routing.Directory = "per-project", "prefix", true
		n.Content = "detailed"
		c.Ntfy.LegacyPrefix = ""
	} else if c.Ntfy.LegacyPrefix != "" {
		return Config{}, ErrConfig
	}
	if c.Version == 2 && c.Routing.Allocation != "random" && header.Notifications.Content.Kind == 0 {
		n.Content = "detailed"
	}
	return c, nil
}

func (c Config) Hosted() bool { return hostedOrigin(c.Ntfy.URL) }

func (c Config) SubscriptionURL() string {
	origin := c.Ntfy.SubscriptionURL
	if origin == "" {
		origin = c.Ntfy.URL
	}
	if _, err := t3.Origin(origin, ""); err != nil || !strings.HasPrefix(origin, "https://") {
		return ""
	}
	u, _ := url.Parse(origin)
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(u.Host, ":") || host == "ntfy.sh" && c.Routing.Directory {
		return ""
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return ""
		}
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsLoopback() || ip.IsUnspecified() {
			return ""
		}
	} else {
		if len(host) > 253 || strings.Trim(host, "0123456789.") == "" {
			return ""
		}
		for _, part := range strings.Split(host, ".") {
			if !hostLabel.MatchString(part) {
				return ""
			}
		}
	}
	return origin
}

var hostLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func hostedOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && strings.EqualFold(strings.TrimRight(u.Hostname(), "."), "ntfy.sh")
}

func parse(b []byte, lookup func(string) (string, bool)) (Config, error) {
	c, err := decodeConfig(b)
	if err != nil {
		return Config{}, err
	}
	n := &c.Notifications
	c.Ntfy.TokenFile, err = c.credentialFile(lookup)
	if err != nil {
		return Config{}, err
	}
	for name, field := range map[string]any{
		"T3_URL": &c.T3.URL, "T3_CLI": &c.T3.CLI, "T3_BASE_DIR": &c.T3.BaseDir,
		"ENVIRONMENT": &c.Environment, "SCRATCH_ROOT": &c.ScratchRoot,
		"NTFY_URL": &c.Ntfy.URL, "TOPIC_PREFIX": &c.Routing.Prefix,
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
	if c.Ntfy.SubscriptionURL != "" && c.SubscriptionURL() == "" {
		return Config{}, errors.New("invalid ntfy.subscriptionUrl.\nUse the phone's HTTPS origin, such as\nhttps://notify.example.com")
	}
	if c.Version == 2 {
		if err := c.validateRouting(); err != nil {
			return Config{}, err
		}
	}
	if !prefixPattern.MatchString(c.Routing.Prefix) || c.Ntfy.TokenFile != "" && !filepath.IsAbs(c.Ntfy.TokenFile) {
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

var errAnonymous = errors.New("anonymous setup conflicts with credentials. Unset T3PULSE_NTFY_TOKEN and T3PULSE_NTFY_TOKEN_FILE and remove ntfy.tokenFile")

func (c Config) credentialFile(lookup func(string) (string, bool)) (string, error) {
	file := c.Ntfy.TokenFile
	_, bearer := lookup("T3PULSE_NTFY_TOKEN")
	override, set := lookup("T3PULSE_NTFY_TOKEN_FILE")
	if c.Ntfy.Anonymous && (bearer || set || file != "") {
		return "", errAnonymous
	}
	if bearer && (file != "" || set) || set && file != "" && override != file {
		return "", errors.New("conflicting ntfy credentials. Keep one source: ntfy.tokenFile, T3PULSE_NTFY_TOKEN_FILE or T3PULSE_NTFY_TOKEN (previously took priority)")
	}
	if set {
		return override, nil
	}
	return file, nil
}

func (c Config) Token() (string, error) {
	file, err := c.credentialFile(os.LookupEnv)
	if err != nil || c.Ntfy.Anonymous {
		return "", err
	}
	token := os.Getenv("T3PULSE_NTFY_TOKEN")
	if file != "" {
		b, err := private.Read(file)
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
