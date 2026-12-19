# t3pulse implementation plan

Review draft · 2026-12-19 · [Agreed behavior and constraints](spec.md)

Start with an isolated T3 Code v0.1.16 instance and a private ntfy v2.38.4 test server built from upstream Go source on macOS (API only). Keep real household sessions, production topics and Cloudflare DNS out of development tests. Start implementation after design confirmation.

## 1. Prove the read-only MCP path

The first milestone is a real approval event observed by an external Go client. Verify the wire format with the Go standard library. The existing WebSocket probe cannot serve as this test.

1. Run a disposable T3 host with a separate data directory and loopback listener. Use a test project and a controlled provider fixture. Do not use the active family server.
2. Implement the library behind `login` (CLI in phase 4). Register the external client, validate OAuth state and PKCE, verify the granted scope is exactly `orchestration:read`, and protect the resulting session. Check expiry and revocation. Reject plaintext remote endpoints.
3. Negotiate `io.modelcontextprotocol/events`. Verify that the [external client can list the three thread events](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/mcp/McpHttpServer.ts#L1927-L1945), read project and thread metadata, and get a usable environment ID. Confirm Scratch identification against a normal project also called “No project”.
4. Observe a question, approval, resolution, failure and completion. Disconnect and reconnect with each stream's cursor. Validate cursor updates and truncation. Use the extension's poll operation if streaming is unavailable and polling preserves the same semantics.
5. Keep sanitized fixtures for regression tests. Record the T3 version, negotiated protocol, event kinds and field availability. If read-only MCP cannot meet the contract, document the gap and revisit the transport decision before proceeding. Do not silently use WebSocket credentials.

**Exit check.** A fresh login can read a real event, reconnect and identify its project and thread without requesting write access. Simulated events alone do not satisfy this check. Simulate the renewal window on the disposable host. Verify a second read-only session resumes all three cursors, no pairing on expiry or revocation and unchanged file on failed exchange.

### Phase 1 implementation checks

Use Go stdlib in internal/t3 (OAuth, client, streams and metadata) and internal/private (owner-only file helpers). Unit tests and a gated loopback integration test exercise the library. No visible CLI until phase 4. T3 0.1.16 supports stateless 2026-07-28 MCP requests and SSE. Keep only endpoint, bearer, scope, environment binding (mandatory for automatic renewal) and expiry in a private atomic session file. Pin all endpoints to the original origin and refuse redirects. Bound CLI time and never include CLI output, codes, verifiers or response bodies in errors or diagnostics. Q16 now requires automatic local renewal. Active streams restart on token rotation.

| Condition | Behavior |
| --- | --- |
| No local CLI configuration | Manual browser PKCE callback on ephemeral IPv4 loopback, random state and verifier. Remind at 72h. |
| Local login explicitly requested | Require absolute CLI and base paths, matching runtime port, loopback origin, environment and read-only CLI pairing. Verify callback target, state and scope. |
| Valid old local session within 72 hours | Verify live MCP with old bearer before pairing and again before switching. Check new bearer. Replace atomically. Old grants expire independently. |
| Missing, expired, revoked, malformed or wrong environment | Never pair automatically. Require explicit login. A 401/403 stops the bridge. |
| Network or CLI failure | Keep valid old session, report incident and retry with backoff in phase 3. |

## 2. Build project routing and durable state

Implement YAML loading, environment overrides and validation once for the five commands. Maintain one private JSON state file per environment, separate from credentials. Store topic assignments, cursors, pending deliveries, bounded deduplication records and outstanding incidents. Persist identifiers and timestamps in pending records. Resolve display text when sending. Write to a temporary file in the same directory, sync and rename. Refuse to overwrite corrupt or incompatible state. Require HTTPS or loopback for both URLs. Hold an exclusive advisory lock for writers. Only serve updates routing state. Test reading projects and doctor during serve, and restoring a private backup with stale cursors.

| Case | Expected result |
| --- | --- |
| New project with no activity | A periodic project scan adds it to the directory without a restart. |
| First event arrives before discovery | Refresh immediately and route by ID. Never publish to a guessed topic. |
| Same names, punctuation, Chinese names, long names or colliding short IDs | Produce distinct valid topics. Existing assignments never change. |
| Rename, archive, restore, delete and recreate | Preserve the original ID's topic. A new ID gets a new topic. An archived project leaves the index. |
| Missing page or failed write | Retain the last good directory. Do not advance a cursor past work that was not saved. |

Proposed starting intervals are a 60-second project scan and a six-hour directory refresh, plus immediate publication after a detected change. Keep ntfy history for longer than six hours. Number multi-part directories and include a common generation time.

**Exit check.** Verify routing and complete paged directory data against fixtures, rejected concurrent writers, and unchanged assignments after restart. Verify actual cache retrieval in phase 4.

### Phase 2 implementation checks

Use internal/bridge/config.go for strict YAML with environment overrides and no inline secrets. Defaults from Q13. Local auto mode takes cli and baseDir together. Manual mode uses a mandatory server-side scratch root even if excluded. Reject unsafe prefixes, insecure URLs, missing credentials when publishing, and unsupported durations or languages. Read ntfy credentials separately.

internal/bridge/state.go stores v1 JSON in an owner-only directory, bound to a single environment and topic prefix. Keep ID-to-topic forever, store current project labels separately, retain the managed Scratch ID, and keep per-stream cursors, incident flags, pending and seen identifiers. No thread titles, request details or OAuth data in bridge state. Reject invalid or incompatible state, mismatched configuration, or competing mutations. Mutators exit on write failure before publishing. Validate full snapshots before replacing state. A flock on a separate stable lock file spans the writer lifetime, even after state replacement. Projects prints only persisted assignments. Readers see only atomic files. Use deterministic fixtures and file permission checks.

| Situation | Expected |
| --- | --- |
| First install | Use the local binding or explicit operator-provided environment. Missing state after loss requires restoring a backup to preserve subscriptions. |
| Empty or partial scan | Empty successful result clears current directory only. Error leaves last good snapshot. |
| Scratch | Match exact absolute managed root, remember ID, never match by title. Exclusion removes from active rows only. |
| Prefix or environment change | Do not reuse another mapping or cursor. Fail closed. |
| Disabled Scratch or subagents | Exclude from routing, preserve existing mappings. |

Manual mode must explicitly configure environment ID and absolute server scratchRoot, verify the environment against thread links when available. Local mode uses the bound session environment and baseDir/scratch. Resolve local symlinks. Do not reclassify an existing ordinary topic. If a replacement Scratch ID appears, stop changes and report the conflict for operator recovery. For a manual server without thread links the configured environment is authoritative until a link is available. Check before publishing, and allow correcting configuration by moving the saved state aside for review. Do not reassign existing topics. Use a private state backup before changing any of these choices. Keep all state in one file per data directory. Each environment needs its own directory and topic namespace. Seed sanitized protocol samples in routing integration tests, including numeric pagination and a failed second page.


## 3. Implement event handling and recovery

Use a controllable clock and a fake ntfy endpoint in tests. Start with three [milestone streams](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/milestones/MilestoneEvents.ts#L137-L180) and one state writer. Do not assume arrival order across event types.

1. Normalize [event kinds and outcomes](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/milestones/OrchestrationMilestones.ts#L130-L187). Key completion checks by thread and run, and waits by thread and request. A resolution received first must suppress a late question. An unrelated resolution must not cancel another request.
2. Test completion at 9 and 10 seconds. Suppress it when the latest run changed, input is pending, work is still active or the user cancelled. Test failed runs, concurrent projects and child runs separately.
3. Restart between enqueue and publish, and again after ntfy accepts a message but before the acknowledgement is saved. Exercise timeouts, HTTP 429 with `Retry-After`, 5xx and permanent 4xx responses. Verify bounded retries, no stale request delivery and explicit reporting of rejected messages.
4. Simulate a stale cursor and a server restart. Reconcile current waits with the thread list. If needed, verify that a bounded [thread read](https://github.com/pingdotgg/t3code/blob/v0.1.16/packages/contracts/src/orchestratorMcp.ts#L569-L580) with `beforePosition: 0`, `runLimit: 1` and `limit: 1` returns no transcript items on the target version. Discard unrelated metadata. Skip unverifiable terminal outcomes.
5. Test an expiry reminder at 72 hours, a revoked session, successful re-login and a sustained disconnect followed by recovery. Start with a 60-second disconnect threshold. Confirm one operator alert per transition and local diagnostics when ntfy is down.

**Exit check.** First boot sends no historical terminal notifications and one notification per current wait. Keep wait deduplication while pending and suppress thread-level fallback if already announced. A completion four minutes old is eligible for replay. One six minutes old is not. A 30-minute-old unanswered question still alerts once. A resolved question stays silent. Unknown wait types produce “Needs input”.

### Phase 3 implementation checks

internal/bridge/engine.go and service.go own one state writer. Workers signal only wakeups, the main loop polls all streams with saved cursors at startup, on wake and periodically. Persist batches with queue changes. Restart watchers after rotation. Receive event timestamps and a clock for tests. Delivery takes structured intents. Localized text, ntfy transport and CLI entry points are phase 4. Avoid stored bodies, credentials or thread titles. Bound retry intervals and prune terminal IDs. Recover unknown wait kinds conservatively.

| Old state | New evidence | Transition |
| --- | --- | --- |
| No cursors | Current waits | Baseline all streams and queue a generic wait per waiting thread, ignore historical terminal events. |
| Any cursor truncated | Complete thread scan | Keep pending active waits. Use bounded read for verified recent outcomes. Suppress duplicate IDs and notify operator once. |
| Resolved before input | Late input | Tombstone prevents alert. |
| Waiting | No longer waiting | Remove stale work before send. |
| Local session nearing expiry | Live old grant | Renew and save or warn and back off. Never renew if expired or revoked. |
| Delivery timeout, 429 or 5xx | Still relevant | Retry with bounded backoff, respect Retry-After. Permanent rejects leave the queue and raise diagnostics. |


Verified cold polling with no cursor on a populated instance returned zero history and the tail cursor. Capture all tails before first wait scan. Stale cursor returns truncated with data. On a gap treat old unverified approvals as generic waits, since T3 exposes only pending question IDs and a combined input flag. A question list is optional for first-start identification. A thread already announced while continuously waiting does not need a generic repeat. Preserve distinct live request IDs. Treat effective status and latest run as separate signals. Require matching thread and project identity before any thread message. Terminal age applies on every retry. Unverifiable terminal metadata on gap is skipped, never guessed. Use the previous review's S2 rule to test the old bearer before treating exchange errors as revocation. CLI startup, shutdown and structured notice formatting are phase 4.

Test with deterministic state transitions and a fake publisher in phase 3. Test real HTTP response classification and payloads in phase 4. The published wire content must never include state keys, run IDs, request IDs or diagnostic details.

On successful project scan use Skipped > 0 to fire a single unidentifiable-project incident. Retain saved mappings and never route unidentifiable IDs. Keep effective-state snapshots in memory only. Treat the persisted v1 State as one atomic unit. Pending entries contain identifiers, kind, timestamps and retry count, dedup records use run or request keys with timestamps. Use a fixed fallback ID per waiting thread when no ID can be recovered. Keep active wait suppression until no longer pending. Save all three cursors and the queue together before dispatch. Terminal IDs expire outside the replay horizon. Retry while relevant with a bounded delay. Log permanent rejections and ntfy outages via fixed categories only.


Clear fallback suppression on resolution or settlement, or a complete scan showing no wait. Drain all streams before publishing and age tombstones by processing time. Suppress nonactive projects after a complete refresh. A failed scan never advances cursors. Treat malformed poll responses as disconnects. A mismatched environment prevents delivery. Phase 3 uses publisher outcomes accepted, retry after delay, and rejected. Keep pending waits across 401/403 outages and cap delay, not attempts. Phase 4 verifies actual HTTP mapping and Retry-After.

## 4. Wire delivery and verify local subscribers

Implement `serve`, `projects`, `test` and `doctor` around the proven login and routing code. Publish only the allowed fields through [ntfy JSON](https://docs.ntfy.sh/publish/#publish-as-json). Use a local authenticated test endpoint first. Leave public exposure and device pairing to an explicitly authorized deployment.

**Exit check.** Check the CLI, en/zh payload allowlist, isolated Scratch, rename stability, cache retrieval by a new subscriber, and ACLs using local ntfy. Build click destinations only for validated IDs per Q20. Actual tap behavior is unverified until owner testing.

### Acceptance checks

The owner handles all phone, network and tunnel checks below.

| Scenario | Pass condition |
| --- | --- |
| Two people, one T3 instance | Both subscribe manually to the index. Each subscribes to a different project. A shared project reaches both. Unsubscribed devices stay quiet. |
| Privacy and ACLs | Anonymous requests fail. The publisher cannot read, phones cannot publish and the operator can read `t3-system`. Test titles containing Unicode, line breaks and long text. No credentials, prompts, raw events, filesystem paths or commands appear in logs or payloads beyond user-supplied title text. |
| LAN and remote delivery | With T3 Connect disabled, test a locked iPhone and Android on home Wi-Fi and on cellular with Tailscale off. Verify the full notification body. Check split DNS and certificate trust if using a local HTTPS endpoint. |
| Opening T3 Code | On LAN, tapping opens the correct thread. On cellular, restore Tailscale and verify the same destination. Record the actual behavior when the host is unreachable. No notification can approve or execute anything. |
| Maintenance | Restart the service and rename a project. Existing subscriptions survive. Test English and Chinese messages, minimum-priority directory updates and isolated Scratch delivery. |

Record OS, app and server versions, network state and observed results. Mark any missing device, permission or service as unverified. A successful publish alone does not pass a device check.

### Phase 4 interface checks

Implement cmd/t3pulse for login, projects, serve, test and doctor. Internal bridge formats sanitized notification titles, bodies, reduced validated links, minimum-priority directories and operator notices, and publishes JSON via ntfy without following redirects. No custom web UI. Reference is spec sections Q2-Q4, Q7-Q8, Q14, Q19-Q20 and operator example. No prior sibling screens. Use plain Go CLI conventions (line-oriented text, stdout for results, stderr and nonzero exit on failure, no color dependence, no additional interaction except optional system browser). Notification titles and bodies follow the spec example, with fixed bilingual text and native ntfy priority. CLI stays English. CLI prints no secret or arbitrary server error.

| State | Expected |
| --- | --- |
| No configuration, bad options, missing token | Bounded actionable error, no credentials, no write. |
| Login | Local mode or manual callback, private session saved only on success. |
| Projects empty and populated | Legible topic and label, terminal-safe, read without writer lock. |
| Serve | Show startup, degraded and recovery status without event bodies. Handle graceful shutdown. |
| Test, doctor | Synthetic selected-topic publish only on test. No doctor writes. |
| Phone payload | Check EN and ZH, Scratch, long titles, operator and directory deliveries via authenticated HTTP. No untrusted links. |

Capture live CLI output and fetched notification fields using a terminal transcript renderer in scratch, inspect dark and light appearances, narrow wrap, larger font, hierarchy and Unicode. Save images and a manifest for review. No interactive widgets, pointer navigation or custom focus. Third-party phone typography, actual taps, remote networks and browser approval UI reserved for owner acceptance.

Use default config and private data under ~/.config/t3pulse and ~/.local/state/t3pulse. Allow T3PULSE_CONFIG and T3PULSE_DATA_DIR. The command test requires a currently advertised topic or a dedicated service topic, never an arbitrary path. Limit HTTP responses and reject redirects. Probe ntfy /v1/health with the publisher token, and use no mutation in doctor. Local tests against ntfy 2.38.4 already confirmed 401 for bad credentials and 200 for a valid credential. Verify status classification for 400/401/403/404/408/413/429/5xx and timeout. The same server accepted a custom T3 click scheme without rewriting. Do not claim actual mobile OS support until the owner tests.

Cap parsed Retry-After at ten minutes. No new persisted schema. Store credentials through existing private files, exclusively locked on login, and never render a token. Capture success and error, empty/populated list, login, status, en and zh synthetic notifications. No mobile simulation or screenshot of owner information.


Only 400 and 413 are message rejects. Retry other failures including 404, redirects, and bogus 200. Success requires 2xx with a matching topic and nonempty message ID. Bound UTF-8 title to 512 bytes, message to 3000 and encoded JSON to 8192 bytes. Split directory at row boundaries. Verify Unicode and escaping, all English and Chinese message kinds, and no unknown kinds. Test locked login during serve with stop/login/restart guidance. State doctor cannot prove permission to publish. Capture operator notice, multipart directory, doctor and test output as well.

## 5. Package and document

1. Run `gofmt`, `go vet ./...`, `go test ./...` and `go test -race ./...` on macOS. Cross-build and vet for Linux. Test clean startup, restart with prior state, refusal of unknown schema versions, graceful shutdown and unprivileged execution on macOS. Leave Linux runtime, systemd and container tests on the owner checklist.
2. Provide a sample YAML file, minimal ntfy ACLs, launchd and systemd examples. Document credential rotation, the 30-day login limit, mapping backups, cache limits and the difference between receiving a notification and opening a thread.
3. Write the English README and MIT license. Document the five commands, manual mobile subscriptions, [Cloudflare Tunnel setup](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/) and [iOS wake-up configuration](https://docs.ntfy.sh/config/#ios-instant-notifications). Include troubleshooting steps for a reachable server with no phone alerts.
4. Prepare GitHub Actions checks, GoReleaser builds and Homebrew packaging. Validate local snapshot artifacts and run the packaged binary's `doctor` command without publishing. Verify repository ownership and release targets before configuring a public distribution.

**Release boundary.** Track automated, local integration and real-device results separately. Creating a remote, pushing commits, publishing artifacts and changing a live tunnel are separate actions outside this design review.

## Local acceptance scope

The owner will run the Cloudflare and phone checks. This run covers loopback T3, ntfy, HTTP subscribers, CLI output, state recovery and local packaging. Supply a manual checklist for the remaining tests. No remote deployment, publishing, Git initialization, or commits.
