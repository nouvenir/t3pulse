# t3pulse

Original self-hosted design · 2026-12-19 · [Implementation plan](plan.md)

The [onboarding design](../2026-12-19-open-source-onboarding/spec.md#choose-what-to-subscribe-to) supersedes the setup and routing defaults below.

Two people share one T3 Code instance. Each wants alerts for a different set of projects, even when both use the same directories. Each person subscribes to the projects they want in ntfy. Adding a project requires no server configuration.

## What happens on the phone

1. Subscribe to `t3-projects` on the household's ntfy server.
2. Find `portal` in the latest directory and enter `t3-portal-a3f2` in ntfy. This works on both iOS and Android without a subscription deep link.
3. When a run needs approval, ntfy shows **portal · Codex** and **Approval needed · Fix authentication middleware**. Tap the alert to open the thread in T3 Code. Approve or reply there.
4. Rename the project to `customer-portal`. The next alert shows the new name. The phone stays subscribed to `t3-portal-a3f2`.

The home server stays on. Receiving an alert away from home works with Tailscale off. Opening the thread still requires a route to the host, typically LAN at home or Tailscale away. T3 Connect stays off.

## Deployment and trust

```text
Private host
  T3 Code /mcp  ── read-only events and metadata ──>  t3pulse
                                                        │ publish
                                                        ▼
                                                 private ntfy origin
                                                        │
                  phones <── HTTPS ── Cloudflare Tunnel ─┘

  phones ── LAN or Tailscale ──> T3 Code
```

**Q1 · Shared access.** The household trusts each member to read any project topic. Subscriptions control which alerts a person sees. Anyone with project read access can deliberately subscribe to another project. T3 events do not reliably identify a human owner. There is no user directory or per-person routing in t3pulse.

**Q5 · Network.** Publish only ntfy through a [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/). Keep T3 Code, its MCP endpoint and the publisher private. Use the same HTTPS hostname on both phones. For LAN delivery at home, local DNS can resolve that name to a trusted HTTPS endpoint on the LAN. T3 Code handles its own [route selection](https://t3.codes/docs/remote-access).

Configure [ntfy access control](https://docs.ntfy.sh/config/#access-control) with authentication, default deny, a publish-only identity for t3pulse and individual read-only phone accounts. Grant the operator access to the system topic. A wildcard over `t3-*` also matches `t3-system`. Test that policy explicitly. Do not put interactive browser sign-in in front of the mobile API.

Enable [iOS instant notifications](https://docs.ntfy.sh/config/#ios-instant-notifications) with `upstream-base-url: https://ntfy.sh`. The upstream service forwards a wake-up through Firebase and APNs. The iPhone fetches the message from the configured server. [Android clients](https://docs.ntfy.sh/subscribe/phone/) connect to the self-hosted server. Both need a working network. Cloudflare terminates TLS on the public route and can see notification content. No end-to-end encryption is assumed.

## Project discovery

**Q2 · Manual subscription.** The directory lists current project names and exact topic strings. Users can copy or type them. A new project never subscribes anyone automatically.

**Q6 · Stable topics.** Key the local JSON mapping by environment and full project ID. On first discovery, derive a lowercase ASCII slug from the name and append a short deterministic ID suffix. Start with four hex digits and extend on collision. Use `project` for an empty slug, trim the slug to fit [ntfy's topic rules](https://docs.ntfy.sh/publish/#picking-a-topic) and reserve the service topic names. Persist the assignment atomically before advertising or using it. Keep old assignments so a different project cannot inherit subscribers.

For example, two projects named `portal` might get `t3-portal-a3f2` and `t3-portal-f7c2`. A [T3 rename](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/project/ProjectService.ts#L678-L704) preserves the project ID. Only the directory label and notification title change. Back up the mapping. Losing it can break subscriptions after a rename.

**Q7 · Directory updates.** Page through [`t3_project_list`](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/mcp/toolkits/project/handlers.ts#L827-L836) on startup, on a timer and on an unknown project ID. Replace the directory only after a complete successful scan. Exclude archived and deleted projects. Publish a full, sorted directory to `t3-projects` at minimum priority on change and periodically for new subscribers. Split long directories into numbered parts at row boundaries. Keep ntfy's cache retention longer than the republication interval.

**Q8 · Scratch.** Route T3's shared Scratch project to `t3-scratch`. Identify it by its [managed workspace root](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/project/ManagedProjectFolders.ts#L328-L374) and remember its ID. Never infer ownership from a directory or classify Scratch by the mutable title “No project”. Label it as shared in the directory. Anyone subscribing can see both people's Scratch titles. Skip unidentifiable projects and surface a diagnostic rather than guessing a destination.

## When to notify

**Q3 · Events.** Use the external [MCP Events extension](https://t3.codes/docs/outside-agents) on one environment. Stream each of the three [thread event types](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/milestones/MilestoneEvents.ts#L52-L74) below. Omit `projectIds` to include future projects. An empty array matches none. Exclude subagent children by default.

| Event | Action |
| --- | --- |
| `thread.needs_input` | Send an approval or question alert immediately, based on the request kind. |
| `thread.input_resolved` | Suppress any unsent alert for that request. Send no new alert. |
| `thread.run_settled` with `failed` | Send a failure alert immediately. |
| `thread.run_settled` with `completed` | Wait 10 seconds. Send only if that run is still the latest, its effective status is completed and no input is pending. |
| `interrupted` or `cancelled` | Stay silent. |

A run can finish while the thread waits on other work. Recheck the [effective thread status](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/mcp/OrchestratorMcpService.ts#L1088-L1137) before publishing a completion. Use a bounded retry if status is temporarily unavailable. Never infer success from silence. A later wake-up can still start another run.

**Q4 · Payload.** Allow only current project name, agent label, thread title, localized status and a validated thread destination. Read the minimum metadata needed. Never forward a raw MCP response, prompt, command, approval body, error detail, filesystem path or credential. Titles can contain sensitive text and may appear on the lock screen. Sanitize control characters and bound message sizes. If a label is missing, use a generic label.

**Q9 · Presence.** Send alerts even if a desktop or browser is active. Each device controls muting. Shared activity cannot establish which person is at the keyboard.

**Q19 · Language.** Default to English. Support Chinese through server configuration. Localize fixed messages and preserve user-provided names and titles. A topic carries the same language to all subscribers.

**Q20 · Click behavior.** Use the [ntfy click action](https://docs.ntfy.sh/publish/#click-action) with a validated T3 thread link. Verify `t3code://threads/<environment>/<thread>` on both platforms before claiming support. Build the target from trusted identifiers. Never use an arbitrary URL from thread content. If unavailable, send a text alert without a link. There are no approval, reply or command buttons.

## Reliability

**Q10 · Catch-up.** Store a cursor per event stream. On reconnect, replay completions and failures from the last five minutes only. Recheck completion eligibility and recover still-pending input requests even when older. Suppress resolved requests. First startup establishes a baseline and checks current waits without announcing historical completions.

T3 keeps the latest 1,000 milestones in memory. A restart or overflow can [invalidate the cursor](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/milestones/MilestoneHub.ts#L103-L138). On a gap, rebuild from paginated `t3_thread_list` with `allProjects: true`. Use **Needs input** when the state confirms a wait but the request kind is unknown. A missing question ID does not establish an approval. Recover a terminal event only when its outcome, run ID and completion time can be verified. Some transitions are unrecoverable.

**Q16 · Authorization.** Use `t3pulse login` with OAuth authorization code and PKCE on localhost or HTTPS. Request and verify read-only access. Reject excess privileges. In v0.1.16, [MCP sessions last 30 days](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/auth/EnvironmentAuth.ts#L88-L90) and [refresh grants are unavailable](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/auth/McpOAuth.ts#L535-L599). Respect the returned expiry. The owner selected automatic local reauthorization. When an absolute T3 base directory and CLI path are configured, explicitly log in once with the local CLI. Within 72 hours of expiry, verify the old credential and exchange a fresh single-use read-only pairing code through the same PKCE flow. Only allow a matching loopback runtime. Notify on failure or when manual renewal is needed. This requires trust in the local OS account and its CLI permissions. It creates a separate session. Stop the service before revoking all its sessions. On revocation or expiry, stop authenticated work and require login again. Never switch to a broader credential.

**Q17 · Operator alerts.** Send expiry reminders, sustained T3 disconnects, recovery and replay gaps to `t3-system`. Notify once per incident and suppress repeated errors. If ntfy itself is unreachable, log the outage locally. The same channel cannot report its own outage in real time.

**Q18 · Delivery.** Persist pending work and its cursor in the same atomic write before advancing. Track event IDs and run or request IDs so replay and reconciliation converge. Retry timeouts, rate limits and transient server errors with capped exponential backoff and jitter. Honor `Retry-After`. Recheck age and relevance on retry. Report permanent failures without a retry loop. Bound and prune delivery records independently of permanent topic mappings. A crash after ntfy accepts a message but before local acknowledgement can produce a duplicate. An ntfy acknowledgement does not prove phone delivery.

## Operator interface

**Q11 · Runtime.** Ship one Go binary for macOS and Linux. Provide launchd and systemd examples.

**Q12 · Dependencies.** Operators supply ntfy and cloudflared separately. No custom phone app, web dashboard, provider hooks or direct access to T3's database.

**Q13 · Configuration.** Proposed YAML defaults for a local deployment follow. The URLs are examples. Environment overrides take precedence. Keep credentials outside YAML. Use a private file for the OAuth session and an environment variable or protected file for the ntfy token. Keep state in an owner-only directory and reject concurrent writers.

```yaml
t3:
  url: http://127.0.0.1:3773/mcp
  baseDir: /absolute/path/to/t3-data
  cli: /absolute/path/to/t3
ntfy:
  url: http://localhost:8080
  topicPrefix: t3
notifications:
  language: en
  completionDelay: 10s
  maxReplayAge: 5m
  includeSubagents: false
  includeScratch: true
```

**Q14 · Commands.** `t3pulse login` authorizes the client. `serve` runs the bridge. `projects` prints the directory. `test` sends an explicit synthetic notification to a selected topic. `doctor` checks configuration, expiry, MCP capabilities and connectivity without publishing or printing secrets.

**Q15 · Distribution.** Target an MIT-licensed project with an English README, GitHub Actions, GoReleaser and Homebrew installation. Release and repository publication require separate approval.

## Evidence and readiness

An isolated v0.1.16 experiment verified a read-only WebSocket snapshot, live updates and cursor replay. That experiment used a separate protocol. The selected MCP transport, phone delivery and thread links still need the [acceptance checks](plan.md#acceptance-checks). No application code or infrastructure changes are part of this design review.
