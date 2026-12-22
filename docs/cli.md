# Command reference

Run `t3pulse --help` (or `-h`) for the command list. Use [the same account and paths](configuration.md#files-and-overrides) as the running bridge.

## init

`t3pulse init` creates a new installation. It asks for read-only T3 access, saves the subscription state and offers to start a background service. [Set up your first phone](quick-start.md) or [automate setup](installation.md#unattended-setup). Use `t3pulse init --help` to list options.

| Option | Effect |
| --- | --- |
| `--ntfy-url URL` | Set the server origin. Defaults to `https://ntfy.sh`. |
| `--subscription-url URL` | Set the [phone-facing HTTPS origin](configuration.md#set-the-phone-address) for Android subscription links. Publishing still uses `--ntfy-url`. |
| `--non-interactive` | Grant access without a prompt. Requires an explicit URL. Leaves background operation off. |
| `--strategy single` or `per-project` | Choose [one feed or separate subscriptions](configuration.md#choose-subscriptions). Defaults to `single`. |
| `--allocation random`, `reserved` or `prefix` | Choose how topics are assigned. Defaults to `random`. |
| `--token-file PATH` | Supply a private absolute [publisher token path](configuration.md#publisher-credentials) for reserved or prefix allocation. |
| `--topic NAME` | Set the [reserved single topic](deployment.md#reserved-topics-on-ntfysh). |
| `--topic-prefix NAME` | Set the protected prefix. Defaults to `t3`. |
| `--directory` | Enable the [project directory](projects.md#enable-the-project-directory) with `--strategy per-project --allocation prefix`. |
| `--content minimal` or `detailed` | Choose [lock-screen content](configuration.md#choose-lock-screen-content). |
| `--allow-public-details` | Accept exposing detailed metadata on public topics during unattended setup. |
| `--preference all`, `action-required` or `input-only` | Select [events](configuration.md#choose-when-to-hear-from-t3). Defaults to `all`. |

## serve

`t3pulse serve` forwards events until stopped. Press Ctrl+C to stop. Run one writer per data directory. See [background services](background.md).

## projects

`t3pulse projects` prints private topic information. For separate feeds, start forwarding first so the bridge can discover projects. The output includes each enabled [project directory](concepts.md#project-directory). Keep the output out of logs and issue reports.

## test

`t3pulse test` sends a test alert to the single feed. For separate subscriptions, use `t3pulse test TOPIC` with an assigned topic. Watch for shell history. [Check the locked phone](quick-start.md#verify-delivery) after ntfy accepts the message.

## doctor

`t3pulse doctor` checks connectivity without sending an alert. When directories are on, the text report shows the publish URL and the [phone address](configuration.md#set-the-phone-address). The source is `inherited` or `explicit`. An unavailable address disables the Android directory. Use `t3pulse doctor --json` for machine-readable results without the addresses. A successful probe cannot confirm publish permission or phone delivery.

## service

Use a stable binary path. Stop any foreground bridge before installing the service. See [platform requirements](background.md).

| Command | Effect |
| --- | --- |
| `t3pulse service install` | Start the managed service and request startup at login. |
| `t3pulse service status` | Inspect the current service state. |
| `t3pulse service uninstall` | Remove the managed service and keep the saved installation. |

## login

`t3pulse login` renews access for an existing installation. Stop forwarding first. [Renew T3 access](diagnostics.md#renew-t3-access) explains grant overlap and revocation.

## migrate

For a new installation, use [`t3pulse init`](#init). If t3pulse reports `legacy configuration`, stop forwarding, [back up your files](recovery.md#back-up-the-bridge) and keep forwarding stopped while you run `t3pulse migrate`.
