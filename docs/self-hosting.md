# Host your own ntfy server

Choose this for a LAN or VPN. The phone needs an HTTPS route to ntfy, for example a trusted reverse proxy at `https://notify.example.com`. Point the proxy at the loopback listener below. Configure the proxy to support persistent connections. Match the server's `base-url` to the exact origin the phone uses.

The bridge can publish locally to `http://127.0.0.1:8080` when it shares the host. **On the phone, enter the HTTPS address**, even if setup prints loopback. Use a reader account on the phone. If ntfy runs on a different host, give `--ntfy-url` its reachable HTTPS origin instead.

## Configure ntfy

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

4. Save the publisher token in a [private token file](configuration.md#publisher-credentials) at `~/.config/t3pulse/publisher.token`. Check that anonymous users cannot read or publish, the publisher can only write, and readers cannot publish. The sample gives every reader access to every project, including any enabled Scratch topic. Use different rules or servers if projects need isolation.

## Connect t3pulse

Choose **one** setup below for a new installation. If you already use a protected prefix, [edit the existing config](projects.md#enable-the-project-directory).

**Without a directory.** Choose a single feed or separate feeds at the prompt.

```sh
t3pulse init --ntfy-url http://127.0.0.1:8080 \
  --allocation prefix --topic-prefix t3 \
  --token-file "$HOME/.config/t3pulse/publisher.token"
```

**With a directory for both phones.** First [protect both directories](projects.md#enable-the-project-directory). Replace `https://notify.example.com` with the address phones use for this server. The bridge publishes locally.

```sh
t3pulse init --ntfy-url http://127.0.0.1:8080 \
  --allocation prefix --topic-prefix t3 \
  --token-file "$HOME/.config/t3pulse/publisher.token" \
  --strategy per-project --directory \
  --subscription-url https://notify.example.com
```

Start forwarding and check [the phone address](configuration.md#set-the-phone-address) before adding subscriptions.

## Subscribe to a private server

1. Tap **+** in ntfy. Enter the topic printed by [`t3pulse projects`](cli.md#projects). For a directory, choose `t3-projects` on iPhone or `t3-projects-android` on Android if available. Substitute your prefix.
2. Turn on **Use another server**. Enter the HTTPS origin your phone can reach and tap **Subscribe**.
3. If prompted, sign in with the reader account. Keep the publisher token on the host. If you chose a directory, [add a project](projects.md#add-a-project-from-your-phone) before you [test your phone](diagnostics.md#check-phone-delivery).

![Private server forms with t3-projects on iPhone and t3-projects-android on Android](assets/ntfy-self.png)

*Use your own server and topic. The iPhone form explains the [wake-up setting](iphone.md). Android enables instant delivery automatically for a custom server.*

<details>
<summary>What does the iPhone login prompt look like?</summary>

<img src="./assets/ntfy-login.png" alt="Login required on iPhone with empty Username and Password fields" width="320" loading="lazy">

</details>

## Plan for multiple readers

A daily refresh with both directories enabled sends two messages per active project in a burst, plus incremental updates as projects change. Budget for server limits and iPhone wake-up requests. If you deny a reader access to `t3-projects`, deny `t3-projects-android` too.

The operator can subscribe to `t3-system` in per-project mode. In single mode everyone on the shared topic receives system alerts. Keep prefixes distinct. A rule for `t3-*` also grants access to `t3-work-system`.
