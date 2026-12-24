package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"t3pulse/internal/bridge"
	"t3pulse/internal/private"
)

type userService struct {
	home, config, data string
	darwin             bool
}

func safePath(name string) bool {
	return utf8.ValidString(name) && !strings.ContainsFunc(name, unicode.IsControl)
}

func service(ctx context.Context, action, home, path, dir string, out io.Writer) error {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		return errors.New("managed services require macOS or Linux")
	}
	for _, name := range []string{home, path, dir} {
		if !filepath.IsAbs(name) || !safePath(name) {
			return errors.New("use absolute HOME, T3PULSE_CONFIG and T3PULSE_DATA_DIR paths")
		}
	}
	s := userService{filepath.Clean(home), filepath.Clean(path), filepath.Clean(dir), runtime.GOOS == "darwin"}
	return s.manage(ctx, action, out)
}

func (s userService) arguments(ctx context.Context) ([]string, error) {
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(key, "T3PULSE_") && key != "T3PULSE_CONFIG" && key != "T3PULSE_DATA_DIR" {
			return nil, errors.New("move shell overrides into the config, use ntfy.tokenFile for credentials and unset other T3PULSE variables")
		}
	}
	lock, err := bridge.Lock(s.data)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	c, err := bridge.ReadConfig(s.config)
	if err != nil {
		return nil, err
	}
	var d diagnostics
	session, _, err := d.load(c, s.data)
	if err != nil {
		return nil, err
	}
	if !session.Expires.After(time.Now()) {
		return nil, errors.New("run t3pulse login before installing the service")
	}
	if _, err = c.Token(); err != nil {
		return nil, errors.New("check the private ntfy.tokenFile in your config")
	}
	path := "/opt/homebrew/bin:/usr/local/bin:/usr/bin:/bin"
	if c.T3.CLI != "" {
		dir := filepath.Dir(c.T3.CLI)
		if !safePath(dir) || strings.Contains(dir, ":") {
			return nil, errors.New("unsupported T3 CLI directory")
		}
		path = dir + ":" + path
		if err = c.T3.CheckRuntime(ctx, path); err != nil {
			return nil, err
		}
	}
	exe, err := exec.LookPath(os.Args[0])
	if err != nil {
		return nil, err
	}
	exe, err = filepath.Abs(exe)
	if err != nil || !safePath(exe) || strings.Contains(exe, "=") {
		return nil, errors.New("use a stable executable path without equals signs or line breaks")
	}
	return []string{"/usr/bin/env", "-i", "HOME=" + s.home, "PATH=" + path, "T3PULSE_CONFIG=" + s.config, "T3PULSE_DATA_DIR=" + s.data, exe, "serve"}, nil
}

var errManager = errors.New("cannot verify service manager.\nCheck your login session and run\nt3pulse service status")

func (s userService) call(ctx context.Context, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	tool := "launchctl"
	if !s.darwin {
		tool = "systemctl"
		args = append([]string{"--user"}, args...)
	}
	cmd := exec.CommandContext(ctx, tool, args...)
	cmd.WaitDelay = time.Second
	cmd.Env = []string{"HOME=" + s.home, "LC_ALL=C"}
	for _, key := range []string{"XDG_RUNTIME_DIR", "DBUS_SESSION_BUS_ADDRESS", "XDG_CONFIG_HOME"} {
		if value, ok := os.LookupEnv(key); ok {
			cmd.Env = append(cmd.Env, key+"="+value)
		}
	}
	data, err := cmd.Output()
	return string(data), err
}

func (s userService) unit(manual bool) (string, string) {
	if s.darwin {
		label := "io.github.nouvenir.t3pulse"
		if manual {
			label = "local.t3pulse"
		}
		return label, filepath.Join(s.home, "Library/LaunchAgents", label+".plist")
	}
	name := "t3pulse-managed.service"
	if manual {
		name = "t3pulse.service"
	}
	return name, filepath.Join(pathOr("XDG_CONFIG_HOME", filepath.Join(s.home, ".config")), "systemd/user", name)
}

func (s userService) definition(args []string) []byte {
	var b bytes.Buffer
	if s.darwin {
		label, _ := s.unit(false)
		fmt.Fprintf(&b, "<dict>\n<key>Label</key><string>%s</string>\n<key>ProgramArguments</key>\n<array>\n", label)
		for _, a := range args {
			b.WriteString("<string>")
			xml.EscapeText(&b, []byte(a))
			b.WriteString("</string>\n")
		}
		b.WriteString("</array>\n<key>RunAtLoad</key><true/>\n</dict>\n</plist>\n")
	} else {
		b.WriteString("[Unit]\nDescription=T3 Code notifications\n\n[Service]\nType=exec\nExecStart=")
		escape := strings.NewReplacer("%", "%%", "$", "$$")
		for i, a := range args {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(strconv.Quote(escape.Replace(a)))
		}
		b.WriteString("\nUMask=0077\nNoNewPrivileges=yes\nRestart=on-abnormal\nRestartSec=30s\n\n[Install]\nWantedBy=default.target\n")
	}
	return append(s.marker(b.Bytes()), b.Bytes()...)
}

func (s userService) marker(body []byte) []byte {
	digest := sha256.Sum256([]byte(s.config + "\x00" + s.data + "\x00" + string(body)))
	if s.darwin {
		return fmt.Appendf(nil, "<plist version=\"1.0\"><!-- t3pulse %x -->\n", digest)
	}
	return fmt.Appendf(nil, "# t3pulse %x\n", digest)
}

var errOwnership = errors.New("service file changed or belongs\nto another setup. Check T3PULSE_CONFIG\nand T3PULSE_DATA_DIR")

func (s userService) owned(path string) (os.FileInfo, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil || !info.Mode().IsRegular() || int(info.Sys().(*syscall.Stat_t).Uid) != os.Getuid() {
		return nil, errOwnership
	}
	data, err := private.Read(path)
	_, body, ok := bytes.Cut(data, []byte("\n"))
	if err != nil || !ok || !bytes.HasPrefix(data, s.marker(body)) {
		return nil, errOwnership
	}
	return info, nil
}

type job struct {
	loaded, running bool
	path            string
}

func (s userService) inspect(ctx context.Context, manual bool) (job, error) {
	name, _ := s.unit(manual)
	if s.darwin {
		output, err := s.call(ctx, "print", s.domain()+"/"+name)
		if err != nil {
			var exit *exec.ExitError
			if errors.As(err, &exit) && exit.ExitCode() == 113 {
				return job{}, nil
			}
			return job{}, errManager
		}
		var state, path string
		for line := range strings.Lines(output) {
			if v, ok := strings.CutPrefix(line, "\tpath = "); ok {
				path = strings.TrimSuffix(v, "\n")
			}
			if v, ok := strings.CutPrefix(line, "\tstate = "); ok {
				state = strings.TrimSuffix(v, "\n")
			}
		}
		if path == "" || (state != "running" && state != "not running" && state != "exited" && state != "waiting") {
			return job{}, errManager
		}
		return job{true, state == "running", path}, nil
	}
	output, err := s.call(ctx, "show", "--property=LoadState,ActiveState,FragmentPath", name)
	if err != nil {
		return job{}, errManager
	}
	props := map[string]string{}
	for line := range strings.Lines(output) {
		k, v, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "=")
		props[k] = v
	}
	state := props["ActiveState"]
	if props["LoadState"] == "not-found" && (state == "inactive" || state == "") {
		return job{}, nil
	}
	if props["LoadState"] != "loaded" || props["FragmentPath"] == "" || (state != "active" && state != "inactive" && state != "failed") {
		return job{}, errManager
	}
	return job{true, state == "active", props["FragmentPath"]}, nil
}

func (s userService) domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

const recovery = "To restart, run t3pulse service uninstall\nfollowed by t3pulse service install."

func (s userService) manage(ctx context.Context, action string, out io.Writer) error {
	name, file := s.unit(false)
	if !filepath.IsAbs(file) {
		return errors.New("use an absolute XDG_CONFIG_HOME")
	}
	dir := filepath.Dir(file)
	if action == "install" {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	folder, err := os.Open(dir)
	if err == nil {
		defer folder.Close()
		if syscall.Flock(int(folder.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
			return errors.New("service directory busy. Try again")
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	info, err := s.owned(file)
	if err != nil {
		return err
	}
	var definition []byte
	if action == "install" {
		if info != nil {
			return errors.New("already installed.\n" + recovery)
		}
		args, err := s.arguments(ctx)
		if err != nil {
			return err
		}
		definition = s.definition(args)
		_, manual := s.unit(true)
		if _, err = os.Lstat(manual); !os.IsNotExist(err) {
			return errors.New("manual service file found.\nKeep it or move it before installation")
		}
		other, err := s.inspect(ctx, true)
		if err != nil {
			return err
		}
		if other.loaded {
			return errors.New("manual service registered.\nUnregister it before installation")
		}
	}
	current, err := s.inspect(ctx, false)
	if err != nil {
		return err
	}
	if current.loaded && (info == nil || current.path != file) {
		return errManager
	}
	if action == "install" {
		return s.start(ctx, file, name, definition, out)
	}
	if info == nil {
		fmt.Fprintln(out, "Managed service not installed.")
		return nil
	}
	if action == "status" {
		if current.running {
			fmt.Fprintln(out, "Managed service running.")
		} else {
			fmt.Fprintln(out, "Managed service installed but stopped.")
		}
		fmt.Fprintln(out, recovery)
		return nil
	}
	return s.remove(ctx, file, name, info, current.loaded, out)
}

func (s userService) start(ctx context.Context, file, name string, definition []byte, out io.Writer) error {
	if err := private.CreateInSharedDir(file, definition); err != nil {
		return err
	}
	var err error
	var current job
	if s.darwin {
		_, err = s.call(ctx, "bootstrap", s.domain(), file)
	} else {
		_, err = s.call(ctx, "enable", "--now", name)
	}
	if err == nil {
		current, err = s.checkStartup(ctx, file)
	}
	if err != nil || !current.running || current.path != file {
		return errors.New("could not confirm service startup.\nCheck t3pulse service status.\n" + recovery)
	}
	fmt.Fprintln(out, "Managed service running.")
	fmt.Fprintln(out, "Shell proxy settings are not inherited.")
	return nil
}

func (s userService) checkStartup(ctx context.Context, file string) (job, error) {
	if !s.darwin {
		return s.inspect(ctx, false)
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for {
		current, err := s.inspect(ctx, false)
		if current.running || (current.loaded && current.path != file) {
			return current, err
		}
		select {
		case <-ctx.Done():
			return job{}, ctx.Err()
		case <-time.After(100 * time.Millisecond):
		}
	}
}

func (s userService) remove(ctx context.Context, file, name string, info os.FileInfo, loaded bool, out io.Writer) error {
	if loaded {
		var err error
		if s.darwin {
			_, err = s.call(ctx, "bootout", s.domain(), file)
		} else {
			_, err = s.call(ctx, "disable", "--now", name)
		}
		if err != nil {
			return errManager
		}
		after, err := s.inspect(ctx, false)
		if err != nil || after.running || after.loaded && (s.darwin || after.path != file) {
			return errManager
		}
	}
	check, err := s.owned(file)
	if err != nil || check == nil || !os.SameFile(check, info) {
		return errOwnership
	}
	if err = os.Remove(file); err != nil {
		return err
	}
	if !s.darwin {
		if _, err = s.call(ctx, "daemon-reload"); err != nil {
			return errors.New("service file removed. Run systemctl --user daemon-reload")
		}
	}
	fmt.Fprintln(out, "Managed service removed. Setup preserved.")
	return nil
}
