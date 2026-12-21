# Project directory implementation plan

Use one vertical UI phase. Routing, the queue and payload must agree on a single project and destination. Shipping either half alone would send misleading messages. Review the complete plan and the phase before implementation.

## Phase 1. Directory delivery and operator experience

1. Resolve the phone origin once through shared Config logic in internal/bridge/config.go. Reuse t3.Origin, validate host and port, reject loopback and unspecified addresses, and never use the override for requests or credentials. Surface it through the init option, plain doctor, serve warning, projects and test in cmd/t3pulse and internal/bridge/projects.go. Leave doctor JSON unchanged.
2. Replace aggregate directory notices in internal/bridge/engine.go, delivery.go and format.go with one pending delivery per project and destination. Keep the generic publisher retry and acknowledgement checks. Use current labels and topics on dispatch. Encode the display query parameter, preserving Unicode, plus signs and delimiters. Continue to sanitize labels and enforce payload budgets.
3. Update deploy samples, release checks, configuration, deployment and acceptance guides. Cover ACLs, the new Android topic, stale entries, cache retention and address selection. No live deployment or changes to existing installations.

### State and invariants

Preserve the strict state schema and existing project bindings. Derive changes by comparing the previous Active map with the reconciled one after successful polling. Replace the old aggregate queue entry and ignore its legacy DirectoryAt for scheduling. Use existing Seen entries under a dedicated directory namespace for per-destination full refresh times. Include the effective phone origin in the Android marker identity. Protect these markers from thread replay expiry and remove obsolete markers and pending work on disable or configuration changes.

An absent marker starts a full pass. A zero timestamp denotes a pass in progress. Store each pending directory item with the project ID and destination in its key, distinguish full items from deltas and coalesce overlapping work. Only unfinished full items delay completion. Advance the timestamp after the last full item succeeds or becomes ineligible, including an empty pass. Deltas never advance it. Persist the queue with poll cursors before sending, and each outcome before moving on. Treat a permanent 400 or 413 as terminal for this pass, report the rejection and let the next daily pass try again. Dispatch ordinary alerts first. If an ordinary alert needs retry, yield directory work for that cycle. A retry pauses remaining rows for that directory through its backoff, including newly queued rows. Preserve the other directory’s progress.

| Settings or change | Expected result |
| --- | --- |
| Directory off, single, random or reserved | No directory work or warnings. Keep existing invalid routing checks. |
| Enabled and phone origin unavailable | Plain directory only, actionable warning |
| Valid explicit or inherited HTTPS | Both directories, explicit origin wins |
| Invalid explicit origin | Config error without echoing secrets |
| First scan, upgrade or newly enabled destination | Full pass for that destination |
| New, restored or renamed during a pass | Coalesce with an outstanding row or enqueue a delta |
| Archive or delete | Drop stale work, retain the topic |
| Retry or restart | Keep outstanding rows and their due times, skip acknowledged rows |

### Acceptance and tests

- Use deterministic Go tests with a fake clock and source, reloaded state and HTTP fixtures. Exercise 24-hour boundaries, failures on just one destination, changed labels and address changes. Test prompt warnings, CLI topics, redaction, minimum priority and exact JSON actions in both languages.
- Compare real CLI output with existing help, projects and doctor formatting. Inspect terminal captures with synthetic data, including disabled, invalid and enabled states, narrow and dark/light presentations. Follow the approved spec for interaction. The original iPhone screenshots show the crowded list and a prototype with a dead button. Earlier phone trials confirm the copy and Android deep link contracts. Verify the outgoing payloads using a local fixture. Native ntfy rendering belongs to the external clients. Explicitly record unavailable device checks and do not send live messages.
- Run gofmt, go build, go vet, go test and race tests. Inspect the diff and use the review gate for a full review and any required verification. Keep evidence outside the repo.

### Phase 1 review details

Keep Kind directory for both flavors, encoding full versus delta and destination in pending keys. Write markers only after all fallible reads and recovery, compare cleaned localized labels and clear the legacy aggregate on the first successful scan. Skip identical messages for renames that do not change a visible label. Use the existing per-delivery due times to persist retry pauses. Check normalized localhost variants and forbid explicit ntfy.sh for a protected directory. Treat a configured address as an operator assertion about the phone's route, without resolving DNS.

Add docs/upgrade.md and a migrate preview warning for the new directory. Existing prefix installations must protect both directory topics before updating, including any explicit denial for the plain directory. Warn on serve without leaking private topics in logs. Do not change permissions or credentials automatically.

Test the deployed v2 shape with nonzero DirectoryAt and a pending aggregate, a migrated v1 fixture, failed recovery, marker survival after the replay interval, alert ordering, rate limits, terminal 400/413 and deferred retry. Reference the phone trial with redacted host and unknown app versions. Compare actual CLI transcripts and loopback HTTP captures with the approved outputs. Include plain help, projects, warnings and operator errors. A fixture cannot certify the third-party apps.

Test a zero marker across restart and finish a pass when the last item is removed or terminally rejected. Yield only on an alert retry in the current dispatch. Document the daily traffic burst and unverified device combinations for ports and Unicode. Use before.txt and before.png in the review scratch directory as the formatting baseline, and capture disabled and invalid settings separately.
