package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"t3pulse/internal/bridge"
)

func script(t *testing.T, name, src string) {
	t.Helper()
	writeFixture(t, name, "#!/bin/sh\nset -eu\n"+src+"\n")
	if err := os.Chmod(name, 0700); err != nil {
		t.Fatal(err)
	}
}

func TestServicePreflight(t *testing.T) {
	i := localInstall(t)
	home := os.Getenv("HOME")
	t.Setenv("XDG_CONFIG_HOME", "")
	command(t, true, "init", "--non-interactive", "--ntfy-url", i.origin)
	for _, tool := range []string{"launchctl", "systemctl"} {
		script(t, filepath.Join(home, tool), `echo called >> "$HOME/calls"; exit 1`)
	}
	check := func(t *testing.T, want string) {
		t.Helper()
		if out := command(t, false, "service", "install"); !strings.Contains(out, want) {
			t.Fatal(out)
		}
		if _, err := os.Stat(filepath.Join(home, "calls")); !os.IsNotExist(err) {
			t.Fatal("manager called")
		}
	}
	t.Run("environment", func(t *testing.T) { t.Setenv("T3PULSE_NTFY_TOKEN", "private"); check(t, "tokenFile") })
	t.Run("writer", func(t *testing.T) {
		lock, err := bridge.Lock(i.dir)
		if err != nil {
			t.Fatal(err)
		}
		defer lock.Close()
		check(t, "lock")
	})
	script(t, filepath.Join(home, "t3"), `test "$1" = --version
test "$T3CODE_HOME" = "$HOME/.t3"
exec fake-runtime`)
	check(t, "runtime")
	script(t, filepath.Join(home, "fake-runtime"), "exit 0")
	if out := command(t, false, "service", "install"); !strings.Contains(out, "manager") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(home, "calls")); err != nil {
		t.Fatal(err)
	}
}

const managerStub = `
echo "$*" >> "$HOME/calls"
echo "manager-secret" >&2
if test "$1" = --user; then shift; fi
case "$*" in
 *local.t3pulse*|*" t3pulse.service") test -e "$HOME/manual" || { if test "$1" = print; then exit 113; fi; echo LoadState=not-found; exit 0; };;
esac
case "$1" in
 print|show)
  if ! test -e "$HOME/active" && ! test -e "$HOME/manual"; then
   if test "$1" = print; then exit 113; fi
   if ! test -f "$HOME/.config/systemd/user/t3pulse-managed.service"; then echo LoadState=not-found; exit 0; fi
  fi
  path="$HOME/.config/systemd/user/t3pulse-managed.service"
  state=active
  if test -e "$HOME/stopped" || ! test -e "$HOME/active"; then state=inactive; fi
  if test "$1" = print; then
    path="$HOME/Library/LaunchAgents/io.github.nouvenir.t3pulse.plist"
    if test "$state" = active; then state=running; else state="not running"; fi
    if test -e "$HOME/starting"; then
      state="spawn scheduled"
      /bin/rm "$HOME/starting"
    fi
  fi
  if test -e "$HOME/foreign"; then path=/elsewhere; fi
  if test "$1" = show; then
    printf 'LoadState=loaded\nActiveState=%s\nFragmentPath=%s\n' "$state" "$path"
  else
    printf '%s = {\n\tpath = %s\n\tstate = %s\n}\n' "$2" "$path" "$state"
  fi;;
 bootstrap|enable) : > "$HOME/active";;
 bootout|disable)
   test ! -f "$HOME/failstop" || exit 5
   /bin/rm -f "$HOME/active"
   : > "$HOME/stopped";;
 daemon-reload) ;;
 *) exit 1;;
esac`

func TestManagedService(t *testing.T) {
	for _, platform := range []string{"darwin", "linux"} {
		t.Run(platform, func(t *testing.T) {
			i := localInstall(t)
			home := os.Getenv("HOME")
			t.Setenv("XDG_CONFIG_HOME", "")
			s := userService{home, i.path, i.dir, platform == "darwin"}
			file := filepath.Join(home, ".config/systemd/user/t3pulse-managed.service")
			if s.darwin {
				file = filepath.Join(home, "Library/LaunchAgents/io.github.nouvenir.t3pulse.plist")
			}
			script(t, filepath.Join(home, "launchctl"), managerStub)
			script(t, filepath.Join(home, "systemctl"), managerStub)
			command(t, true, "init", "--ntfy-url", i.origin, "--non-interactive")
			try := func(s userService, action string, ok bool, want string) {
				t.Helper()
				var out strings.Builder
				err := s.manage(t.Context(), action, &out)
				if err != nil {
					out.WriteString(err.Error())
				}
				if (err == nil) != ok || !strings.Contains(out.String(), want) || strings.Contains(out.String(), "manager-secret") {
					t.Fatalf("%s: %v %s", action, err, out.String())
				}
			}
			try(s, "status", true, "not installed")
			if s.darwin {
				writeFixture(t, home+"/starting", "")
			}
			try(s, "install", true, "running")
			try(s, "status", true, "running")
			try(s, "install", false, "uninstall")
			b, err := os.ReadFile(file)
			if err != nil || !strings.Contains(string(b), "T3PULSE_CONFIG="+s.config) {
				t.Fatal(err, string(b))
			}
			for _, other := range []userService{{home, s.config + "2", s.data, s.darwin}, {home, s.config, s.data + "2", s.darwin}} {
				for _, verb := range []string{"install", "uninstall", "status"} {
					try(other, verb, false, "T3PULSE_CONFIG")
				}
			}
			writeFixture(t, home+"/foreign", "")
			try(s, "uninstall", false, "manager")
			if err = os.Remove(home + "/foreign"); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, home+"/failstop", "")
			try(s, "uninstall", false, "manager")
			if err = os.Remove(home + "/failstop"); err != nil {
				t.Fatal(err)
			}
			writeFixture(t, home+"/stopped", "")
			try(s, "status", true, "stopped")
			lock, err := bridge.Lock(s.data)
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Close()
			if err = os.Remove(i.path); err != nil {
				t.Fatal(err)
			}
			try(s, "uninstall", true, "removed")
			try(s, "uninstall", true, "not installed")
			if _, err = os.Stat(file); !os.IsNotExist(err) {
				t.Fatal("definition remains")
			}
			for _, name := range []string{bridge.SessionPath(i.dir), bridge.StatePath(i.dir)} {
				if _, err = os.Stat(name); err != nil {
					t.Fatal(err)
				}
			}
			writeFixture(t, file, string(b)+"changed")
			try(s, "uninstall", false, "T3PULSE_CONFIG")
		})
	}
}

func TestServiceConflicts(t *testing.T) {
	i := localInstall(t)
	home := os.Getenv("HOME")
	t.Setenv("XDG_CONFIG_HOME", "")
	command(t, true, "init", "--ntfy-url", i.origin, "--non-interactive")
	for _, mac := range []bool{true, false} {
		s := userService{home, i.path, i.dir, mac}
		_, file := s.unit(false)
		_, manual := s.unit(true)
		for _, tool := range []string{"launchctl", "systemctl"} {
			script(t, filepath.Join(home, tool), managerStub)
		}
		writeFixture(t, manual, "my unit")
		if err := s.manage(t.Context(), "install", io.Discard); err == nil || !strings.Contains(err.Error(), "manual") {
			t.Fatal(err)
		}
		if err := os.Symlink(manual, file); err != nil {
			t.Fatal(err)
		}
		if err := s.manage(t.Context(), "uninstall", io.Discard); err != errOwnership {
			t.Fatal(err)
		}
		if b, err := os.ReadFile(file); err != nil || string(b) != "my unit" {
			t.Fatal("manual unit changed")
		}
		for _, f := range []string{file, manual} {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
		}
		writeFixture(t, home+"/manual", "")
		if err := s.manage(t.Context(), "install", io.Discard); err == nil || !strings.Contains(err.Error(), "manual") {
			t.Fatal(err)
		}
		if err := os.Remove(home + "/manual"); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, home+"/active", "")
		if err := s.manage(t.Context(), "uninstall", io.Discard); err != errManager {
			t.Fatal(err)
		}
		if err := os.Remove(home + "/active"); err != nil {
			t.Fatal(err)
		}
		writeFixture(t, home+"/stopped", "")
		if err := s.manage(t.Context(), "install", io.Discard); err == nil || !strings.Contains(err.Error(), "startup") {
			t.Fatal(err)
		}
		if err := s.manage(t.Context(), "uninstall", io.Discard); err != nil {
			t.Fatal(err)
		}
	}
}

func TestManagedArguments(t *testing.T) {
	i := localInstall(t)
	home := os.Getenv("HOME")
	t.Setenv("XDG_CONFIG_HOME", "")
	command(t, true, "init", "--ntfy-url", i.origin, "--non-interactive")
	link := filepath.Join(home, `Homebrew & "bin" $test %h`)
	if err := os.Symlink(filepath.Join(home, "t3"), link); err != nil {
		t.Fatal(err)
	}
	original := os.Args[0]
	os.Args[0] = link
	defer func() { os.Args[0] = original }()
	s := userService{home, i.path, i.dir, false}
	args, err := s.arguments(t.Context())
	if err != nil || args[len(args)-2] != link {
		t.Fatal(err, args)
	}
	unit := string(s.definition(args))
	if !strings.Contains(unit, `Homebrew & \"bin\" $$test %%h`) {
		t.Fatal(unit)
	}
	s.darwin = true
	plist := string(s.definition(args))
	if !strings.Contains(plist, "Homebrew &amp; &#34;bin&#34; $test %h") {
		t.Fatal(plist)
	}
	script(t, filepath.Join(home, "t3"), `test "$1" = serve
test "$T3PULSE_CONFIG" = "$HOME/config/config.yml"
test "$T3PULSE_DATA_DIR" = "$HOME/data"
test -z "${T3PULSE_NTFY_TOKEN-}"
test -z "${T3PULSE_NTFY_URL-}"`)
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Env = []string{"T3PULSE_NTFY_TOKEN=private", "T3PULSE_NTFY_URL=other", "T3PULSE_CONFIG=other"}
	if err = cmd.Run(); err != nil {
		t.Fatal(err)
	}
	os.Args[0] = filepath.Join(home, "bin=1")
	if err = os.Symlink(link, os.Args[0]); err != nil {
		t.Fatal(err)
	}
	if _, err = s.arguments(t.Context()); err == nil {
		t.Fatal("accepted equals sign")
	}
}
