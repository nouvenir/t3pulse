# Configure alerts

Run [`t3pulse init`](../README.md#run-it-on-the-t3-host) once. Edit the generated YAML, keeping the other fields intact. The [version 2 sample](../deploy/config.example.yml) shows a self-hosted installation with protected project topics. It cannot create the subscription state.

Run `t3pulse init --help` for initial settings. After edits, [restart forwarding](deployment.md#background-services). Each bridge uses one T3 environment and one ntfy destination.

## Choose when to hear from T3

Set `notifications.preference` in the file or use `--preference` during setup.

| Preference | Alerts |
| --- | --- |
| `all` (default) | Approvals, questions, failures and completions |
| `action-required` | Approvals, questions and failures |
| `input-only` | Approvals and questions |

A question that has already been answered stays silent. A recovered request of unknown type says **Needs input**. Failures go out immediately. By default a completion waits 10 seconds. A newer run or a pending input request suppresses it. Cancelled runs stay silent. Test messages and system alerts are independent of the preference.

These settings apply to all subscribers. t3pulse cannot reliably tell who is still reading a thread. Starting a run on a computer or staying on the page on a phone does not mute it. Mute a subscription on one phone in ntfy to leave other subscribers unaffected.

## Choose lock-screen content

- `minimal` (default for random topics) shows **t3pulse** and **Approval needed**.
- `detailed` (default for reserved and prefix setups) can show **portal · Codex** and **Approval needed · Fix authentication**, with a link when the destination matches the T3 environment.

Set `notifications.content` or use `--content`. The bridge omits prompts, command bodies and credentials. Keep sensitive text out of titles. Detailed public alerts require explicit acceptance at setup, `--allow-public-details` for unattended setup, or `notifications.allowPublicDetails: true` in the file. Anyone who learns the topic could see this metadata. A publisher token alone proves nothing about reader permissions.

## Choose subscriptions

Set `routing.strategy` to `single` (default) or `per-project`. Both work with all [deployment choices](deployment.md). Run `t3pulse projects` privately to see subscription names.

| `routing.allocation` | One feed | Per project |
| --- | --- | --- |
| `random` | One random topic | Independent random topics for new projects |
| `reserved` | Your `routing.singleTopic` | [Explicit assignments](#assign-reserved-topics) |
| `prefix` | One random topic under the prefix | Stable names such as `t3-portal-a3f2` under a protected prefix |

**One feed** includes future projects and system alerts. Subscribe once and run `t3pulse test` without arguments.

**Per project** requires a running bridge to discover projects. Start forwarding, run `t3pulse projects` in another terminal, subscribe to a listed topic and run `t3pulse test TOPIC` with that name. Mind shell history on public topics. Each project keeps its topic through renames and restarts. A new project with the same title gets a different identity.

With `prefix`, subscribe to `t3-system` for operator alerts. Set `routing.directory: true` or pass `--directory` at setup to publish project directories. The examples use `routing.topicPrefix: t3`. Protect both directory topics before starting the bridge. They reveal all active project names and topics even with minimal alerts.

**Choose one directory on each phone**

- **iPhone or manual setup.** Subscribe to `t3-projects`. Find the latest message titled with the project name. Copy its entire body, for example `t3-portal-a3f2`, and paste it as a new topic on the same server.
- **Android.** Subscribe to `t3-projects-android` and tap **Subscribe** under a project. The [ntfy link](https://docs.ntfy.sh/subscribe/phone/#ntfy-links) opens the topic and names a new subscription after the project. You can also copy the body. Existing subscriptions keep their display names.

The bridge publishes to `ntfy.url`. For Android links it uses the same origin if it is a non-loopback HTTPS address. If your phones use a different address for the same ntfy server, set `ntfy.subscriptionUrl` or pass `--subscription-url` to `init`. Use an HTTPS origin without a path, trailing slash, credentials, query or fragment. For example, when a tunnel forwards to the local server, keep the existing credentials and set these two fields under `ntfy`:

```yaml
ntfy:
  url: http://127.0.0.1:8080
  subscriptionUrl: https://notify.example.com
```

An invalid override stops startup. Without a usable phone address, the plain directory continues and the Android directory stays disabled. Run `t3pulse doctor` privately to check the chosen address and its source. The bridge cannot check phone reachability. The JSON report omits addresses.

Each directory publishes one minimum-priority message per active project on first use and every 24 hours after the previous full pass finishes. New, restored and renamed projects appear on discovery without resetting that clock. Archived projects stop appearing in new messages. History can contain duplicates and stale entries. Use `t3pulse projects` to check the current list.

To check thread links, tap a detailed alert for a real thread on a phone paired with the T3 environment. Directory messages and `t3pulse test` alerts have no thread link.

Random and reserved per-project setups keep the directory and system reports local. Check [service diagnostics](deployment.md#troubleshooting) for outages and expiring access.

### Assign reserved topics

1. Reserve one protected topic for each project you want to follow. Check read and write permissions on the server.
2. Start forwarding with `--allocation reserved --strategy per-project` selected at setup. Run `t3pulse projects` locally to find project IDs. An unassigned project stays silent. The others keep working.
3. Add the mapping under the existing `routing` key. Replace both example IDs and names. Use unique, case-sensitive names of 1 to 64 ASCII letters, digits, underscores or hyphens that the server accepts.

   ```yaml
   routing:
     allocation: reserved
     strategy: per-project
     assignments:
       project-id-a: team_a
       project-id-b: team_b
   ```

4. Restart forwarding. Subscribe to your assigned topics and test one. A fourth project with only three reservations must wait for another reservation.

Keep saved assignments, even for archived projects. Never reuse a topic for a different project. Correct a saved mapping or change a saved single reservation by creating a [separate setup](upgrade.md#recover-safely).

### Switch strategies

Change only `routing.strategy` and restart. Turn off the directory before selecting `single`. For reserved topics keep existing assignments and supply a unique `routing.singleTopic` for single mode. Do not add project assignments until those projects appear in per-project mode.

Until restart, `doctor` reports a pending change and `projects` and `test` refuse to use the proposed routes. Existing subscriptions are retained if you switch back. Pending alerts keep their original destination while newly muted completions and failures are dropped. Content is evaluated at delivery. Changing the server, allocation, environment or prefix requires a separate setup.

## Files and overrides

| File | Purpose |
| --- | --- |
| `~/.config/t3pulse/config.yml` | Version 2 settings. Override the path with `T3PULSE_CONFIG`. |
| `~/.local/state/t3pulse/state.json` | Private topic assignments, project labels, destination, pending alerts and cursors. |
| `~/.local/state/t3pulse/session.json` | T3 read-only grant. Keep private. |

`T3PULSE_DATA_DIR` changes the directory for both state files and the writer lock. Use private directories (0700), regular files (0600) and absolute paths without `~` in YAML. Back up the files together while stopped.

For foreground or manual services, the following environment variables override YAML. Each suffix below starts with `T3PULSE_`. [Managed services](deployment.md#background-services) accept only the config and data path variables at installation.

| Settings | Suffixes and constraints |
| --- | --- |
| `t3.url`, `cli`, `baseDir` | `T3_URL`, `T3_CLI`, `T3_BASE_DIR`. Local mode uses the runtime's `127.0.0.1` origin with explicit port and `/mcp`. Both paths must be absolute. |
| Migrated manual T3 only | `ENVIRONMENT` and `SCRATCH_ROOT` correspond to top-level `environment` and `scratchRoot`. Omit CLI and base directory in this mode. |
| `ntfy.url`, `routing.topicPrefix` | `NTFY_URL` and `TOPIC_PREFIX` must match saved state. Use an origin without a trailing slash, credentials, query, path or fragment. Use HTTPS off loopback. |
| `notifications.language` | `LANGUAGE` selects `en` or `zh` for notifications. CLI text stays in English. |
| `completionDelay`, `maxReplayAge` under `notifications` | `COMPLETION_DELAY` and `MAX_REPLAY_AGE` use Go durations. Defaults are `10s` and `5m`. Delay must be nonnegative. Replay must exceed delay and be at most `24h`. |
| `includeScratch`, `includeSubagents` under `notifications` | `INCLUDE_SCRATCH` and `INCLUDE_SUBAGENTS` are booleans. Both default to false on new installs. Scratch can contain any user's threads. |

### Publisher credentials

For anonymous publishing keep `ntfy.anonymous: true` and unset both token variables, including empty ones. For new authenticated setups, pass `--token-file` with an absolute path and choose either `--allocation reserved` or `--allocation prefix`. Set `ntfy.anonymous: false` for those setups.

Use a private `ntfy.tokenFile`. A migrated setup without that field can use either `T3PULSE_NTFY_TOKEN` or `T3PULSE_NTFY_TOKEN_FILE`. A bearer alongside a file, both variables together, or a different file override conflicts. Unset unused variables. To rotate a token, issue a replacement, update the file, restart, test and revoke the old token.

## Recovery after downtime

On first start t3pulse checks pending requests and skips old run results. After an outage it checks current waits and recent run results within the replay window. Gaps in event history can lose intermediate transitions.

- If T3 is unreachable, t3pulse keeps trying to reconnect. If T3 access expires or is revoked, `serve` exits. Run [`t3pulse login`](deployment.md#renew-t3-access) and restart forwarding.
- If ntfy is unreachable or rejects the publisher's credentials, t3pulse retries with backoff while the alert is still relevant. Check the [publisher credentials](#publisher-credentials) if ntfy keeps returning `401` or `403`.

A crash after ntfy accepts a message but before t3pulse saves the acknowledgement can cause a duplicate. See [troubleshooting](deployment.md#troubleshooting).
