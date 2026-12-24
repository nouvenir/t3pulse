# Set up with an AI agent

Paste this prompt into your coding agent on the Mac or Linux host running T3 Code. No repository checkout is required.

```text
Install and configure t3pulse on this machine. Follow the guide at
https://github.com/nouvenir/t3pulse/blob/main/docs/agent-setup.md
```

Keep your phone nearby. You will subscribe in ntfy and confirm delivery on the lock screen.

## Instructions for the agent

Keep topics, tokens and session contents out of chat, logs and command history. Have the user run commands that print topics in a private terminal.

### Check the host

1. Confirm the current account runs T3 Code and [check the T3 CLI](installation.md#check-t3-code). If T3 Code is stopped, ask the user to start it.
2. Check for an existing executable and [configuration and state files](configuration.md#files-and-overrides), including path overrides. If the executable is missing, run `brew install nouvenir/tap/t3pulse` and verify `t3pulse --help`. If Homebrew is unavailable, offer the [release archive](installation.md#from-a-release-archive). Preserve existing files.
3. For an existing installation, skip initialization. If files are incomplete, stop and follow [setup troubleshooting](diagnostics.md#troubleshooting). Keep existing server, subscriptions and service settings.

### Initialize a fresh installation

Explain that one random public ntfy.sh topic covers all projects with minimal alerts. Anyone with the topic can read or send messages. Ask for consent to use that server and grant read-only T3 access. If the user needs access controls, stop and [choose a protected server](deployment.md) together.

Once approved, run [unattended setup](installation.md#unattended-setup). This leaves background forwarding off.

### Verify delivery

1. Run [`t3pulse doctor --json`](cli.md#doctor). If a check fails, [diagnose it](diagnostics.md) before continuing.
2. For a new setup, have the user run `t3pulse projects` privately and [subscribe on their phone](quick-start.md#subscribe-on-your-phone). For existing per-project feeds, use the [project subscription guide](projects.md).
3. Ask the user to lock the phone. With permission, run [`t3pulse test`](cli.md#test) for a single feed. For per-project feeds, have the user run the test privately with their chosen topic. Ask whether the alert appeared before opening ntfy.
4. Check whether forwarding is already running. Leave an existing forwarder alone. Otherwise, ask before [installing the background service](background.md#install-the-service). If declined, guide the user through [foreground forwarding](quick-start.md#start-forwarding).
5. Have the user [finish a real run](quick-start.md#check-a-real-run) in a subscribed project. Report the test alert and real completion separately. Mark phone delivery unverified until the user confirms it.
