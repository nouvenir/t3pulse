package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"t3pulse/internal/bridge"
	"t3pulse/internal/t3"
)

const usage = `Usage
  t3pulse init          Set up alerts
  t3pulse migrate       Upgrade a setup
  t3pulse login         Read-only T3 login
  t3pulse serve         Forward alerts
  t3pulse projects      Show private topics
  t3pulse test [TOPIC]  Send a test alert
  t3pulse doctor        Run checks [--json]
  t3pulse service       Background service
    install | status | uninstall

See t3pulse init --help for setup options.
Override paths with T3PULSE_CONFIG
and T3PULSE_DATA_DIR.`

func main() {
	ctx := context.Background()
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		var stop context.CancelFunc
		ctx, stop = signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
		defer stop()
	}
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, context.Canceled) {
		if errors.Is(err, errReported) {
			os.Exit(1)
		}
		var pathError *os.PathError
		if errors.As(err, &pathError) {
			err = errors.New("cannot access a local file, check paths and permissions")
		}
		fmt.Fprintln(os.Stderr, "t3pulse:", err)
		os.Exit(1)
	}
}

func pathOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func openBrowser(raw string) error {
	tool := "xdg-open"
	if runtime.GOOS == "darwin" {
		tool = "open"
	}
	cmd := exec.Command(tool, raw)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}

func run(ctx context.Context, args []string, out, diag io.Writer) (result error) {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return nil
	}
	switch args[0] {
	case "service":
		if len(args) != 2 || (args[1] != "install" && args[1] != "status" && args[1] != "uninstall") {
			return errors.New(usage)
		}
	case "doctor":
		if len(args) != 1 && (len(args) != 2 || args[1] != "--json") {
			return errors.New(usage)
		}
	case "migrate", "login", "serve", "projects":
		if len(args) != 1 {
			return errors.New(usage)
		}
	case "test":
		if len(args) > 2 || len(args) == 2 && args[1] == "" {
			return errors.New(usage)
		}
	case "init":
	default:
		return errors.New(usage)
	}
	d := diagnostics{Version: 1, Failure: "config", Config: "failed", Routing: "unchecked", T3: "unchecked", Ntfy: "unchecked", Publish: "unchecked", Phone: "unverified"}
	if args[0] == "doctor" && len(args) == 2 {
		defer func(dst io.Writer) { result = d.report(dst, result) }(out)
		out = io.Discard
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return errors.New("set HOME")
	}
	path := pathOr("T3PULSE_CONFIG", filepath.Join(home, ".config", "t3pulse", "config.yml"))
	dir := pathOr("T3PULSE_DATA_DIR", filepath.Join(home, ".local", "state", "t3pulse"))
	if args[0] == "service" {
		return service(ctx, args[1], home, path, dir, out)
	}
	if args[0] == "init" {
		return setup(ctx, args[1:], home, path, dir, out)
	}
	if args[0] == "migrate" {
		return migrate(path, dir, out)
	}
	c, err := bridge.ReadConfig(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("configuration missing, run t3pulse init or set T3PULSE_CONFIG")
	}
	if err != nil {
		return err
	}
	if args[0] == "login" {
		lock, err := bridge.Lock(dir)
		if err != nil {
			return fmt.Errorf("%w. Stop serve, log in, then restart serve", err)
		}
		defer lock.Close()
		if c.T3.CLI != "" {
			c.Environment, err = c.T3.LocalID()
			if err != nil {
				return err
			}
		}
		if _, err = bridge.ReadState(dir, c); err != nil {
			return err
		}
		if c.T3.CLI == "" {
			fmt.Fprintln(out, "Choose read-only access in the local browser.")
		}
		session, err := c.T3.Login(ctx, openBrowser)
		if err != nil {
			return err
		}
		if session.Environment != "" && session.Environment != c.Environment {
			return bridge.ErrEnvironment
		}
		if err = session.Save(bridge.SessionPath(dir)); err != nil {
			return err
		}
		fmt.Fprintln(out, "Read-only access granted until", session.Expires.UTC().Format(time.RFC3339))
		if c.T3.CLI != "" {
			fmt.Fprintln(out, "Automatic local renewal enabled.")
		}
		return nil
	}
	if args[0] == "serve" {
		publisher, err := bridge.NewPublisher(c)
		if err != nil {
			return err
		}
		directoryAdvice(diag, c)
		fmt.Fprintln(diag, "Starting t3pulse.")
		err = bridge.Serve(ctx, c, dir, publisher.Publish, func(category string) { fmt.Fprintln(diag, "t3pulse:", category) })
		if errors.Is(err, context.Canceled) {
			fmt.Fprintln(diag, "Stopped.")
		}
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, t3.ErrAuth) {
			return errors.New("run t3pulse login, then restart serve")
		}
		return err
	}
	if args[0] == "doctor" {
		reportDirectory(out, c)
	}
	session, state, err := d.load(c, dir)
	if err != nil {
		return err
	}
	if args[0] == "projects" {
		if state.RoutingPending(c) {
			return bridge.ErrRestart
		}
		if state.Strategy == "single" {
			fmt.Fprintln(out, "Subscribe in ntfy on", state.Origin)
			fmt.Fprintln(out, state.SingleTopic)
			return nil
		}
		if state.Allocation == "prefix" {
			fmt.Fprintln(out, state.Prefix+"-system  System")
			if c.Routing.Directory {
				fmt.Fprintln(out, state.Prefix+"-projects  Project directory")
				if c.SubscriptionURL() != "" {
					fmt.Fprintln(out, state.Prefix+"-projects-android  Android project directory")
				}
			}
		}
		rows := state.Rows()
		if len(rows) == 0 {
			fmt.Fprintln(out, "No saved projects. Run t3pulse serve to discover projects.")
		}
		missing := false
		for _, r := range rows {
			if r.Shared && !c.Notifications.Scratch {
				continue
			}
			if state.Allocation == "reserved" {
				topic := r.Topic
				if topic == "" {
					topic = "(not assigned)"
					missing = true
				}
				fmt.Fprintf(out, "%s  %s  %s\n", r.ID, topic, r.Label(c.Notifications.Language))
			} else {
				fmt.Fprintf(out, "%s  %s\n", r.Topic, r.Label(c.Notifications.Language))
			}
		}
		if missing {
			fmt.Fprintln(out, "Set routing.assignments by project ID and restart serve.")
		}
		return nil
	}
	d.Failure = "credentials"
	publisher, err := bridge.NewPublisher(c)
	if err != nil {
		return err
	}
	if args[0] == "test" {
		var requested string
		if len(args) == 2 {
			requested = args[1]
		}
		topic, err := state.TestTopic(c, requested)
		if err != nil {
			return err
		}
		result := publisher.Publish(ctx, bridge.Notice{Kind: "test", Topic: topic})
		if result.Reject || result.Retry {
			return errors.New("ntfy did not confirm publication, check connectivity and write access")
		}
		fmt.Fprintln(out, "ntfy accepted the test. Check your phone to confirm delivery.")
		return nil
	}
	return d.check(ctx, out, session, publisher, state.Strategy)
}
