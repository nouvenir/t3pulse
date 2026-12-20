# First notification with t3pulse

Follow the [design](spec.md) in five stages. Start with temporary configuration and state directories, a synthetic T3 environment and loopback ntfy servers. Keep the running installation and its phone subscriptions untouched.

## 1. Send one safe notification from a fresh installation

Start in the [publisher tests](../../../internal/bridge/ntfy_test.go) and [CLI tests](../../../cmd/t3pulse/main_test.go). Exercise setup, the first sync and a restart. Give the fixture a pending question, a distinctive project name and a sensitive thread title so the test can detect accidental disclosure.

- Add single-topic routing to [configuration](../../../internal/bridge/config.go), [delivery](../../../internal/bridge/delivery.go) and [formatting](../../../internal/bridge/format.go). Make anonymous publishing explicit. Missing credentials on an authenticated setup must still fail.
- Generate one random topic and persist it privately before publishing. Disable directory creation in the [event loop](../../../internal/bridge/engine.go) and prevent stale directory entries from reaching the publisher. Default to minimal content, all thread event types, no Scratch and no subagents.
- Add interactive and non-interactive `init` to the [CLI](../../../cmd/t3pulse/main.go). Reuse [T3 runtime validation and read-only login](../../../internal/t3/auth.go). Stop before pairing if an installation already exists. Allow a test of the configured topic before project discovery.

**Exit check.** The server receives the pending question once on the same topic shown during setup. The anonymous request contains no authorization header, project name, provider, thread title, link or directory. Restarting preserves the subscription. A second initialization neither issues a grant nor overwrites files.

Force an incident and confirm every request targets that one topic. Reject tests to the derived system and directory topics. Verify `projects` can display the single topic before the first sync. Check both directories for private permissions and writability before granting access. A 0755 setup failure must explain remediation and issue zero T3 requests. Cover ambient credentials and token files on `serve`, `test` and `doctor` too.

Reject anonymous setup with an inherited token or token file, including a configured file. Never print topics in unattended setup or diagnostics. Only explicit local discovery and interactive setup can display subscription addresses. Check for existing config, session and state under lock before authorization. EOF cancels prompts. Require explicit non-interactive flags for unattended setup. Refuse legacy config or state on all network paths from this stage onward. Test byte-identical legacy files and zero requests.

Use private version 2 state from the first install. Store the exact ntfy origin, T3 environment, topic allocation policy, prefix, single topic, project assignments, cursors and queue. The strategy comes from explicit configuration. Only init and explicit migration create the single topic. A missing state file after setup requires recovery. Never mint project assignments during single routing. Stage 1 supports only single routing on new installs. Stage 2 enables migrated protected prefixes, then stage 3 exposes all routing choices.

## 2. Protect the old installation during migration

Use two local servers and a copy of a synthetic legacy installation. Include a renamed project, an operator topic, a queued alert and a saved cursor.

- Preview the effective destination after environment overrides. Require confirmation before migration. Block unattended startup against an unconfirmed legacy destination.
- Hold the [state lock](../../../internal/bridge/state.go), make a private backup and use the [private file helpers](../../../internal/private/file.go) for the new configuration and state. Test interrupted writes and recovery before using real data.
- Check the saved destination before any ntfy request from `serve`, `test` or `doctor`. Use separate state and credentials when switching servers.

**Exit check.** Cancellation leaves the original installation intact. Migration preserves topic assignments, directory and operator routing, event preferences and queued work. Changing the URL to the second server produces zero requests there, including health probes.

Preserve detailed alerts, implicit Scratch inclusion, explicit exclusions and subagent rules. Parse both files and preflight private directories before writing. A 0755 directory needs a remediation message before any change. Use exclusive backups, write the upgraded state first and commit by replacing the configuration last. Reject mixed versions and provide recovery from the untouched backups. Test interruption between writes, existing backups, malformed input, cancellation and recovery. Require terminal confirmation. Never treat EOF as consent.

## 3. Exercise both routing choices on every server

Extend [project discovery](../../../internal/bridge/projects.go) and the [engine tests](../../../internal/bridge/engine_test.go). Cover anonymous topics, individual reservations and a protected self-hosted prefix. Keep notification content and event preferences independent of routing.

| Scenario | Pass condition |
| --- | --- |
| Public per-project subscriptions | Independent random topics survive renames. The directory stays local. |
| New project without a reserved topic | The local list shows the missing assignment. Other projects continue publishing. No public fallback occurs. |
| Protected self-hosted prefix | A new project receives a stable topic. Only an enabled directory advertises it. |
| Preference changes while work is queued | Live events, replay and retries honor the selected preference and content level. Resolved requests and superseded completions stay silent. |
| Switch from single to per-project and back | Preserve dormant assignments and the single topic. No public topic contains a title slug. A queued retry and delayed completion retain their previous destinations. Store the original strategy on pending work when switching. New work follows the new strategy immediately. Suppress any disabled directory. |
| System alerts in per-project routing | Keep incidents local for random and reserved allocation. Use the operator topic only for protected prefixes. Reject tests to disabled destinations. |

Expose `routing.allocation` with `random`, `reserved` and `prefix` choices. A prefix requires a self-hosted protected server. Keep the allocation policy fixed per installation. For reservations, accept `routing.assignments` keyed by the project IDs printed by `projects`. Validate uniqueness and persist assignments by ID. Allow active projects without an assignment in reserved and single routing. Missing reservations never fall back to public topics. Existing reservations stay bound to the same project. For single reserved delivery require a user-supplied topic. For public random delivery generate and persist independent names, including for Scratch when enabled. Stage 3 owns the routing prompt, explicit detailed content warning and assignment instructions.

**Exit check.** Add a project without a reservation, see the missing assignment, configure its topic, restart and receive the next event there. Verify the table above in both directions and test ambiguous assignments.

## 4. Make installation repeatable for people and agents

Add `doctor --json` and `service install`, `status` and `uninstall`. Reuse the [LaunchAgent](../../../deploy/launchd/local.t3pulse.plist) and [systemd unit](../../../deploy/systemd/t3pulse.service). Test service commands with isolated paths and stand-in executables before native checks.

**Exit check.** Run unattended init with an explicit ntfy URL, doctor --json and a single-topic test without a terminal prompt or secrets in diagnostics. It can distinguish a healthy server, an accepted publish and unverified phone delivery. Service installation is opt-in, respects manually installed services and preserves user data on uninstall.

Stage 4 owns the post-setup service prompt. Use distinct managed service identifiers and verify ownership before removal. Check that JSON and non-interactive output omit all subscription names.

## 5. Verify the published instructions against a local build

Put the [Pulse logo](logo.svg) and first-alert instructions in the README. Link the four setup paths, configuration reference, troubleshooting and agent guide. Include the assets and guides in the [release archives](../../../.goreleaser.yaml). Run the [development and packaging checks](../../acceptance.md#development-checks) and follow the instructions from an unpacked archive outside the checkout.

**Local exit check.** Verify checksums, archive contents, CLI help and isolated setup from a native archive. Check the logo at 16, 24 and 32 pixels on light and dark backgrounds. Record cross-builds separately from native execution.

**Owner acceptance.** Time the first lock-screen alert with T3 Code already running. The target is five minutes. Check iPhone wake-ups and thread opening separately. Ask the owner to run the [four Android checks](../../acceptance.md#android-with-and-without-the-ios-relay) with the upstream off and on over Wi-Fi and cellular. Exercise managed install, status, restart and uninstall on real macOS and Linux user sessions. Check that alerts resume after login. Keep unobserved results pending. Publishing requires separate approval.

## Task dependencies and review evidence

Each row is a local work item against the [spec](spec.md). The stage above with the same number defines its acceptance checks. Run the rows in order in this checkout. Use no live credentials.

| ID | User outcome | Blocked by |
| --- | --- | --- |
| 1 | Receive a minimal alert after setup | None |
| 2 | Keep existing subscriptions through an upgrade | 1, destination and configuration model |
| 3 | Choose per-project routing and alert preferences | 1 and 2, stable assignments and migration |
| 4 | Install unattended and check service status | 1 and 2, setup and destination checks |
| 5 | Install from a documented release archive | 1 to 4 |

Review each phase as user-visible. For phases 1 to 4, capture real CLI transcripts and synthetic HTTP payload previews in a terminal renderer. Include success, refusal and recovery, English UI and both notification languages where applicable. Use the existing CLI and notification examples as references. Compare light and dark, narrow width and large text, legibility, focus or keyboard behavior and secret exposure. For phase 5 inspect rendered README and guides against the selected mark and GitHub appearance in both themes and a narrow viewport. Record platform and physical-device gaps separately.

### Stage 1 implementation details

Use cmd/t3pulse for prompts, flags and the test path. Discover t3 via PATH and the runtime origin under the local T3 base directory. Reuse internal/t3 for pairing. Check the config, session and state under the writer lock before granting access. Avoid displaying credentials in diagnostics. Only interactive setup and explicit local topic discovery display subscription names. Print instructions to lock the phone before running the test. Require terminal input for interactive confirmation and explicit flags for non-interactive setup.

| Input | Stored form and behavior |
| --- | --- |
| New default | YAML with explicit single strategy, random allocation, minimal content, anonymous publishing and no directory. Store the generated random topic only in private version 2 state. |
| Token file supplied | Require valid credentials for authenticated delivery. Reject conflicting anonymous and token settings. |
| Legacy install | Refuse init and network operations. Keep the v1 decoder for migration tests only until stage 2. |
| Device test | Only target the configured topic. Report publish acceptance separately from phone receipt. |

Use the state fields above, plus the last applied strategy to detect future transitions with queued work. Resolve the saved origin and environment before opening the publisher. Reuse the existing bridge loop and cursor handling. The active project list has no corresponding per-project assignments in a new single setup. Gate both scheduling and delivery of directory entries. Write state and session before committing the new config with exclusive creation. Leave identifiable partial installs on failure with instructions to preserve the files and retry in fresh paths. Never replace previous files. Cover success, conflict and invalid input, before/after help, test acceptance, synthetic minimal en/zh payloads and user-facing recovery with the terminal renderer.

### Stage 2 decisions

Use an explicit CLI migration with a local preview, private backups and confirmation of the exact original destination. Hold the writer lock. Validate the effective origin before any authenticated request. Keep migration-only legacy decoding separate from normal operation.

| Input | Outcome |
| --- | --- |
| Legacy config, no confirmation | Preview only. Unattended run refuses. |
| Confirmed original host | Preserve v1 state, environment, topic assignments, queues, cursors and operator settings. Recover from interrupted writes using private backups. |
| Destination override | Block health checks and publishing before any outbound request. |
| New host | Refuse reuse with guidance and zero network requests. Stage 3 covers separate authenticated setup. |

Exercise CLI cancellation, confirmation, rejection and recovery using temp files with two localhost receivers. Verify exact subscribers after restart and display the old and new routing choices without secrets.

Add `t3pulse migrate` to the existing help and use the same plain-text terminal prompts as init. Read config and state under the writer lock. Preview the effective ntfy origin including overrides, the protected-prefix assumption, preserved per-project routing, directory, detailed content and inclusion settings. Require affirmative confirmation that this is the original protected self-hosted server. Never interpret piped input as consent. Migration is local only. Do not request a grant, validate a token online or change session.json. Missing v1 state, incompatible environment, public ntfy.sh or unreadable inputs require recovery or a new installation. Reuse the runtime file for local environment identity and the configured ID for manual mode.

Translate the file settings with explicit legacy defaults. List active overrides by name only. Never persist shell overrides or credentials. Bind the state to the confirmed effective destination so a service without a required override fails closed. Keep authentication required. Store the former prefix under routing. Preserve the entire v1 queue and identity maps. Reserve a private single destination of the form `<prefix>-<32 hex>` for a later switch. Exclude it from project assignment and active test destinations. Keep test limited to enabled operator, directory and known active topics. Do not print the test destination on success. Reject every other v2 combination until stage 3.

Write exclusive private backups beside both originals with suffix .v1.bak. Refuse pre-existing backups. Replace state first, then config. Treat a v1 config with v2 state as interrupted. Refuse normal commands, identify the two backups and instruct the operator to stop the process, preserve all files and restore the originals before retrying. Never roll back a completed migration automatically. Exercise the write boundary with a simulated interruption between atomic writes, restore both originals from backup, move the backups to a private archive and retry. Include unchanged originals with partially created backups, both directory modes and malformed files in the tests.

Compare the before/after help, configuration refusal, preview, consent, cancellation, recovery and successful publish output in the same light and narrow dark terminal renderings. Use actual legacy binary fixtures with synthetic credentials, plus automated tests for template file permissions, queue safety and destination mismatch. Do not touch the owner's installation.

Legacy YAML may have been copied with mode 0644. Accept regular configuration files in the private directory. Refuse symlinks. State must already be private. Both backups and both replacements must be private regular files. Never reserialize the backup or persist an environment token. Keep the legacy decoder strict so a failed decode never silently resets assignments. Check the parsed hostname including case, optional port and trailing DNS dot when excluding hosted ntfy.sh. The original server cannot be inferred from old state. Confirm the actual destination locally before any migration writes. If the runtime points at another T3 environment or the old state is missing, stop without creating fresh state.

Capture lock contention, 0755 remediation, non-terminal and EOF refusal, hosted and missing state refusals, existing backups, repeat migration and destination mismatch on serve, test and doctor.

### Stage 3 decisions

Use the routing table above for topic assignment. Derive active routes from stable project IDs and settings. Persist random mappings before first use. Validate duplicates and reserved destinations. Keep eligibility checks on replay and before dispatch so queued work honors changes. Use the CLI to show active assignments, missing reservations and a protected prefix. Exercise minimal/detailed and en/zh alerts, old and new subscriptions, retries, filters and Scratch exclusions in fixtures.

Add init flags for `--strategy`, `--allocation`, `--token-file`, `--topic`, `--topic-prefix`, `--content`, `--preference` and `--directory`. Interactive init asks the routing question before pairing on every server unless explicitly selected. Default to a single subscription on Enter. Preserve the read-only confirmation. Explain the public privacy tradeoff, require explicit acknowledgement before detailed public alerts, and make unattended setup opt in explicitly too. Never accept token text as an argument. Require credentials for prefix and reserved setups. Explain that the operator must verify the ACL first. The choice of protected allocation is an operator assertion. Never infer privacy from the presence of credentials or the server address.

| Allocation | Single | Per-project |
| --- | --- | --- |
| random | Persist 128-bit random topic on init. | Independent 128-bit names for enabled projects, including opted-in Scratch. |
| reserved | Require a unique protected `routing.singleTopic`. | Require `routing.assignments` for delivery. Start without any, discover IDs locally and add them later. |
| prefix | Use the same protected single topic shape as migration. | Keep the stable prefix slug algorithm, operator and optional directory. |

Default content to minimal for random and detailed for reserved and protected prefixes. Directory publication requires prefix and per-project. In single mode do not assign new project topics. Only expose active routes via projects and test. Validate topic syntax, duplicate assignments, collisions with dormant names and protected server restrictions before authorization or publication. Require prior reserved assignments to stay in the file so accidental deletion fails closed. Keep a saved reserved single topic when switching back to per-project. Never require a fourth reservation for a three-project setup. Only demand the single reservation when switching to single. Store a newly supplied reserved single name under lock on the first switch. Do not generate one.

Validate persisted mappings and applied strategy independently from requested configuration. Under the writer lock before intake, stamp previously unmarked pending items with their old strategy on a switch. Keep their original destinations through multiple switches and retries. Require current thread eligibility and a valid mapping under the item's original strategy. Use the new preference and content for every attempt. Suppress disabled directory items and keep new incidents local when per-project allocation has no operator destination. Show category-only incident diagnostics. Never requeue a muted completion on a later catch-up. Use all, action-required and input-only as specified. Avoid storing rendered messages or user content.

Run CLI fixtures for both strategies on all three allocations using the stage 1 and 2 prompts as references. Include default Enter, incomplete setup, consent and refusal, anonymous minimal, protected detailed, assignments before and after editing, duplicate and missing reservations, private discovery and tests. Check the old and new retry destinations and filtered events using deterministic engine tests. Show narrow dark and regular light CLI output and received English and Chinese payloads. Do not claim phone delivery.

Use bounded terminal input for the routing prompts. Empty input on a complete line selects the default. EOF cancels. Use a single shared policy for allocation and preference validation during init and normal reads. For random allocation require an explicit public-details acknowledgement in the file for detailed content, including hand edits. For unattended init use a separate acknowledgement flag. Enforce anonymous publication even when environment credentials are present by refusing conflicts. Never auto-select token authentication from the environment. Keep topic and token names out of unattended output and diagnostics. Pass reserved topic names only as operator configuration and show them only in local discovery or interactive setup.

A configuration switch or new assignment becomes usable only after serve saves it. Until then, test must refuse pending changes with restart instructions. Have projects tell the user to start or restart serve when a change needs to be applied. Keep missing reservations visible without preventing other routes. Never fall back to another topic on an unassigned project. Record enabled reserved assignments by project ID even if a project later disappears. Only accept new assignments for discovered IDs. Existing project IDs and reserved topics remain bound. Reconcile masked projects without alerting or revealing them through a directory. Filter preferences on thread events only. Keep system incidents independent.

### Stage 3 credential selection and transition checks

Require an explicit absolute `--token-file` for every new reserved or protected-prefix installation. Do not accept an inherited token as consent to authenticate a new destination. Keep existing authenticated installations that rely on a single environment source usable. When a file is configured, refuse any `T3PULSE_NTFY_TOKEN`, even empty, and any differing `T3PULSE_NTFY_TOKEN_FILE`. Check for conflicting sources before applying file overrides. This intentionally refuses mixed sources on migrated installations too. Identify only the conflicting variable names and explain how to select one source. Never put token contents in files generated by setup. A private token file must be readable and valid before pairing. Do not accept a missing file as anonymous.

Use the same credential selection check in init, serve, test and doctor. Test a foreign bearer and a foreign file against a new token-file setup with two loopback receivers. Assert zero requests on conflict, even health probes, and no pairing on refused setup. Then clear the conflict and verify only the newly chosen credential reaches the intended receiver. Retest migrated environment-only auth and anonymous refusal.

Keep an applied reserved single name immutable just like a saved project assignment. On conflict instruct the user to restore the old mapping or make a separate setup for different bindings. Never reassign a reservation implicitly after a project is archived. A pending strategy switch must allow login and doctor against the applied strategy after validating environment, origin and allocation. Exercise expired-session recovery before the next serve. Include updated help, authenticated refusal and projects and test screens before and after a switch in the screenshot checks.

### Stage 4 decisions

Use the service definition as the installed state and query the platform for running status. Preserve manual units. Use an absolute binary path and configuration paths, escape native file formats and never copy tokens into generated services. Drive CLI success and error paths with isolated fake launchctl and systemctl commands. Show JSON doctor success/failure, install, opt-out, status, conflict and uninstall without changing the real user account.

Expose `doctor --json` with one versioned object on stdout, including on setup and network failures. Use stable boolean or enum values and a fixed failure category. Include configuration, session expiry, T3 read-only access, ntfy health, pending routing changes, unchecked publish access and unverified phone delivery. No raw errors, paths, origins, topic values, project IDs, project or thread names, payloads, token values or session secrets. Return a nonzero exit code on failure with no duplicate stderr text. Use the same checks as human doctor. Never publish during diagnostics. Test missing configuration, invalid state, credential conflict, unavailable T3, unreachable ntfy, pending routing and successful checks.

Use launchd label `io.github.revezie.t3pulse` and systemd user unit `t3pulse-managed.service`. A managed file must be regular, owned by the current user and carry the generated marker. Refuse symlinks and unknown files. Never overwrite manual definitions. Refuse installation if the manual template or a running manual service conflicts. Check the writer lock briefly and release it before service startup. Preflight a valid installation, session, bound destination and private token file where required. Reject transient configuration overrides that the service cannot reproduce. Do not copy shell tokens or arbitrary PATH into a service. Use a stable absolute path to the invoked executable, including Homebrew symlinks. Keep service environment minimal. Escape systemd percent specifiers, variable interpolation and quotes in paths, and XML text in plists. Reject unsupported path forms.

| Situation | Expected result |
| --- | --- |
| Interactive init | Offer background operation only after setup commits. No or EOF leaves the foreground instructions. Declining never calls a service manager. Failure leaves the completed setup usable. |
| Unattended init | No prompt, service file or manager access. |
| Install | Create a private managed definition exclusively, register, start and check the actual running state. On a partial failure identify the recovery command. Never report success for a failed start. |
| Status | No writes or grant. Distinguish missing, installed and stopped, running and manager failure. |
| Uninstall | Stop and unregister only the managed definition. Confirm removal is safe before deleting that file. Keep config, session, state, tokens, subscriptions and manual units. Permit retry after a failed stop. |

Use timeouts and discard raw manager output in diagnostics. Exercise both platform branches against disposable homes and executable stubs, including conflicts, escaped paths, missing manager, failed start, stopped and running status, uninstall and repeated commands. Run plutil on synthetic macOS definitions where available. Cross-build the Linux binary. Do not register, stop or change a real service. Reuse stage 3 terminal typography and negative defaults. Capture setup opt-in and decline, JSON success and failure, lifecycle and recovery screens in both terminal styles.

Launch the managed process with explicit configuration and data paths. Isolate its T3PULSE settings from the service manager's environment so ambient overrides cannot silently change routing or select credentials. A service that would depend on a shell token needs a private token file instead. Preserve the local T3 CLI lookup requirements with a small PATH built from absolute trusted directories. Do not print the managed file, manager output or service environment.

Verify the manager is using the expected unit path before stopping anything. Handle a stale managed registration with no matching file conservatively. A missing definition must never authorize removing another job. A failed registration must not trigger blind cleanup of a conflicting registration. For install and uninstall, reject concurrent changes and preserve files if the manager state cannot be confirmed. Use the native per-user directories rather than requiring other LaunchAgents or unit files to be in 0700 directories. Test starting from both a manual service and a running foreground writer. Treat the platform's active state as a snapshot only. Keep account lingering and reboot behavior outside the installer.

### Stage 4 service ownership and renewal

Support one managed service per OS user. Bind the generated definition to the exact absolute config and data paths used at installation. Include a digest over both paths and the generated body in the ownership marker. Check it against the invoking paths and the entire file before install, status or uninstall can act on an existing service. This detects edits and mismatched setups, assuming trusted operator files. On mismatch reveal no paths and make no manager changes. Changing binaries must not prevent uninstall. Test a running setup A with setup B using different config or data paths for all three commands, including a missing config in B.

Run the service through /usr/bin/env -i with explicit HOME, PATH, T3PULSE_CONFIG and T3PULSE_DATA_DIR. For local mode put the configured T3 CLI directory first on PATH, followed by /opt/homebrew/bin, /usr/local/bin, /usr/bin and /bin. Reject colon in that directory. Probe the absolute CLI with --version using the exact renewal environment from internal/t3/auth.go, including the derived PATH and configured T3CODE_HOME. Use a timeout, ignore output and refuse before installation if the runtime cannot start. Advise placing the runtime beside the CLI or using a wrapper with absolute paths. No pairing or renewal during install. Test a fake CLI that depends on a runtime outside system paths, both absent and present next to it. Run the generated command with a stub binary under conflicting manager environment variables and verify only the selected setup is used.

Release the setup lock before the background prompt and release the installer preflight lock before startup. Test both paths with the stand-in manager checking the lock at start. Use launchctl bootstrap in the GUI domain on macOS and systemctl --user enable --now on Linux. Verify the loaded path and running state. Treat unknown manager output as a failure, including launchctl print formats we cannot recognize. To restart or recover an existing stopped installation, run service uninstall and service install with the same paths. Give that guidance on repeat install and status, and in the documented restart instructions. Verify missing, stopped, running and failed states separately. Test both manual template conflicts and mismatched registrations. Native manager behavior, including the stability of launchctl output, still needs owner acceptance.

Status and uninstall depend only on cleaned absolute paths, the managed file and the manager. Serialize changes separately from the writer lock. Test uninstall with a missing config and an active writer. Restrict override rejection and the setup preflight to install. An environment-only token must fail before manager calls or file creation. Share an environment builder taking PATH as input, preserving the process PATH for foreground pairing. Check symlinked executable invocation, reject equals signs in the executable path and warn that managed jobs do not inherit shell proxy variables. A running snapshot cannot prove sustained operation or renewal.

### Stage 5 decisions

Test from extracted snapshots and verify every local documentation link. Include the selected wordmark and guides in the archive. Check human and agent setup, privacy copy, service instructions, migration recovery and actual CLI syntax. Render the README and guides including narrow layouts and both themes. Do not publish or claim live notification success from local evidence.

Use the approved Pulse SVGs in docs/assets and the existing Markdown hierarchy as references. Keep the README short, with an accessible title, a real minimal alert example, setup prerequisites, a copyable command per step, the privacy warning before authorization and a phone check before relying on delivery. Link upgrade instructions before initialization. Use GitHub-style Markdown, semantic headings, alt text, informative links and short fenced commands. No new site or runtime dependency. Update historical onboarding links when headings change. Keep the contributor AGENTS.md separate.

| Reader or state | Entry and exit check |
| --- | --- |
| First install | README.md to docs/installation.md. Explain the current snapshot and source checkout paths, checksums, matching OS and architecture, PATH and no blind replacement of existing installs. Document Homebrew as planned. Run both interactive and non-interactive examples from the native archive in separate disposable homes, with the fake T3 and a loopback ntfy substitute for publication. Verify the literal hosted setup without a live publish. |
| Setup agent | README prompt and docs/agent-setup.md. Discover before granting. Require user choices for privacy, grants, service and publishing. Use non-interactive init only on explicit consent. Keep projects output, topic, credentials and local identity off chat. The human discovers the subscription locally. Show JSON categories against the binary, including failures and restart. Verify setup, diagnostics, test acceptance and phone confirmation boundaries. |
| Server operator | docs/deployment.md covers hosted anonymous, hosted reserved, self-hosted over LAN or VPN and a protected Cloudflare Tunnel to ntfy only. Separate phone and publisher origins. Verify official ntfy guidance and link it for iOS upstream and Android delivery. Preserve the local self-hosted examples, permissions, distinct reader accounts and negative ACL tests. Include foreground and managed service restart, login behavior, manual conflicts, transient overrides, missing macOS stderr log, and recovery when init reports an error after saving. |
| Existing installation | docs/upgrade.md and configuration reference. Stop writers, check effective environment and original protected server, private directories and backups, confirm, inspect the migrated setup, restore both files together after interruption. Document unsupported legacy cases and separate destinations. Use the compiled v1 fixture, verify destination and subscription preservation without touching owner data. |
| Changing alerts | docs/configuration.md and deploy/config.example.yml. Show v2 fields, overrides and credential conflicts. Compare single and per-project on random, reserved and prefix, directory, operator alerts, excluded projects, content, preferences, switches and queued events. Explain subscription privacy, lost state, device muting, source and presence limits. Validate the sample with real Go parsing using fixture paths. |

Update docs/acceptance.md with real-host and phone checks pending, Wi-Fi and cellular with and without upstream on Android, iOS lock screen and link reachability. Preserve contributor checks, reference the source checkout for builds and verify any docs promised to archive users are present. Check the public docs for stale commands and sensitive examples. Preserve the approved product scope and the glossary. No code changes to earlier frozen stages.

Use .goreleaser.yaml with explicit files, four snapshot tarballs, checksums, license, glossary, assets, guides, deployment samples and formula template. Run GoReleaser check and snapshot in an isolated copy. Validate each unpacked tree and its relative links, check native CLI help, syntax-check a substituted Homebrew template with fixture metadata and keep real tap installation pending. Keep the existing dist directory unchanged. No tag, tap, publication, external service or owner migration.

Capture the old README alongside rendered new README and guide sections using local GitHub-style styling. Inspect light desktop and dark narrow layouts with increased text, the logo against both themes and the Pulse mark at 16, 24 and 32 pixels. Check anchor navigation and readable code blocks, working local links and images, headings, table scrolling, and focus or keyboard access where applicable. Record renderer and real GitHub differences. Include compiled transcripts of first setup and diagnostic paths from an unpacked archive. Treat live device, hosted and native service behavior as separate acceptance items.

Check that new installs use init, copying the YAML alone fails at login, and manual T3 login is described only for migrated setups. Stop the literal hosted check after init. Use separate loopback installations for all diagnostics, foreground and publishing checks. Keep docs/deployment.md#check-phone-delivery and manual service identities local.t3pulse and t3pulse.service intact. Check the URL printed by init, link troubleshooting from README, and exercise mismatched theme preferences. Document credential conflicts, explicit allocation for token files, grant revocation after partial setup, proxy isolation and migration under the old service environment. Copy current working files including untracked sources into a clean scratch directory, never the committed tree alone. Verify init, migrate and service in the unpacked help. Exclude local review artifacts and private files.
