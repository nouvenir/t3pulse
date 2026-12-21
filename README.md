# ![t3pulse](docs/assets/logo.svg)

**Know when [T3 Code](https://t3.codes/) needs you.** Get an alert on iPhone or Android when a run needs approval, asks a question, finishes or fails.

t3pulse runs alongside T3 Code on macOS or Linux. It reads events and sends alerts through [ntfy](https://ntfy.sh/). You approve requests in T3 Code. Your T3 host can stay private.

**[Get your first alert](docs/quick-start.md)** · [Choose a server](docs/deployment.md) · [Troubleshoot delivery](docs/diagnostics.md)

![Minimal approval alert on iPhone and detailed completion alert on Android](docs/assets/notification-examples.png)

*The quick start uses **Minimal** (left) on both platforms. [**Detailed**](docs/configuration.md#choose-lock-screen-content) (right) adds project and thread titles.*

## Install

Until the Homebrew tap is published, [build from source](docs/installation.md#from-source). Once available, install on the computer running T3 Code.

```sh
brew install revezie/tap/t3pulse
```

[Connect your phone and verify a real alert](docs/quick-start.md#set-up-the-host)

## Customize alerts

[Follow individual projects](docs/projects.md) · [Only alert me for input](docs/preferences.md) · [Open a thread on my phone](docs/threads.md)

## Reference and development

[CLI](docs/cli.md) · [Configuration](docs/configuration.md) · [Architecture](docs/architecture.md) · [Contributing](CONTRIBUTING.md) · [MIT license](LICENSE)
