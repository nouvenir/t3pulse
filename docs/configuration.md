# Configuration reference

Run [`t3pulse init`](cli.md#init) once. Edit the generated YAML, keeping the other fields intact. Keep `version: 2` in the file. The [sample config](../deploy/config.example.yml) shows a self-hosted installation with protected project topics. It cannot create the subscription state.

Run `t3pulse init --help` for initial settings. After edits, [restart forwarding](background.md#restart-forwarding). Each bridge uses one T3 environment and one ntfy destination.

## Choose when to hear from T3

Set `notifications.preference` in the file or use `--preference` during setup.

| Preference | Alerts |
| --- | --- |
| `all` (default) | Approvals, questions, failures and completions |
| `action-required` | Approvals, questions and failures |
| `input-only` | Approvals and questions |

A question that has already been answered stays silent. A recovered request of unknown type says **Needs input**. Enabled failure alerts go out immediately. By default a completion waits 10 seconds. A newer run or a pending input request suppresses it. Cancelled runs stay silent. Test messages and system alerts are independent of the preference.

These settings apply to all subscribers. t3pulse cannot reliably tell who is still reading a thread. Starting a run on a computer or staying on the page on a phone does not mute it. Mute a subscription on one phone in ntfy to leave other subscribers unaffected.

## Choose lock-screen content

- `minimal` (default for random topics) shows **t3pulse** and **Approval needed**.
- `detailed` (default for reserved and prefix setups) can show **portal · Codex** and **Approval needed · Fix authentication**, with a link when the destination matches the T3 environment.

Set `notifications.content` or use `--content`. The bridge omits prompts, command bodies and credentials. Keep sensitive text out of titles. For detailed public alerts, accept the warning during setup. In unattended mode, pass `--allow-public-details`. For an existing config, set `notifications.allowPublicDetails: true` only if you accept the risk. Anyone who learns the topic could see this metadata. A publisher token alone proves nothing about reader permissions.

## Choose subscriptions

Set `routing.strategy` to `single` (default) or `per-project`. Both work with all [deployment choices](deployment.md). Run `t3pulse projects` privately to see subscription names.

| `routing.allocation` | One feed | Per project |
| --- | --- | --- |
| `random` | One random topic | Independent random topics for new projects |
| `reserved` | Your `routing.singleTopic` | [Explicit assignments](#assign-reserved-topics) |
| `prefix` | One random topic under the prefix | Stable names such as `t3-portal-a3f2` under a protected prefix |

**One feed** includes future projects and system alerts. Subscribe once and run `t3pulse test` without arguments.

For separate feeds, [follow individual projects](projects.md). With a protected prefix, set `routing.directory: true` to [enable the project directory](projects.md#enable-the-project-directory). It defaults to `false` on new installations.

## Set the phone address

The bridge always publishes to `ntfy.url`. Android subscription links need the HTTPS address of **the same server** as reached by the phone.

| How the bridge reaches ntfy | What to configure |
| --- | --- |
| The same non-loopback HTTPS address as the phone | Omit `ntfy.subscriptionUrl` to inherit `ntfy.url`. |
| A local port or a different address behind a tunnel | Set `ntfy.subscriptionUrl` in the config or pass [`--subscription-url`](cli.md#init) during setup. |
| Loopback only, with no phone address configured | The bridge publishes only the plain directory. Android users can subscribe manually. |

For example, if the bridge publishes locally and phones use a tunnel, edit these fields under the existing `ntfy` key. Keep your credentials and other fields.

```yaml
ntfy:
  url: http://127.0.0.1:8080
  subscriptionUrl: https://notify.example.com
```

Use your server's HTTPS origin, including the port if needed. Omit credentials, paths, a trailing slash, queries and fragments. A protected directory cannot use `ntfy.sh` as its phone address. An empty or invalid override stops startup. Remove the key to restore inheritance.

After restarting, run [`t3pulse doctor`](cli.md#doctor) privately. Look for `Android directory enabled.` and check the subscription URL. If it says `unavailable`, set the phone address or use the plain directory. Verify the address from the phone itself.

## Assign reserved topics

1. Reserve one protected topic for each project you want to follow. Check read and write permissions on the server.
2. Start forwarding with `--allocation reserved --strategy per-project` selected at setup. Run `t3pulse projects` locally to find project IDs. An unassigned project stays silent. The others keep working.
3. Set `routing.assignments` under the existing `routing` key. Replace both example IDs and names. Use unique, case-sensitive names of 1 to 64 ASCII letters, digits, underscores or hyphens that the server accepts.

   ```yaml
   routing:
     allocation: reserved
     strategy: per-project
     assignments:
       project-id-a: team_a
       project-id-b: team_b
   ```

4. Restart forwarding. Subscribe to your assigned topics and test one. A fourth project with only three reservations must wait for another reservation.

Keep saved assignments, even for archived projects. Never reuse a topic for a different project. Correct a saved mapping or change a saved single reservation by creating a [separate setup](recovery.md#start-a-separate-setup).

## Switch strategies

Change only `routing.strategy` and restart. Turn off the directory before selecting `single`. For reserved topics keep existing assignments and supply a unique `routing.singleTopic` for single mode. Do not add project assignments until those projects appear in per-project mode.

Until restart, `doctor` reports a pending change and `projects` and `test` refuse to use the proposed routes. Existing subscriptions are retained if you switch back. Pending alerts keep their original destination while newly muted completions and failures are dropped. Content is evaluated at delivery. Changing the server, allocation, environment or prefix requires a separate setup.

## Files and overrides

| File | Purpose |
| --- | --- |
| `~/.config/t3pulse/config.yml` | Bridge settings. Override the path with `T3PULSE_CONFIG`. |
| `~/.local/state/t3pulse/state.json` | Private topic assignments, project labels, destination, pending alerts and cursors. |
| `~/.local/state/t3pulse/session.json` | T3 read-only grant. Keep private. |

`T3PULSE_DATA_DIR` changes the directory for both state files and the writer lock. Use private directories (0700), regular files (0600) and absolute paths without `~` in YAML. See [Backup and recovery](recovery.md).

The local T3 CLI supplies the environment and Scratch location. Leave the top-level `environment` and `scratchRoot` keys unset.

For foreground or manual services, the following environment variables override YAML. Each suffix below starts with `T3PULSE_`. [Managed services](background.md) accept only the config and data path variables at installation.

| Settings | Suffixes and constraints |
| --- | --- |
| `t3.url`, `t3.cli`, `t3.baseDir` | `T3_URL`, `T3_CLI`, `T3_BASE_DIR`. Local mode uses the runtime's `127.0.0.1` origin with explicit port and `/mcp`. Both paths must be absolute. |
| `ntfy.url`, `routing.topicPrefix` | `NTFY_URL` and `TOPIC_PREFIX` must match saved state. Use an origin without a trailing slash, credentials, query, path or fragment. Use HTTPS off loopback. |
| `notifications.language` | `LANGUAGE` selects `en` or `zh` for notifications. CLI text stays in English. |
| `notifications.completionDelay`, `notifications.maxReplayAge` | `COMPLETION_DELAY` and `MAX_REPLAY_AGE` use Go durations. Defaults are `10s` and `5m`. Delay must be nonnegative. Replay must exceed delay and be at most `24h`. |
| `notifications.includeScratch`, `notifications.includeSubagents` | `INCLUDE_SCRATCH` and `INCLUDE_SUBAGENTS` are booleans. Both default to false on new installs. Scratch can contain any user's threads. |

### Publisher credentials

For anonymous publishing keep `ntfy.anonymous: true` and unset both token variables, including empty ones. For new authenticated setups, pass `--token-file` with an absolute path and choose either `--allocation reserved` or `--allocation prefix`. Set `ntfy.anonymous: false` for those setups.

Use a private `ntfy.tokenFile`. For a foreground process without that field, set either `T3PULSE_NTFY_TOKEN` or `T3PULSE_NTFY_TOKEN_FILE`. A bearer alongside a file, both variables together, or a different file override conflicts. Unset unused variables. To rotate a token, issue a replacement, update the file, restart, test and revoke the old token.

## Recovery after downtime

On first start t3pulse checks pending requests and skips old run results. After an outage it checks current waits and recent run results within the replay window. Gaps in event history can lose intermediate transitions.

- If T3 is unreachable, t3pulse keeps trying to reconnect. If T3 access expires or is revoked, `serve` exits. Run [`t3pulse login`](diagnostics.md#renew-t3-access) and restart forwarding.
- If ntfy is unreachable or rejects the publisher's credentials, t3pulse retries with backoff while the alert is still relevant. Check the [publisher credentials](#publisher-credentials) if ntfy keeps returning `401` or `403`.

A crash after ntfy accepts a message but before t3pulse saves the acknowledgement can cause a duplicate. See [troubleshooting](diagnostics.md#troubleshooting).
