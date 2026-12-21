# Reach ntfy through Cloudflare Tunnel

Use the [same self-hosted setup](self-hosting.md) to receive alerts away from home without a phone VPN. Verify the access rules before exposing ntfy.

Create a [Cloudflare Tunnel](https://developers.cloudflare.com/tunnel/concepts/routing/) on the ntfy host. In the tunnel's published routes, map your notification hostname to `http://127.0.0.1:8080` for the sample host setup. Run cloudflared on the host. Keep the origin on loopback and leave T3, `/mcp` and the CLI private. A browser sign-in challenge in front of ntfy can block mobile API requests. Use ntfy authentication and default deny. Cloudflare terminates TLS and can see the contents. This setup has no end-to-end encryption.

The example uses [ntfy proxy handling](https://docs.ntfy.sh/config/#behind-a-proxy-tls-etc) and [Cloudflare’s client IP header](https://developers.cloudflare.com/fundamentals/reference/http-headers/#cf-connecting-ip) to separate authentication limits. Without these settings, failed phone logins can rate-limit the local publisher too. Only trust this header when the origin is reachable exclusively by trusted local processes and the authenticated tunnel. Keep visitor IP forwarding enabled. If you add a LAN reverse proxy, have it discard any incoming `CF-Connecting-IP` and set the header to the actual client address. Never expose this listener directly to untrusted clients.

At home, you can point that hostname at a LAN HTTPS proxy using local DNS. The proxy needs a certificate trusted by the phones and a route to ntfy. Without split DNS, the public tunnel still works from home. T3 chooses its own [remote connection](https://t3.codes/docs/remote-access). To open a thread away from home, make sure the device has a route to T3, for example over Tailscale. Receiving the ntfy message does not require that route.

## Check the route from your phone

1. In ntfy, [subscribe on the private server](self-hosting.md#subscribe-to-a-private-server) using the HTTPS hostname. For Android directory links, [check the phone address](configuration.md#set-the-phone-address).
2. Turn off Wi-Fi and lock your phone. [Send a test](diagnostics.md#check-phone-delivery) over cellular before trying a real alert.
3. If the notification arrives but you cannot open the thread, [check the T3 connection](threads.md).
