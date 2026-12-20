# First notification with t3pulse

Design for the next release. See the [implementation plan](plan.md) for milestones and acceptance checks. The [quick start](../../../README.md#run-it-on-the-t3-host) replaces the original token-only setup.

You start a run in T3 Code, step away and get a question on your phone. The goal is to get a first test alert on a phone within five minutes with T3 Code already running, without setting up T3 Connect or hosting another service.

## Install and authorize

Plan for a Homebrew tap and checksummed GitHub release archives for macOS and Linux. Keep source builds in the contributor guide. The [formula](../../../deploy/homebrew/t3pulse.rb.in) is still a template and the [release configuration](../../../.goreleaser.yaml) currently builds snapshots only.

The intended Homebrew flow after publication starts with `brew install revezie/tap/t3pulse` and `t3pulse init`. Initialization discovers the local T3 Code installation, obtains read-only access, writes the configuration and shows the user how to subscribe. If a configuration already exists, stop before creating a grant or changing any files.

At the end of interactive setup, offer to run t3pulse in the background. If the user declines, show how to run `t3pulse serve` in the foreground. Non-interactive setup leaves background operation off.

| Command | Expected behavior |
| --- | --- |
| `t3pulse service install` | Install and start a service for the current user. Leave an existing manual service intact. |
| `t3pulse service status` | Report whether the service is installed and running. |
| `t3pulse service uninstall` | Stop and remove the managed service. Preserve configuration, credentials and subscriptions. |

Use the existing [macOS LaunchAgent](../../../deploy/launchd/local.t3pulse.plist) and [Linux systemd user unit](../../../deploy/systemd/t3pulse.service) as the starting points. Describe the [login and logout behavior](../../deployment.md#macos) for each platform. Keep system-wide services and changes to account lingering outside setup.

## Choose a setup

The `t3pulse init` quick start defaults to [single-topic routing](../../../GLOSSARY.md). Authorize read-only access to T3 Code, subscribe to one random topic in the ntfy app and verify a test alert on the phone. No ntfy account is required. The [topic decision](../../adr/0001-single-topic-quick-start.md) explains the privacy trade-off.

Cover four paths in order of setup effort.

| Setup | What the user needs |
| --- | --- |
| Anonymous ntfy.sh | A phone with ntfy and the random topic names from setup |
| Reserved topics on ntfy.sh | An account with access controls, a publisher token and a reservation for each protected topic |
| Self-hosted ntfy | A server reachable from the phone over the local network or a VPN |
| Self-hosted ntfy with Cloudflare Tunnel | A public HTTPS route to ntfy while T3 Code stays private |

Receiving a notification and opening a thread have separate network requirements. A phone can receive an alert over cellular even when it has no route to T3 Code.

### Verify the first alert

At subscription time, ask the user to lock the phone and check a test alert before opening ntfy. Report server acceptance separately from phone delivery. A setup agent can report the first result and must leave the second unverified until the user confirms it.

For self-hosting, link to [phone delivery checks](../../deployment.md#check-phone-delivery) and flag the [iOS wake-up setting](https://docs.ntfy.sh/config/#ios-instant-notifications) during setup. Skip this server configuration hint for direct ntfy.sh subscriptions. At final acceptance, prompt the owner to [test Android with the upstream disabled and enabled](../../acceptance.md#android-with-and-without-the-ios-relay). Record both results before claiming device coverage.

## Choose what to subscribe to

The anonymous quick start includes current and future ordinary projects. It excludes Scratch and subagents, sends generic system alerts to the same topic and never publishes a directory.

### Routing choices

Choose the server, routing strategy and content level independently. Set `routing.strategy` to `single` or `per-project`. Keep the topic prefix and directory options under `routing`. Both strategies work with anonymous ntfy.sh, reserved topics and self-hosted servers.

Ask “Do you want one subscription for all projects or a separate subscription for each project?” Offer both choices on every server. Keep one subscription as the quick start default. Show the extra setup only when the user opts into per-project subscriptions.

| Per-project setup | When a new project appears | How to find its topic |
| --- | --- | --- |
| Public topics | Assign an independent random name. Send minimal alerts by default. | Look up the project locally with `t3pulse projects`. |
| Individually reserved topics | Wait for the user to assign a protected topic. Report the missing assignment locally and keep other projects running. | Show the assigned topic or the pending assignment locally. |
| Self-hosted with a protected prefix | Assign a stable topic under the prefix covered by the server's access rules. | Use the local list or opt into a directory on a protected topic. |

Per-project subscriptions work without broadcasting a directory. Keep the directory local by default on public servers. A directory sent to an unprotected topic would disclose all project names and subscription addresses at once. Apply the same protection requirements to Scratch and system alerts. Keep system diagnostics local if there is no suitable operator topic.

For example, a user has three [reserved topics](https://ntfy.sh/#pricing) assigned to three projects. A fourth project still appears in the local list. Its alerts stay off until the user assigns another protected topic. Never fall back to a public topic when a private assignment is missing. A successful publish with a token alone cannot establish who else can read the topic.

## Preserve subscriptions on upgrade

Use one configuration model for new and upgraded installations. Migrate existing private deployments once to `per-project` routing. Move `ntfy.topicPrefix` to `routing.topicPrefix` and preserve directory publication with `routing.directory`. Keep the [existing topic assignments](../2026-12-19-t3pulse/spec.md#project-discovery) across restarts and project renames. Preserve existing inclusion rules, operator and directory destinations, and `all` and `detailed` behavior for existing private deployments.

### Confirm the destination before migration

The [legacy state](../../../internal/bridge/state.go) records the T3 environment and topic prefix but has no record of the previous ntfy server. Show the effective destination and routing changes locally before sending any request to ntfy. Ask the operator to confirm that this is the original server. Keep unattended processes stopped with an actionable diagnostic until the destination is confirmed.

On confirmation, back up the existing files privately and bind the installation to that destination. If the operator is switching servers, create a separate setup with fresh authorization for that server. Keep the old token, topic mappings and pending deliveries with the original server. Reject later destination mismatches before any ntfy request, including health checks.

## Choose what appears on the phone

| Content level | Example title | Example body | Thread link |
| --- | --- | --- | --- |
| `minimal` | t3pulse | Approval needed | Omitted |
| `detailed` | portal · Codex | Approval needed · Fix authentication | Only when validated |

Default to `minimal` on public topics and `detailed` on private deployments. Warn before enabling detailed alerts on a public topic. Use a long random topic name for anonymous subscriptions. Keep prompts, commands, request bodies and credentials out of both levels. A user-provided title can still disclose sensitive information.

## Choose when to get interrupted

| Notification preference | Approvals and questions | Failures | Completions |
| --- | --- | --- | --- |
| `all` (default) | Yes | Yes | Yes |
| `action-required` | Yes | Yes | No |
| `input-only` | Yes | No | No |

Set `notifications.preference` and `notifications.content` independently for the entire bridge. Each phone can still mute its own subscriptions.

Keep the current checks for resolved requests and superseded completions. Skip automatic muting based on thread presence. If two people subscribe to a project, withholding a notification while one person reads the thread also silences the other person's phone.

Evaluate message source filtering separately. The [timeline item](https://github.com/pingdotgg/t3code/blob/v0.1.16/packages/contracts/src/orchestratorMcp.ts#L543-L561) can include both a nullable source and message text. The [source values](https://github.com/pingdotgg/t3code/blob/v0.1.16/packages/contracts/src/orchestrationV2.ts#L102-L112) distinguish web from mobile, but a phone can also run a browser. A message sent from a computer tells us nothing about where the sender is when the run finishes.

## Give each reader an entry point

1. Start the README with a sample alert and the shortest path to receiving it. Link to installation, deployment choices, configuration, notification behavior and troubleshooting.
2. Give setup agents a dedicated guide and a prompt users can copy. Support `t3pulse init --ntfy-url https://ntfy.sh --non-interactive` and `t3pulse doctor --json`. The agent discovers the installation, configures the bridge and runs diagnostics. The user chooses the privacy level, grants access where needed and confirms receipt on the phone. Distinguish a successful health check from permission to publish and actual delivery.
3. Keep [AGENTS.md](../../../AGENTS.md) for contributors. Use the [glossary](../../../GLOSSARY.md) for shared terms.

## Visual identity

Use [Pulse](pulse.svg) with the [t3pulse wordmark](wordmark.svg) for the [README logo](logo.svg). The gap through the T draws a pulse in a single color. Check it at 16, 24 and 32 pixels on both GitHub themes. [Signal](signal.svg) and [Beacon](beacon.svg) remain design studies.

## Release checks

1. Upgrade a fixture with the previous configuration and state. Verify that cancellation leaves files untouched, a renamed project keeps its topic, and switching servers sends no requests with old credentials or pending deliveries.
2. Capture requests on a test server for both routing choices. Check topic names, headers, bodies and click destinations for leaks. Cover new projects, missing reservations, Scratch, subagents, system alerts and every notification preference, including after a restart.
3. Run setup as a person and as an agent. Verify the JSON diagnostics redact credentials and anonymous topic names. Check foreground operation and the opt-in service lifecycle on macOS and Linux.
4. Build and unpack checksummed archives on both platforms. Check the formula, README assets and linked guides from a clean installation.
5. Use synthetic data for the [phone checks](../../acceptance.md#owner-device-checks). Time the first alert on each supported mobile platform. Record receipt and thread opening separately.

This release prepares distribution. Publishing the repository, release archives and tap is a separate decision. Defer the website, additional notification services, message source experiments and automatic muting based on thread presence.

## User stories and test boundaries

1. As a first-time user, I want to authorize T3 once and receive a test on my phone without running another server.
2. As a public topic subscriber, I want the default alert to reveal only the type of event.
3. As a project subscriber, I want to keep my subscription after a rename, a restart or a configuration migration.
4. As an operator, I want to preview the destination and preserve a private backup before upgrading.
5. As a user with limited reservations, I want to see which projects still need a topic without exposing them publicly.
6. As a shared-server user, I want to keep receiving alerts when a different subscriber is viewing the thread.
7. As an agent-assisted installer, I want diagnostics that leave secrets and phone confirmation under my control.
8. As a desktop user, I want optional background operation that I can remove without losing my setup.

Use the CLI to observe setup, migration, diagnostics and service management. Use a synthetic T3 source and a loopback HTTP receiver to observe actual routing, redaction and retries. Exercise recovery by restarting with a copied fixture. These checks cannot prove OS session behavior, external server permissions or actual mobile delivery. Reserve those for the corresponding host and device checks.
