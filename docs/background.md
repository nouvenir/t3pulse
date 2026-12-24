# Run in the background

Choose **y** when [setup](quick-start.md) asks whether to start at login. If you already set up the bridge, use the service commands below.

## Install the service

Run only one writer per data directory. If `t3pulse serve` is running in a terminal, stop it with Ctrl+C first.

Use a stable executable path. Keep only `T3PULSE_CONFIG` and `T3PULSE_DATA_DIR` among `T3PULSE_*` variables and use absolute paths. If you set `T3PULSE_T3_CLI` or `T3PULSE_T3_BASE_DIR` for discovery, unset them after setup. The paths are already in the config. Move credentials to [a private token file](configuration.md#publisher-credentials).

```sh
t3pulse service install
t3pulse service status
```

Installation starts the service immediately and requests startup at login. A running status is a snapshot. Check again after login. The job runs with a clean environment, without your shell proxy settings. If you rely on a proxy or custom runtime, use a manual service. For local renewal, the CLI directory and standard Homebrew and system paths must contain the required runtime.

## Restart forwarding

One managed service is supported per account. Use the same paths for all service commands. To stop it, run `t3pulse service uninstall`. This keeps configuration, credentials, subscriptions and pending work. To restart, uninstall and run `t3pulse service install` again. If an existing manual service is detected, continue managing it yourself or unregister it and move its definition aside before installing the managed one.

If you run [`t3pulse serve`](cli.md#serve) in a terminal, stop it with Ctrl+C and run it again instead. [Test a locked phone](diagnostics.md#check-phone-delivery) after the restart.

## macOS

The managed LaunchAgent `io.github.nouvenir.t3pulse` starts in the graphical login session. It stops at logout and has no dedicated stderr log. For local diagnostics, stop the managed service and run `t3pulse serve` in the foreground. The manual template below can keep a log.

**Manual alternative.** Edit the absolute paths in the [LaunchAgent](../deploy/launchd/local.t3pulse.plist), including `PATH`. Run `t3pulse doctor` first. Copy the edited file to `~/Library/LaunchAgents/local.t3pulse.plist` and run the following commands from your logged-in session.

```sh
plutil -lint "$HOME/Library/LaunchAgents/local.t3pulse.plist"
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/local.t3pulse.plist"
```

The agent runs at login. To stop it before reauthorizing, run `launchctl bootout "gui/$(id -u)/local.t3pulse"`. After login, run the bootstrap command again. Check `~/Library/Logs/t3pulse.log` for errors. If the agent exits unexpectedly, investigate and restart it with `launchctl kickstart "gui/$(id -u)/local.t3pulse"`.

## Linux

The managed systemd user unit is `t3pulse-managed.service`. Read local reports with `journalctl --user -u t3pulse-managed.service`. User services may stop after the last logout. The installer leaves account lingering unchanged.

**Manual alternative.** After setup and a successful health check, install the [user unit](../deploy/systemd/t3pulse.service) at `~/.config/systemd/user/t3pulse.service`. Check the binary path and the service’s `PATH` for the local T3 CLI and its runtime, then run `systemctl --user daemon-reload` and `systemctl --user enable --now t3pulse`. Check logs with `journalctl --user -u t3pulse`. Use `systemctl --user stop t3pulse` before a manual login and `systemctl --user start t3pulse` afterwards. A user service needs an active user manager.
