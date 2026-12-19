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
  t3pulse login         Authorize read-only T3 access
  t3pulse serve         Forward alerts to ntfy
  t3pulse projects      List saved project topics
  t3pulse test TOPIC    Send one test notification
  t3pulse doctor        Check access without publishing

Set T3PULSE_CONFIG and T3PULSE_DATA_DIR to override paths.`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, context.Canceled) {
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

func run(ctx context.Context, args []string, out, diag io.Writer) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" {
		fmt.Fprintln(out, usage)
		return nil
	}
	switch args[0] {
	case "login", "serve", "projects", "doctor":
		if len(args) != 1 {
			return errors.New(usage)
		}
	case "test":
		if len(args) != 2 {
			return errors.New(usage)
		}
	default:
		return errors.New(usage)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return errors.New("set HOME")
	}
	path := pathOr("T3PULSE_CONFIG", filepath.Join(home, ".config", "t3pulse", "config.yml"))
	dir := pathOr("T3PULSE_DATA_DIR", filepath.Join(home, ".local", "state", "t3pulse"))
	c, err := bridge.ReadConfig(path)
	if errors.Is(err, os.ErrNotExist) {
		return errors.New("configuration missing, set T3PULSE_CONFIG or create ~/.config/t3pulse/config.yml")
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
		if c.T3.CLI == "" {
			fmt.Fprintln(out, "Choose read-only access in the local browser.")
		}
		session, err := c.T3.Login(ctx, openBrowser)
		if err != nil {
			return err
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
	session, err := t3.Load(bridge.SessionPath(dir), c.T3)
	if err != nil {
		return errors.New("cannot load session, check permissions or run t3pulse login")
	}
	c, err = c.Bind(session)
	if err != nil {
		return err
	}
	state, err := bridge.ReadState(dir, c)
	if err != nil {
		return err
	}
	if args[0] == "projects" {
		rows := state.Rows()
		if len(rows) == 0 {
			fmt.Fprintln(out, "No saved projects. Run t3pulse serve to discover projects.")
		}
		for _, r := range rows {
			fmt.Fprintf(out, "%s  %s\n", r.Topic, r.Label(c.Notifications.Language))
		}
		return nil
	}
	publisher, err := bridge.NewPublisher(c)
	if err != nil {
		return err
	}
	if args[0] == "test" {
		topic := args[1]
		allowed := topic == state.Prefix+"-system" || topic == state.Prefix+"-projects"
		for _, r := range state.Rows() {
			if r.Topic == topic && (!r.Shared || c.Notifications.Scratch) {
				allowed = true
			}
		}
		if !allowed {
			return errors.New("unknown topic, select one from t3pulse projects")
		}
		result := publisher.Publish(ctx, bridge.Notice{Kind: "test", Topic: topic})
		if result.Reject || result.Retry {
			return errors.New("ntfy did not confirm publication, check connectivity and write access")
		}
		fmt.Fprintln(out, "ntfy accepted the test for", topic)
		return nil
	}
	if err = session.Check(ctx); err != nil {
		return err
	}
	fmt.Fprintln(out, "T3 read-only access and event streams available.")
	fmt.Fprintln(out, "Session expires", session.Expires.UTC().Format(time.RFC3339))
	if err = publisher.Health(ctx); err != nil {
		return err
	}
	fmt.Fprintln(out, "ntfy health check passed.")
	fmt.Fprintln(out, "Publish permission unchecked. Run t3pulse test TOPIC.")
	return nil
}
