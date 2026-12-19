# t3pulse

When two people share a T3 Code server, they often want alerts for different projects. t3pulse publishes a directory and one [ntfy](https://docs.ntfy.sh/) topic per project. Subscribe to the projects you care about on each phone. Adding a project in T3 requires no routing changes on the server.

For example, a notification might say **portal · Codex** and **Approval needed · Fix authentication middleware**. Open the thread in T3 to respond. The bridge only requests read access. It runs without T3 Connect.

## Run it on the T3 host

Use macOS or Linux, a running T3 Code server with its `t3` CLI, and a private ntfy server. This version targets T3 Code 0.1.16 and the 2026-07-28 [MCP events protocol](https://t3.codes/docs/outside-agents). The local integration tests used ntfy 2.38.4.

1. [Set up ntfy](docs/deployment.md#configure-ntfy) with Docker Compose or a native server package. Save the publisher token in a file only you can read. Keep the T3 and ntfy credentials separate.
2. Build from source with Go 1.25 or later and copy the [example configuration](deploy/config.example.yml). Use a new configuration path or keep your existing file.

   ```sh
   mkdir -p "$HOME/.local/bin" "$HOME/.config/t3pulse"
   go build -trimpath -o "$HOME/.local/bin/t3pulse" ./cmd/t3pulse
   cp -n deploy/config.example.yml "$HOME/.config/t3pulse/config.yml"
   export PATH="$HOME/.local/bin:$PATH"
   command -v t3
   ```

   If you unpacked a snapshot for your OS and CPU, replace the build command with `install -m 755 ./t3pulse "$HOME/.local/bin/t3pulse"`. Verify the archive checksum first.

3. Replace the example paths and ports. Use absolute paths without `~`. Set `t3.baseDir` to the T3 data directory containing `userdata`. Use its `userdata/server-runtime.json` origin followed by `/mcp`. Automatic renewal requires a matching `127.0.0.1` origin with an explicit port. The example uses 3773. Check your own runtime file before starting.
4. Run these commands as the same OS user that runs T3. The last command stays in the foreground.

   ```sh
   t3pulse login
   t3pulse doctor
   t3pulse serve
   ```

5. In a second terminal, run `t3pulse projects`. In the ntfy app, add your private server and reader credentials. Subscribe to `t3-projects`, find a project and enter its exact topic manually. Run `t3pulse test TOPIC` with that topic. An acknowledgement means ntfy accepted the message. Check the phone separately.

Use the [deployment guide](docs/deployment.md) to configure launchd, systemd, iOS wake-ups and Cloudflare Tunnel. Follow the [acceptance checklist](docs/acceptance.md) before relying on notifications away from home.

## Choose what reaches each phone

The bridge scans the project list at startup, every minute and on activity. The directory uses minimum priority and refreshes on a change or after six hours. Read all parts with the same timestamp. If a part needs a retry, earlier parts can appear twice.

The first assignment might look like `t3-portal-a3f2`. Renaming the project changes the display label and keeps the same topic. A new project gets a new topic even if it reuses a name or directory. The shared Scratch topic is `t3-scratch`. Anyone subscribed to it may see either person's thread titles. Use `includeScratch: false` to exclude it on the server.

Subscriptions are a preference. The sample ACL lets each household reader subscribe to any project. Use separate environments and access policies if projects need to be private from each other. The operator can also subscribe to `t3-system` for connection, event history and authorization issues.

| Event | Default behavior |
| --- | --- |
| Approval or question | Send when pending. A recovered wait with no verified type says “Needs input”. |
| Failed run | Send immediately. |
| Completed run | Wait 10 seconds. Check that the same run is still the latest, completed and free of pending input. |
| Interrupted, cancelled or subagent run | Stay silent. |

Notifications stay enabled when a desktop or web client is open. Device mute settings apply independently. Project and thread titles can contain sensitive data and appear on lock screens. t3pulse excludes transcripts, command bodies, request contents and error details. Keep sensitive information out of titles. A thread link is included only when its destination can be validated. Phone support for the link still needs [device testing](docs/acceptance.md).

## Authorization and recovery

In local mode, `login` uses the local CLI to create a one-time read-only pairing code and exchanges it through OAuth with PKCE. T3 0.1.16 issues a [30-day MCP session](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/auth/EnvironmentAuth.ts#L88-L90). Within the last 72 hours, `serve` checks the old session, obtains a new grant and checks the old one again before switching. The OS account must be trusted to run the local CLI. Each replacement creates a separate session. Older grants can overlap until expiry.

If access expires or is revoked, stop the service, run `t3pulse login` and restart it. To disable access entirely, stop the service first and revoke all t3pulse sessions in T3. The CLI still has the local user's ability to create new grants. A machine that sleeps through the renewal window needs an explicit login.

The first start checks current waits and skips historical run results. After downtime, only the last five minutes of terminal events are eligible by default. Lost event history triggers a current-state scan. Intermediate transitions and simultaneous waits on one thread may be unrecoverable. A crash after ntfy accepts a message but before the bridge records the acknowledgement can cause a duplicate. The publisher retries network and authorization failures with backoff. A 400 or 413 is a permanent rejection. Check the local service logs when ntfy itself is unavailable.

## Development

Run `go test ./...`, `go test -race ./...` and `go vet ./...`. Default tests use local fixtures and loopback HTTP servers. The optional live tests require disposable services with seeded milestones. See [testing and packaging](docs/acceptance.md#development-checks) for the prerequisites and release boundary.

[MIT license](LICENSE)
