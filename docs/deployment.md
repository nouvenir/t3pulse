# Deploy t3pulse

Keep t3pulse on the T3 host under the same OS account. Only ntfy needs to be reachable from the phones. The bridge makes outbound connections and opens an ephemeral loopback listener during OAuth.

## Configure ntfy

Use the [Compose example](../deploy/ntfy/compose.yml) or a server-capable [ntfy package](https://docs.ntfy.sh/install/). Both use the [server example](../deploy/ntfy/server.example.yml). Compose runs only ntfy. Keep T3 and t3pulse on the host for automatic renewal.

1. Replace `https://notify.example.com` with the exact HTTPS origin your phones will use. Keep the cache longer than the six-hour directory refresh. For a local-only test without a proxy, set `behind-proxy: false`, remove `upstream-base-url` and use a loopback base URL.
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

4. Save just the issued token in the configured `ntfy.tokenFile`. The file must be a regular file with mode 0600. Use a private directory and keep credentials out of shell history and source control. An alternative is `T3PULSE_NTFY_TOKEN`. An explicitly set environment value takes precedence, even if empty. To rotate, issue a replacement, change the file, restart t3pulse, verify a test delivery and revoke the previous token.
5. Follow [Run it on the T3 host](../README.md#run-it-on-the-t3-host). The operator phone uses the operator account. Other phones use their individual reader accounts. Confirm anonymous denial, read-only access and operator isolation before exposing ntfy.

## Receive notifications away from home

Create a [Cloudflare Tunnel](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/) on the ntfy host. In the tunnel's published routes, map your notification hostname to `http://127.0.0.1:8080` for the sample host setup. Run cloudflared on the host. Keep the origin on loopback and leave T3, `/mcp` and the CLI private. A browser sign-in challenge in front of ntfy can block mobile API requests. Use ntfy authentication and default deny. Cloudflare terminates TLS and can see the contents. This setup has no end-to-end encryption.

For [iOS instant notifications](https://docs.ntfy.sh/config/#ios-instant-notifications), keep `upstream-base-url: https://ntfy.sh`. The self-hosted server sends a wake-up request with a message ID. Firebase and APNs wake the app, which retrieves the body from your server. The public base URL must match the one the app subscribes to. Without the upstream, iOS delivery may be delayed by hours. Android can connect to the private ntfy service using the same HTTPS hostname.

The example uses [ntfy proxy handling](https://docs.ntfy.sh/config/#behind-a-proxy-tls-etc) and [Cloudflare’s client IP header](https://developers.cloudflare.com/fundamentals/reference/http-headers/#cf-connecting-ip) to separate authentication limits. Without these settings, failed phone logins can rate-limit the local publisher too. Only trust this header when the origin is reachable exclusively by trusted local processes and the authenticated tunnel. Keep visitor IP forwarding enabled. If you add a LAN reverse proxy, have it discard any incoming `CF-Connecting-IP` and set the header to the actual client address. Never expose this listener directly to untrusted clients.

At home, you can point that hostname at a LAN HTTPS proxy using local DNS. The proxy needs a certificate trusted by the phones and a route to ntfy. Without split DNS, the public tunnel still works from home. T3 chooses its own [remote connection](https://t3.codes/docs/remote-access). To open a thread away from home, make sure the device has a route to T3, for example over Tailscale. Receiving the ntfy message does not require that route.

## Service configuration

Use the [YAML sample](../deploy/config.example.yml). Run one bridge per T3 environment with a distinct data directory and topic prefix. Change the ACLs to match any custom prefix. Avoid overlapping prefixes. For example, `t3-*` also grants access to `t3-work-system`. Use HTTPS for remote URLs. Use the server origin only for ntfy and include `/mcp` for T3. Neither URL accepts a path prefix, username, query string or fragment.

| Setting | Override or rule |
| --- | --- |
| Configuration and state | `T3PULSE_CONFIG` defaults to `~/.config/t3pulse/config.yml`. `T3PULSE_DATA_DIR` defaults to `~/.local/state/t3pulse`. |
| Local T3 | `T3PULSE_T3_URL`, `T3PULSE_T3_CLI`, `T3PULSE_T3_BASE_DIR`. The CLI and base directory must both be absolute. |
| Manual T3 | Remove `t3.cli` and `t3.baseDir`. Set top-level `environment` and `scratchRoot` or `T3PULSE_ENVIRONMENT` and `T3PULSE_SCRATCH_ROOT`. Use the server's `userdata/environment-id` and the absolute path to its managed `scratch` folder, even when excluding Scratch. |
| ntfy | `T3PULSE_NTFY_URL`, `T3PULSE_NTFY_TOKEN_FILE`, `T3PULSE_NTFY_TOKEN` and `T3PULSE_TOPIC_PREFIX`. |
| Notifications | `T3PULSE_LANGUAGE` accepts `en` or `zh`. `T3PULSE_COMPLETION_DELAY` and `T3PULSE_MAX_REPLAY_AGE` take Go durations. Replay must exceed the delay and be at most 24h. `T3PULSE_INCLUDE_SCRATCH` and `T3PULSE_INCLUDE_SUBAGENTS` accept booleans. |

Overrides win over YAML. Even with all values supplied by the environment, provide a YAML document such as `{}`. Manual OAuth requires a local graphical browser, `open` on macOS or `xdg-open` on Linux, and a loopback callback. Select read-only access. Manual mode requires another login before expiry. Use automatic local mode on headless hosts.

### macOS

Edit the absolute paths in the [LaunchAgent](../deploy/launchd/local.t3pulse.plist), including `PATH`. Run login and doctor first. Copy the edited file to `~/Library/LaunchAgents/local.t3pulse.plist` and run the following commands from your logged-in session.

```sh
plutil -lint "$HOME/Library/LaunchAgents/local.t3pulse.plist"
launchctl bootstrap "gui/$(id -u)" "$HOME/Library/LaunchAgents/local.t3pulse.plist"
```

The agent runs at login. To stop it before reauthorizing, run `launchctl bootout "gui/$(id -u)/local.t3pulse"`. After login, run the bootstrap command again. Check `~/Library/Logs/t3pulse.log` for errors. If the agent exits unexpectedly, investigate and restart it with `launchctl kickstart "gui/$(id -u)/local.t3pulse"`.

### Linux

After login and doctor, install the [user unit](../deploy/systemd/t3pulse.service) at `~/.config/systemd/user/t3pulse.service`. Check the binary path and the service’s `PATH` for the local T3 CLI and its runtime, then run `systemctl --user daemon-reload` and `systemctl --user enable --now t3pulse`. Check logs with `journalctl --user -u t3pulse`. Use `systemctl --user stop t3pulse` before a manual login and `systemctl --user start t3pulse` afterwards. A user service needs an active user manager. If the account should keep running services after logout and host policy permits it, run `loginctl enable-linger "$USER"`. This affects all user services for the account. Verify the service after disconnecting your SSH session.

## Protect existing subscriptions

Keep the state directory at mode 0700. Stop the service before taking a private backup of `state.json`. Keep `session.json` private and use login to replace credentials. Never put either file in Git. The state file contains project labels, permanent topic assignments, stream cursors and pending delivery identifiers. Losing it after a rename can change a topic and strand subscribers.

If the state file is corrupt, preserve it, restore a known good backup with mode 0600, and run `t3pulse projects` before restarting. An old backup can cause replay or duplicates. If an environment check fails, verify the runtime, configured identity, and data directory before restarting. If the Scratch ID changes, restore the correct T3 data and matching bridge state. If this is a deliberately new installation, use a new prefix, corresponding ACLs and a new data directory, then resubscribe. Do not overwrite the previous mappings or reuse old subscribers for a new identity.
