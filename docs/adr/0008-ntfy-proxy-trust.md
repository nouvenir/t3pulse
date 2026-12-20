# Trust the client IP header only on a private ntfy origin

The [ntfy example](../../deploy/ntfy/server.example.yml) uses `CF-Connecting-IP` so failed phone logins do not consume the local publisher's authentication limit. A client with direct access to the listener could supply its own value.

Keep the listener private. Only trust the header when the [tunnel or proxy](../deployment.md#cloudflare-tunnel) controls its value. Otherwise disable `behind-proxy`.
