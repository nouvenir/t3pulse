package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"t3pulse/internal/bridge"
)

func migrate(path, dir string, out io.Writer) error {
	err := bridge.Migrate(path, dir, func(c bridge.Config, overrides []string) bool {
		fmt.Fprintln(out, "Upgrade to version 2")
		fmt.Fprintln(out, "Effective ntfy server:", c.Ntfy.URL)
		if len(overrides) > 0 {
			fmt.Fprintln(out, "Environment settings (not copied):")
			fmt.Fprintln(out, " ", strings.Join(overrides, "\n  "))
		}
		fmt.Fprintln(out, "Keep per-project topics and the directory.\nKeep system alerts.")
		directoryAdvice(out, c)
		fmt.Fprintln(out, "Send detailed alerts for all event types.")
		fmt.Fprintf(out, "Scratch: %t   Subagents: %t\n", c.Notifications.Scratch, c.Notifications.Subagents)
		fmt.Fprintln(out, "Back up config and state.json with the .v1.bak suffix.")
		fmt.Fprintln(out, "A different server needs separate data and credentials.")
		if !terminal(os.Stdin) || out != os.Stdout || !terminal(os.Stdout) {
			fmt.Fprintln(out, "Run t3pulse migrate in a terminal to confirm.")
			return false
		}
		fmt.Fprintf(out, "Check that only trusted users can read %s-* topics.\n", c.Routing.Prefix)
		return confirm(bufio.NewReader(os.Stdin), out, "Is this the original protected server?\nMigrate now?")
	})
	if err != nil {
		return err
	}
	fmt.Fprintln(out, "Migration complete. Your subscriptions are unchanged.")
	fmt.Fprintln(out, "Keep both .v1.bak files private.\nRun t3pulse doctor before restarting serve.")
	return nil
}
