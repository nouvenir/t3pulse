package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"t3pulse/internal/bridge"
	"t3pulse/internal/private"
	"t3pulse/internal/t3"
)

const hosted = "https://ntfy.sh"
const initUsage = `Usage: t3pulse init [options]
Default: one minimal alert feed on ntfy.sh
  --ntfy-url URL
  --subscription-url URL
                      HTTPS origin on phones
  --non-interactive   Grant read-only access
                      without a prompt
  --strategy single | per-project
  --allocation random | reserved | prefix
  --token-file PATH   Private absolute path
                      for reserved or prefix
  --topic NAME        Reserved single topic
  --topic-prefix NAME Protected prefix
  --directory         Publish the directory
                      on a protected prefix
  --content minimal | detailed
  --allow-public-details
  --preference all | action-required |
               input-only`

func preflight(path, dir string) error {
	for _, name := range []string{path, bridge.SessionPath(dir), bridge.StatePath(dir)} {
		if _, err := os.Lstat(name); !errors.Is(err, os.ErrNotExist) {
			return errors.New("installation found or inaccessible. Preserve existing files and use fresh T3PULSE_CONFIG and T3PULSE_DATA_DIR paths for a separate setup")
		}
	}
	for _, root := range []string{filepath.Dir(path), dir} {
		if err := private.CheckWritable(root); err != nil {
			return errors.New("use writable, private config and state directories (mode 0700)")
		}
	}
	configDir, err := os.Stat(filepath.Dir(path))
	if err != nil {
		return err
	}
	dataDir, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if os.SameFile(configDir, dataDir) && (filepath.Base(path) == "session.json" || filepath.Base(path) == "state.json") {
		return errors.New("choose a config path separate from session.json and state.json")
	}
	return nil
}

func terminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

func confirm(input *bufio.Reader, out io.Writer, question string) bool {
	fmt.Fprint(out, question, " [y/N] ")
	line, err := input.ReadSlice('\n')
	reply := strings.TrimSpace(string(line))
	return err == nil && (strings.EqualFold(reply, "y") || strings.EqualFold(reply, "yes"))
}

func setup(ctx context.Context, args []string, home, path, dir string, out io.Writer) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	c := bridge.InitialConfig(t3.Config{}, "")
	r, n := &c.Routing, &c.Notifications
	flags.StringVar(&c.Ntfy.URL, "ntfy-url", "", "ntfy origin")
	flags.StringVar(&c.Ntfy.SubscriptionURL, "subscription-url", "", "phone HTTPS origin")
	flags.StringVar(&r.Strategy, "strategy", "", "subscription strategy")
	flags.StringVar(&r.Allocation, "allocation", "random", "topic allocation")
	flags.StringVar(&r.SingleTopic, "topic", "", "reserved single topic")
	flags.StringVar(&r.Prefix, "topic-prefix", "t3", "protected prefix")
	flags.BoolVar(&r.Directory, "directory", false, "publish protected directory")
	flags.StringVar(&c.Ntfy.TokenFile, "token-file", "", "publisher token file")
	flags.StringVar(&n.Content, "content", "", "alert detail")
	flags.StringVar(&n.Preference, "preference", "all", "event preference")
	flags.BoolVar(&n.AllowPublicDetails, "allow-public-details", false, "acknowledge public metadata")
	auto := flags.Bool("non-interactive", false, "authorize without prompting")
	err := flags.Parse(args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(out, initUsage)
		return nil
	}
	if err != nil || flags.NArg() != 0 {
		return errors.New(initUsage)
	}
	if *auto && c.Ntfy.URL == "" {
		return errors.New("--non-interactive requires --ntfy-url, for example https://ntfy.sh")
	}
	if c.Ntfy.URL == "" {
		c.Ntfy.URL = hosted
	}
	if _, err = t3.Origin(c.Ntfy.URL, ""); err != nil {
		return err
	}
	lock, err := bridge.Lock(dir)
	if err != nil {
		return err
	}
	unlock := sync.OnceValue(lock.Close)
	defer unlock()
	if err = preflight(path, dir); err != nil {
		return err
	}
	cli, err := exec.LookPath(pathOr("T3PULSE_T3_CLI", "t3"))
	if err != nil {
		return errors.New("install the T3 Code CLI or set T3PULSE_T3_CLI to its absolute path")
	}
	base := pathOr("T3PULSE_T3_BASE_DIR", pathOr("T3CODE_HOME", filepath.Join(home, ".t3")))
	local, err := t3.Discover(cli, base)
	if err != nil {
		return errors.New("start T3 Code and check T3PULSE_T3_BASE_DIR for local runtime files")
	}
	c.T3 = local
	input := bufio.NewReader(os.Stdin)
	if !*auto && (!terminal(os.Stdin) || !terminal(os.Stdout)) {
		return errors.New("use a terminal or specify --non-interactive and --ntfy-url")
	}
	if err = chooseRouting(&c, *auto, input, out); err != nil {
		return err
	}
	data, err := c.Encode()
	if err != nil {
		return err
	}
	if _, err = c.Token(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return errors.New("check that --token-file names a readable private file")
		}
		return err
	}
	directoryAdvice(out, c)
	if !c.Ntfy.Anonymous {
		fmt.Fprintln(out, "Verify that only trusted users can read the selected topics.")
	}
	if !*auto {
		fmt.Fprintln(out, "Send", n.Content, "alerts to", c.Ntfy.URL)
		if c.Ntfy.Anonymous {
			fmt.Fprintln(out, "Anyone with the topic can read or send alerts. Keep it private.")
		}
		if !confirm(input, out, "Grant read-only access to T3 Code?") {
			return errors.New("setup canceled")
		}
	}
	session, err := local.Login(ctx, nil)
	if err != nil {
		return err
	}
	c, err = c.Bind(session)
	if err != nil {
		return err
	}
	state := bridge.NewState(c)
	if err = install(path, dir, session, state, data); err != nil {
		return errors.New("setup interrupted after authorization. Preserve partial files, revoke the new grant in T3 and retry with fresh config and data paths")
	}
	if err = unlock(); err != nil {
		return err
	}
	fmt.Fprintln(out, "Read-only access granted. Automatic local renewal enabled.")
	if r.Strategy == "per-project" {
		fmt.Fprintln(out, "Start forwarding to discover projects.")
		fmt.Fprintln(out, "In another terminal, run t3pulse projects privately.")
		if r.Allocation == "reserved" {
			fmt.Fprintln(out, "Add protected topics to routing.assignments by project ID and restart serve.")
		}
		fmt.Fprintln(out, "Subscribe in ntfy using a listed topic.")
	} else if *auto {
		fmt.Fprintln(out, "Run t3pulse projects privately to find your ntfy topic.")
	} else {
		fmt.Fprintln(out, "Subscribe in ntfy on", c.Ntfy.URL)
		fmt.Fprintln(out, state.SingleTopic)
	}
	if !c.Hosted() {
		fmt.Fprintln(out, "For iOS wake-ups, check upstream-base-url on your ntfy server.")
		fmt.Fprintln(out, "https://github.com/nouvenir/t3pulse/blob/main/docs/deployment.md#check-phone-delivery")
	}
	if r.Strategy == "single" {
		fmt.Fprintln(out, "Lock your phone and run t3pulse test.\nCheck for the alert before opening ntfy.")
	} else {
		fmt.Fprintln(out, "Lock your phone and run t3pulse test TOPIC.\nCheck for the alert before opening ntfy.")
	}
	if !*auto && confirm(input, out, "Run in the background at login?") {
		if err = service(ctx, "install", home, path, dir, out); err != nil {
			return fmt.Errorf("setup saved. Service setup failed.\n%w", err)
		}
		return nil
	}
	fmt.Fprintln(out, "Run t3pulse serve to forward alerts.")
	return nil
}

func install(path, dir string, session t3.Session, state *bridge.State, config []byte) error {
	for _, file := range []struct {
		path  string
		value any
	}{{bridge.SessionPath(dir), session}, {bridge.StatePath(dir), state}} {
		data, err := json.Marshal(file.value)
		if err != nil {
			return err
		}
		if err = private.Create(file.path, data); err != nil {
			return err
		}
	}
	return private.Create(path, config)
}

func chooseRouting(c *bridge.Config, auto bool, input *bufio.Reader, out io.Writer) error {
	r, n := &c.Routing, &c.Notifications
	c.Ntfy.Anonymous = r.Allocation == "random"
	if !c.Ntfy.Anonymous && !filepath.IsAbs(c.Ntfy.TokenFile) {
		return errors.New("reserved and prefix setups require an absolute --token-file")
	}
	if r.Strategy == "" {
		r.Strategy = "single"
		if !auto {
			fmt.Fprintln(out, "Do you want one subscription for all\nprojects or a separate subscription\nfor each project?")
			fmt.Fprint(out, "1. All projects  2. Per project  [1] ")
			line, err := input.ReadSlice('\n')
			if err != nil {
				return errors.New("setup canceled")
			}
			switch strings.TrimSpace(string(line)) {
			case "", "1", "single":
			case "2", "per-project":
				r.Strategy = "per-project"
			default:
				return errors.New("choose 1 or 2")
			}
		}
	}
	if n.Content == "" {
		n.Content = "minimal"
		if !c.Ntfy.Anonymous {
			n.Content = "detailed"
		}
	}
	if c.Ntfy.Anonymous && n.Content == "detailed" {
		fmt.Fprintln(out, "Public details expose project names, providers, thread titles and links.")
		if !auto {
			n.AllowPublicDetails = confirm(input, out, "Allow public details?")
		}
		if !n.AllowPublicDetails {
			return errors.New("use minimal content or explicitly accept --allow-public-details")
		}
	}
	return nil
}
