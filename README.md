# ![t3pulse](docs/assets/logo.svg)

**Mobile notifications for [T3 Code](https://t3.codes/).** Step away from your desk. Get notified on your phone when your coding agent needs approval, asks a question, finishes a task, or encounters an error.

t3pulse runs alongside T3 Code on macOS or Linux and sends alerts to your iPhone or Android phone through [ntfy](https://ntfy.sh/). Your T3 Code host can stay private. You approve requests in T3 Code.

**[Documentation](https://nouvenir.github.io/t3pulse/documentation.html)** · [Agent Setup](#set-up-with-an-ai-agent) · [Quick Start](https://nouvenir.github.io/t3pulse/quick-start.html) · [Releases](https://github.com/nouvenir/t3pulse/releases)

![Minimal shows “Approval needed”. Detailed shows “my-website · Codex” and “Approval needed · Add dark mode”.](docs/assets/notification-examples.png)

The same approval request in two modes. **Minimal** (left) shows only the event. [**Detailed**](docs/configuration.md#choose-lock-screen-content) (right) adds the project (`my-website`), provider (`Codex`), and thread title (`Add dark mode`).

## Features

- **Mobile notifications** · Receive alerts on iOS and Android through [ntfy](https://ntfy.sh/). Your T3 Code host can stay private.
- **Project subscriptions** · [Follow individual projects](docs/projects.md) or get all your alerts in one feed.
- **Smart filtering** · [Get notified only when your agent needs input](docs/preferences.md), such as an approval or an answer.
- **Deep links** · [Open the matching thread](docs/threads.md) from a detailed alert on a paired phone, then respond in T3 Code.
- **Privacy controls** · [Choose what appears on your lock screen](docs/configuration.md#choose-lock-screen-content) or [self-host ntfy](docs/self-hosting.md).

## Set up with an AI agent

Paste this prompt into a coding agent on the computer running T3 Code. [Read the setup guide](docs/agent-setup.md) to see what it will do.

```text
Install and configure t3pulse on this machine. Follow the guide at
https://github.com/nouvenir/t3pulse/blob/main/docs/agent-setup.md
```

## Quick start

Start T3 Code on your Mac or Linux machine. In a terminal under the same account, install t3pulse and start setup.

```sh
brew install nouvenir/tap/t3pulse
t3pulse init
```

1. Press Enter for **All projects**, grant read-only access, and copy the topic. Choose **y** to run in the background.
2. [Subscribe in ntfy](docs/quick-start.md#subscribe-on-your-phone) to the topic printed by setup. Anyone with this ntfy.sh topic can read or send alerts. Keep it private.
3. Lock your phone and send a test alert.

```sh
t3pulse test
```

Look for **Test notification** on the lock screen, then [check a real run](docs/quick-start.md#check-a-real-run).

No Docker or ntfy account is required. [Other installation options](docs/installation.md) are available without Homebrew. For self-hosting, see [ntfy with Compose](docs/self-hosting.md) or [t3pulse with Docker](docs/deployment.md#run-t3pulse-in-docker).

## Customize alerts

[Follow individual projects](docs/projects.md) · [Only alert me for input](docs/preferences.md) · [Open a thread on my phone](docs/threads.md)

## Reference and development

[CLI](docs/cli.md) · [Configuration](docs/configuration.md) · [Architecture](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)
