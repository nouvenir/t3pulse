# Choose where alerts go

Run [t3pulse](installation.md) on the T3 Code host. Only ntfy needs to be reachable from the phone for notifications. The bridge uses outbound connections and a temporary loopback callback during authorization.

Choose one setup below. Every setup supports [one feed or separate projects](configuration.md#choose-subscriptions). Run `init` once. If you already have an installation, [check the upgrade guide](upgrade.md) first.

## Anonymous ntfy.sh

Run `t3pulse init`. No server or ntfy account is needed. Choose **All projects** for one random topic or **Per project** for a different random topic per project. Keep topic names private. Anyone with a name can read and publish. Alerts contain only the event type by default.

For a single feed, subscribe to the printed topic in the ntfy app on ntfy.sh. For separate feeds, start forwarding and run `t3pulse projects` privately to discover topics. [Test your phone](#check-phone-delivery).

## Reserved topics on ntfy.sh

Use this if you want access controls without running ntfy yourself.

1. [Reserve a topic](https://ntfy.sh/#pricing) in your account and restrict access. Verify that strangers cannot subscribe or publish. Sign in on your phone with a reader account that can access it.
2. Create a publisher access token. Save just the token in a private file, for example `~/.config/t3pulse/publisher.token`. Use mode `0700` on the dedicated directory and `0600` on the file. Keep it out of command history. Unset both ntfy token environment variables.
3. Replace `my-reserved-topic` with your reservation. The authenticated default includes project and thread titles. Add `--content minimal` to hide them.

```sh
t3pulse init --ntfy-url https://ntfy.sh \
  --allocation reserved --strategy single \
  --token-file "$HOME/.config/t3pulse/publisher.token" \
  --topic my-reserved-topic
```

For separate feeds, use `--strategy per-project` and omit `--topic`. [Assign a reservation](configuration.md#assign-reserved-topics) for each project. Test the subscribed topic. A successful publish cannot tell you who else can read it.

## Self-hosted ntfy

Choose this for a LAN or VPN. The phone needs an HTTPS route to ntfy, for example a trusted reverse proxy at `https://notify.example.com`. Point the proxy at the loopback listener below. Configure the proxy to support persistent connections. Match the server's `base-url` to the exact origin the phone uses.

The bridge can publish locally to `http://127.0.0.1:8080` when it shares the host. **On the phone, enter the HTTPS address**, even if setup prints loopback. Use a reader account on the phone. If ntfy runs on a different host, give `--ntfy-url` its reachable HTTPS origin instead.

### Configure ntfy

Use the [Compose example](../deploy/ntfy/compose.yml) or a server-capable [ntfy package](https://docs.ntfy.sh/install/). Both use the [server example](../deploy/ntfy/server.example.yml). Compose runs only ntfy. Keep T3 and t3pulse on the host for automatic renewal.

1. Replace `https://notify.example.com` with the exact HTTPS origin your phones will use. Keep the sample 48-hour cache to cover the 24-hour directory refresh. It affects all topics. For a LAN proxy, turn off proxy header trust unless that proxy sanitizes the configured header. For a local-only test without a proxy, set `behind-proxy: false`, remove `upstream-base-url` and use a loopback base URL.
2. Start the server to create its databases.

   - **Compose**. Save the edited configuration as `deploy/ntfy/server.yml`. From `deploy/ntfy`, run `docker compose up -d`. Check that `docker compose port ntfy 8080` prints `127.0.0.1:8080`. The `ntfy-data` volume holds both accounts and cached messages. Keep it when replacing the container. Prefix each command below with `docker compose exec ntfy`, for example `docker compose exec ntfy ntfy user add publisher`.
   - **Native**. Install the configuration at `/etc/ntfy/server.yml` or set `NTFY_CONFIG_FILE`. Give the ntfy service account a private writable `/var/lib/ntfy` and start the service.

3. Configure [access control](https://docs.ntfy.sh/config/#access-control) as the server account. Choose different passwords. Repeat the phone commands with a different username for each additional reader. Keep the exact system denial because the wildcard also matches the system topic.

   ```sh
   ntfy user add publisher
   ntfy user add operator
   ntfy user add phone
   ntfy access publisher 't3-*' wo
   ntfy access operator 't3-*' ro
   ntfy access phone 't3-*' ro
   ntfy access phone t3-system deny
   ntfy token add --label=t3pulse publisher
   ```

4. Save the publisher token as described [above](#reserved-topics-on-ntfysh). Check that anonymous users cannot read or publish, the publisher can only write, and readers cannot publish. The sample gives every reader access to every project, including any enabled Scratch topic. Use different rules or servers if projects need isolation.
5. Run this on the T3 host for a protected prefix. Choose one subscription or separate feeds at the prompt. Add `--strategy per-project --directory` only if every directory reader may see all project names and topics. For the loopback address below, also pass `--subscription-url https://notify.example.com` with the actual phone origin to enable Android subscription buttons.

```sh
t3pulse init --ntfy-url http://127.0.0.1:8080 \
  --allocation prefix --topic-prefix t3 \
  --token-file "$HOME/.config/t3pulse/publisher.token"
```

In the ntfy app, add the HTTPS server and sign in with a reader account. Subscribe to the topic shown during setup or [choose project topics](configuration.md#choose-subscriptions). [Test your phone](#check-phone-delivery).

A daily refresh with both directories enabled sends two messages per active project in a burst, plus incremental updates as projects change. Budget for server limits and iPhone wake-up requests. If you deny a reader access to `t3-projects`, deny `t3-projects-android` too.

The operator can subscribe to `t3-system` in per-project mode. In single mode everyone on the shared topic receives system alerts. Keep prefixes distinct. A rule for `t3-*` also grants access to `t3-work-system`.

## Cloudflare Tunnel

Use the [same self-hosted setup](#self-hosted-ntfy) to receive alerts away from home without a phone VPN. Verify the access rules before exposing ntfy.

Create a [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/concepts/routing/) on the ntfy host. In the tunnel's published routes, map your notification hostname to `http://127.0.0.1:8080` for the sample host setup. Run cloudflared on the host. Keep the origin on loopback and leave T3, `/mcp` and the CLI private. A browser sign-in challenge in front of ntfy can block mobile API requests. Use ntfy authentication and default deny. Cloudflare terminates TLS and can see the contents. This setup has no end-to-end encryption.

The example uses [ntfy proxy handling](https://docs.ntfy.sh/config/#behind-a-proxy-tls-etc) and [Cloudflare’s client IP header](https://developers.cloudflare.com/fundamentals/reference/http-headers/#cf-connecting-ip) to separate authentication limits. Without these settings, failed phone logins can rate-limit the local publisher too. Only trust this header when the origin is reachable exclusively by trusted local processes and the authenticated tunnel. Keep visitor IP forwarding enabled. If you add a LAN reverse proxy, have it discard any incoming `CF-Connecting-IP` and set the header to the actual client address. Never expose this listener directly to untrusted clients.

At home, you can point that hostname at a LAN HTTPS proxy using local DNS. The proxy needs a certificate trusted by the phones and a route to ntfy. Without split DNS, the public tunnel still works from home. T3 chooses its own [remote connection](https://t3.codes/docs/remote-access). To open a thread away from home, make sure the device has a route to T3, for example over Tailscale. Receiving the ntfy message does not require that route.

## Check phone delivery

1. Put ntfy in the background and lock the phone. Run `t3pulse test` for a single feed or `t3pulse test TOPIC` for a subscribed project.
2. Check the lock screen before opening ntfy. If you use several phones, check each one. Confirm the server and topic match and the subscription is unmuted on each phone.
3. Repeat after 15 minutes with the screen locked. Try cellular too if you rely on alerts away from home.

A successful `doctor` checks connectivity. A successful `test` confirms that ntfy accepted the message. Only the phone can confirm receipt. A message that appears only after you open ntfy counts as a missed lock-screen alert.

If you subscribe directly to ntfy.sh, skip the server settings below. If you host ntfy yourself, first check that the phone can reach the server on the network under test. The sample Compose port on `127.0.0.1` only works on the host.

### iPhone

The [ntfy iOS app (v1.7.0)](https://github.com/binwiederhier/ntfy-ios/blob/v1.7.0/ntfy/Views/Settings/SettingsView.swift) has no WebSocket selector. If you subscribe directly to ntfy.sh, there is nothing to configure here.

iOS can suspend ntfy in the background. For [timely self-hosted alerts](https://docs.ntfy.sh/config/#ios-instant-notifications), set these values in the [ntfy server configuration](../deploy/ntfy/server.example.yml). Replace the example address with the exact server URL used by the phone.

```yaml
base-url: https://notify.example.com
upstream-base-url: https://ntfy.sh
```

The server sends a wake-up request for each message to ntfy.sh with the message ID and a hash of the topic URL. Firebase and Apple Push Notification service (APNs) relay the wake-up. The phone fetches the message body directly from your server. Without the upstream, alerts can take hours.

- **Only “New message” appears.** Check the phone's access to your server, including its credentials, certificate and VPN or tunnel.
- **No alert appears.** Check notification permissions and the subscription's mute setting. Verify that the running ntfy server has the upstream enabled and check its logs for forwarding errors. Even with the upstream enabled, a quick test can pass while a [longer lock-screen check](acceptance.md#follow-up-phone-checks) fails.

### Android

For self-hosted subscriptions, Android connects directly to your ntfy server. Android alone does not need `upstream-base-url`. Keep it enabled if an iPhone also uses the server. See the [lock-screen comparison](acceptance.md#android-with-and-without-the-ios-relay).

**Alerts arrive only after unlocking or refreshing.** Check notification permissions, allow background activity for ntfy and review battery and mobile data restrictions. For ntfy.sh subscriptions, try [Instant delivery](https://docs.ntfy.sh/subscribe/phone/#instant-delivery) if available. The F-Droid build always uses instant delivery and hides the switch. Lock the phone and repeat the test after each change.

**The app shows Reconnecting.** Check [proxy support and topic permissions](https://docs.ntfy.sh/troubleshooting/). In ntfy, open **Settings → Advanced → Connection protocol**. Both **WebSockets** and **JSON stream over HTTP** worked in our tests. If your proxy cannot pass WebSocket connections, try the HTTP stream. When using WebSockets, check **Exact alarms** in the same section so ntfy can reconnect in the background.

## Background services

Run only one writer per data directory. If you decline the service prompt, keep `t3pulse serve` running in a terminal. Use Ctrl+C to stop. To apply configuration edits, stop and start forwarding again.

For a managed service, first stop foreground forwarding. Use a stable executable path. Keep only `T3PULSE_CONFIG` and `T3PULSE_DATA_DIR` among `T3PULSE_*` variables and use absolute paths. If you set `T3PULSE_T3_CLI` or `T3PULSE_T3_BASE_DIR` for discovery, unset them after setup. The paths are already in the config. Move credentials to [a private token file](configuration.md#publisher-credentials).

```sh
t3pulse service install
t3pulse service status
```

Installation starts the service immediately and requests startup at login. A running status is a snapshot. Check again after login. The job runs with a clean environment, without your shell proxy settings. If you rely on a proxy or custom runtime, use a manual service. For local renewal, the CLI directory and standard Homebrew and system paths must contain the required runtime.

One managed service is supported per account. Use the same paths for all service commands. To stop it, run `t3pulse service uninstall`. This keeps configuration, credentials, subscriptions and pending work. To restart, uninstall and run `t3pulse service install` again. If an existing manual service is detected, continue managing it yourself or unregister it and move its definition aside before installing the managed one.

### macOS

The managed LaunchAgent `io.github.revezie.t3pulse` starts in the graphical login session. It stops at logout and has no dedicated stderr log. For local diagnostics, stop the managed service and run `t3pulse serve` in the foreground. The manual template below can keep a log.

**Manual alternative.** Edit the absolute paths in the [LaunchAgent](../deploy/launchd/local.t3pulse.plist), including `PATH`. Run `t3pulse doctor` first. Copy the edited file to `~/Library/LaunchAgents/local.t3pulse.plist` and run the following commands from your logged-in session.

```sh
plutil -lint "$HOME/Library/LaunchAgents/local.t3pulse.plist"
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/local.t3pulse.plist"
```

The agent runs at login. To stop it before reauthorizing, run `launchctl bootout "gui/$(id -u)/local.t3pulse"`. After login, run the bootstrap command again. Check `~/Library/Logs/t3pulse.log` for errors. If the agent exits unexpectedly, investigate and restart it with `launchctl kickstart "gui/$(id -u)/local.t3pulse"`.

### Linux

The managed systemd user unit is `t3pulse-managed.service`. Read local reports with `journalctl --user -u t3pulse-managed.service`. User services may stop after the last logout. The installer leaves account lingering unchanged.

**Manual alternative.** After setup and a successful health check, install the [user unit](../deploy/systemd/t3pulse.service) at `~/.config/systemd/user/t3pulse.service`. Check the binary path and the service’s `PATH` for the local T3 CLI and its runtime, then run `systemctl --user daemon-reload` and `systemctl --user enable --now t3pulse`. Check logs with `journalctl --user -u t3pulse`. Use `systemctl --user stop t3pulse` before a manual login and `systemctl --user start t3pulse` afterwards. A user service needs an active user manager.

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Setup reports a file error after granting access | Check `t3pulse doctor` and `t3pulse projects` privately before retrying. If complete, run in the foreground or repair service installation. If partial, preserve files, revoke the new grant in T3 and use fresh paths. |
| No active projects | Start forwarding. Wait for discovery and check the selected T3 environment. For reserved topics, assign the listed IDs. |
| Test rejected or no lock-screen alert | Verify write access, topic and subscription, then [check phone delivery](#check-phone-delivery). A health check never publishes. |
| Manager error | Check the current login session and definition ownership. Run `t3pulse service status` with the original paths. Retry removal after fixing the manager. Never delete an unfamiliar service file. |
| Destination or state mismatch | Stop forwarding. Restore the matching files and original origin. Follow [safe recovery](upgrade.md#recover-safely). |

### Renew T3 access

Local mode uses the T3 CLI for read-only pairing. T3 Code 0.1.16 grants [30-day sessions](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/auth/EnvironmentAuth.ts#L88-L90). During the last 72 hours t3pulse checks the old grant before and after obtaining a replacement. Grants can overlap. If access expires, stop forwarding, run `t3pulse login` and restart. Check the local runtime origin and environment if T3 moved.

Migrated manual T3 setups require a local browser and a loopback callback. Choose read-only access and repeat login before expiry. New installations require the local CLI.

To disable access, stop the bridge first and revoke all its grants in T3. An account trusted to run the T3 CLI can still create a new grant.
