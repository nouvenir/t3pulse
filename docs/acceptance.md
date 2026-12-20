# Acceptance checklist

Record the T3, ntfy server, phone app and OS versions. Use synthetic projects and thread titles. Keep screenshots, logs, credentials and real hostnames out of the repository.

## First notification

Start a timer with T3 Code already running. Use [a new installation](../README.md#run-it-on-the-t3-host) and a synthetic question. On iPhone and Android record elapsed time to the first locked-screen test alert separately. Aim for five minutes. Record the server acceptance time, actual arrival and any later thread opening as separate results.

1. Try a single feed with `t3pulse test` and per-project routing with `t3pulse test TOPIC`. Keep public topic names private. Verify that minimal alerts have no project, title or link.
2. Repeat the [agent setup](agent-setup.md) in a disposable home. Confirm the agent reports only sanitized diagnostics and waits for phone confirmation.
3. Try a protected topic with detailed alerts. Verify the intended readers, title and link. Check a missing reservation with other projects active. The unassigned project should stay silent.

## Before opening the tunnel

For the protected prefix tests, enable per-project routing and the directory. Use synthetic projects only.

1. Verify `t3pulse doctor` with T3 Connect off. Send a test to a saved project topic. A successful health probe cannot prove write permission.
2. Verify anonymous read and publish fail. Confirm the publisher can write but cannot read. Both phone accounts should read project topics and be denied writes. Only the operator should read the system topic.
3. Add two projects and a shared one. Check the current directory within a minute. Rename one project and check that the exact topic stays unchanged. Restart the service with the same data directory.
4. Test a question, approval, failure, completion, cancellation and child run. A completion waits 10 seconds. Start another run during that window and confirm the previous success stays silent. With the service offline, answer an outstanding question. It should stay silent on reconnect.
5. Verify lock-screen content is acceptable. Never use real secrets as test input. Confirm an archived project disappears and that shared Scratch alerts reach only its subscribers.

## Owner device checks

Start with [phone delivery](deployment.md#check-phone-delivery). On iPhone test the sample upstream setting on a reachable self-hosted server. Record whether you see the actual alert or only a wake-up placeholder. On Android [compare both upstream settings](#android-with-and-without-the-ios-relay).

The shared-server tests below assume the sample protected prefix, directory and multiple readers.

| Check | Expected result |
| --- | --- |
| iOS and Android subscriptions | Subscribe to the private server's `t3-projects` manually. Enter distinct project topics on each phone and one shared topic on both. Only selected alerts appear in ntfy. |
| Home Wi-Fi, Tailscale off | Lock both phones. Verify title, body and delivery time for a real pending question. If using split DNS, check the HTTPS certificate and LAN resolution. |
| Cellular, Tailscale off | Repeat with both screens locked. Verify ntfy can fetch the full text through the tunnel without a browser challenge. Keep T3 Connect off. |
| Thread links | On LAN, tap and verify the exact environment and thread. Repeat on cellular before and after restoring Tailscale. Include an MCP-created thread whose ID contains a colon. Record unsupported links or an unavailable host. |
| Per-device behavior | Mute one topic on one phone. Verify the other phone still receives it. Check English and Chinese, directory refresh at minimum priority, and an operator-only test. |

If the app opens but no alert arrives, [check phone delivery](deployment.md#check-phone-delivery). If the notification arrives but the link fails, troubleshoot T3 device pairing and reachability separately.

### Android with and without the iOS relay

Use an isolated self-hosted ntfy instance so testing leaves existing iPhone notifications running. Keep t3pulse and the Android app pointed at that same instance throughout. Record the Android version, ntfy app version and source (Play Store, F-Droid or APK), Instant delivery setting if visible, and battery restrictions.

1. Omit `upstream-base-url` from the test server configuration and restart ntfy. Verify the phone can reach the server and the subscription has reconnected.
2. Put ntfy in the background and lock the phone. Run `t3pulse test` for one feed or `t3pulse test TOPIC` against the subscribed project. Record when ntfy accepts the message and when the alert appears. Repeat on cellular with Wi-Fi off.
3. Set `upstream-base-url: https://ntfy.sh`, restart ntfy and repeat both checks. Keep the phone, topic, app settings, network route and idle time the same between runs.

The following results cover one Android phone running the Google Play build of ntfy with background activity allowed and one iPhone. Both subscribed to the same test topic. Only the Android app changed connection protocol. Each cell records which phones showed the alert while locked. Later delivery and exact latency were not measured.

| Server upstream and Android protocol | Locked on Wi-Fi | Locked on cellular |
| --- | --- | --- |
| Omitted, HTTP stream | Android only | Android only |
| ntfy.sh, HTTP stream | Both | Both |
| ntfy.sh, WebSockets | Both | Both |

Record elapsed time or the observation window if nothing arrived. Note separately if the message appeared only after unlocking or opening ntfy. Mark an unreachable server as a network issue. Neither a server acknowledgement nor a message visible only after refresh passes the lock-screen check.

### Follow-up phone checks

- **Separate subscriptions.** Each phone received only the test sent to its subscribed topic. Muting a shared topic on Android silenced its lock-screen alert. The message still appeared in ntfy and the iPhone still alerted.
- **Reconnection.** Android received the missed message after reconnecting without opening ntfy.
- **Project links.** On Android, a tester added a project from the directory and opened T3 from a detailed alert in ntfy history. On iPhone, tapping a detailed completion alert opened the expected thread.
- **Longer idle time.** With the upstream enabled, Android showed a completion alert after 15 minutes locked. No iPhone alert was observed at the time for that completion or the first follow-up test. A second test on the same project reached the locked iPhone without a server configuration change. The cause is unknown. The full 15-minute interval has not been repeated.

## Managed service checks

Pending on native macOS and Linux. Use a disposable account with no existing service. Follow [background setup](deployment.md#background-services).

1. Decline background operation, run in the foreground and stop with Ctrl+C. Install the managed service, check status immediately and again after a minute. Verify a real synthetic question arrives.
2. Log out and back in. Check the expected session behavior, delivery and CLI renewal environment. Check local diagnostics for each platform. Record the Linux user manager and lingering settings.
3. Uninstall and verify the job stops. Check that the config, state, tokens, session and subscriptions survive. Reinstall and verify the same topic works. Test refusal alongside the manual template separately.

## Development checks

Run from a source checkout with a fresh output directory. The release command builds local snapshots only.

```sh
gofmt -l cmd internal
go mod verify
go vet ./...
go test ./...
go test -race ./...
GOOS=linux GOARCH=amd64 go build ./...
GOOS=linux GOARCH=arm64 go build ./...
goreleaser check
goreleaser release --snapshot
```

Use Go 1.25+ and GoReleaser v2. The snapshot targets Darwin and Linux on amd64 and arm64. Check the archive checksums, unpack the archive for this host in a private temporary directory, and run its `t3pulse doctor` against a disposable configuration. The release configuration disables publishing.

The optional integration tests are for disposable fixtures only. They can create real read-only sessions and publish synthetic directories. Keep their environment variables unset for the normal unit suite.

- `T3PULSE_TEST_BASE`, `T3PULSE_TEST_URL`, `T3PULSE_TEST_CLI` and `T3PULSE_TEST_CURSOR` require a separate T3 0.1.16 base, local MCP URL, absolute CLI path and a retained cursor captured before seeding. Include managed Scratch and an ordinary project, approval and resolution, question, failed and completed runs. Leave the server idle while testing replay.
- `T3PULSE_TEST_NTFY` points to a private fixture directory with `live.yml` configured for a test publisher at `http://127.0.0.1:46439`, and `phone.token` containing a read-only token. Use a dedicated local server without upstream forwarding.

For Homebrew, [the formula template](../deploy/homebrew/t3pulse.rb.in) builds from a versioned source archive. After confirming repository ownership, a release URL and its checksum, substitute the homepage, archive URL, version and SHA-256 placeholders. Put the resulting `t3pulse.rb` in the tap's `Formula` directory. Test the formula on a clean machine before distribution. No public tap or prebuilt download is assumed.
