# Choose a notification server

Run [t3pulse](installation.md) on the T3 Code host. Only ntfy needs to be reachable from the phone for notifications. The bridge uses outbound connections and a temporary loopback callback during authorization.

Choose where ntfy runs before [initializing the bridge](cli.md#init). You can follow every project or select individual feeds with any server. The [in-app project directory](projects.md#add-a-project-from-your-phone) requires a protected prefix on a self-hosted server.

| I want to… | Start here |
| --- | --- |
| Try alerts without an account | [Public ntfy.sh](#anonymous-ntfysh) |
| Restrict access without hosting ntfy | [Reserved topics](#reserved-topics-on-ntfysh) |
| Run ntfy on a LAN or VPN | [Self-hosted ntfy](self-hosting.md) |
| Reach my server away from home without a phone VPN | [Cloudflare Tunnel](tunnel.md) |

## Anonymous ntfy.sh

Run `t3pulse init`. No server or ntfy account is needed. Choose **All projects** for one random topic or **Per project** for a different random topic per project. Keep topic names private. Anyone with a name can read and publish. Alerts contain only the event type by default.

For a single feed, [subscribe to the printed topic](quick-start.md#subscribe-on-your-phone) in the ntfy app on ntfy.sh. For separate feeds, [find a project on the host](projects.md#find-your-project-on-the-host). [Test your phone](diagnostics.md#check-phone-delivery).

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

[Configure ntfy and reader accounts](self-hosting.md). For the [project directory](projects.md#enable-the-project-directory), protect both directory topics before starting the bridge.

## Cloudflare Tunnel

[Route a notification hostname to ntfy](tunnel.md) if your phone needs access without a VPN. Your T3 environment can stay private.

## Check phone delivery

Lock your phone and [send a test](diagnostics.md#check-phone-delivery). If messages appear only when ntfy opens, follow the [iPhone](iphone.md) or [Android](android.md) checks.

## Renew T3 access

If forwarding stopped because the grant expired, [renew the grant and restart](diagnostics.md#renew-t3-access).
