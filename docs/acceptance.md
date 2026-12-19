# Acceptance checklist

Record the T3, ntfy server, phone app and OS versions. Use synthetic projects and thread titles. Keep screenshots, logs, credentials and real hostnames out of the repository.

## Before opening the tunnel

1. Verify `t3pulse doctor` with T3 Connect off. Send a test to a saved project topic. A successful health probe cannot prove write permission.
2. Verify anonymous read and publish fail. Confirm the publisher can write but cannot read. Both phone accounts should read project topics and be denied writes. Only the operator should read the system topic.
3. Add two projects and a shared one. Check the current directory within a minute. Rename one project and check that the exact topic stays unchanged. Restart the service with the same data directory.
4. Test a question, approval, failure, completion, cancellation and child run. A completion waits 10 seconds. Start another run during that window and confirm the previous success stays silent. With the service offline, answer an outstanding question. It should stay silent on reconnect.
5. Verify lock-screen content is acceptable. Never use real secrets as test input. Confirm an archived project disappears and that shared Scratch alerts reach only its subscribers.

## Owner device checks

| Check | Expected result |
| --- | --- |
| iOS and Android subscriptions | Subscribe to the private server's `t3-projects` manually. Enter distinct project topics on each phone and one shared topic on both. Only selected alerts appear in ntfy. |
| Home Wi-Fi, Tailscale off | Lock both phones. Verify title, body and delivery time for a real pending question. If using split DNS, check the HTTPS certificate and LAN resolution. |
| Cellular, Tailscale off | Repeat with both screens locked. Verify ntfy can fetch the full text through the tunnel without a browser challenge. Keep T3 Connect off. |
| Thread links | On LAN, tap and verify the exact environment and thread. Repeat on cellular before and after restoring Tailscale. Include an MCP-created thread whose ID contains a colon. Record unsupported links or an unavailable host. |
| Per-device behavior | Mute one topic on one phone. Verify the other phone still receives it. Check English and Chinese, directory refresh at minimum priority, and an operator-only test. |

If the app opens but no alert arrives, check phone notification permissions, topic and server spelling, account ACLs, battery or background restrictions, and whether an alert is in ntfy's cache. Check the configured public origin and iOS wake-up settings in the [deployment guide](deployment.md). If the notification arrives but the link fails, troubleshoot T3 device pairing and reachability separately.

## Development checks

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

## Deployment checks

On macOS with OrbStack, the Compose test used ntfy 2.38.4 on `127.0.0.1:46439` with upstream forwarding disabled. After recreating the container with the same volume, the reader retrieved all six directory parts with identical message IDs, titles and bodies. All 24 read and write checks passed before and after recreation across the publisher, operator, phone and anonymous clients.

Two checks still need the target hosts. Run the Linux user service, log out and reconnect, and check startup, permissions and SIGTERM. Check LaunchAgent behavior after a fresh macOS login.
