# Subscribe from the project directory

People on iPhone and Android can copy an entire ntfy message. A directory that puts every project in one body makes it hard to subscribe to just one. Keep discovery inside ntfy without a website, new services or changes to project topics.

## Phone experience

In protected per-project prefix mode with the directory enabled, subscribe to one of two directory topics. Each active project gets one minimum-priority message in each enabled directory. The title is its cleaned display label, including the localized shared Scratch label when enabled. The entire body is the stable project topic. For example, a message titled **Portal** contains only `t3-portal-a3f2`.

- On `<prefix>-projects`, copy the body and paste it into a subscription on the same server. Omit actions and click targets. A visible Subscribe button on iPhone does nothing in the tested client.
- On `<prefix>-projects-android`, add a single localized Subscribe button. It opens the project topic in ntfy and supplies the label as the display name for a new subscription. Preserve the copyable body. Existing subscriptions keep their chosen names.

The second topic exposes the same metadata. Protect both directories and all project topics before enabling discovery, including when using minimal alerts. The server's publish acknowledgement cannot confirm phone delivery.

## Addresses

The bridge always publishes to `ntfy.url`. Optional `ntfy.subscriptionUrl` names the same server as reached by the phone, for example through a tunnel. Require a non-loopback HTTPS origin without credentials, path, query or fragment. Reject invalid explicit values. Otherwise inherit a suitable publish URL. For loopback publishing with no override, keep the plain directory and warn during init, serve and doctor about the missing Android directory and how to enable it. Show the effective origin, its source and availability in human diagnostics. Preserve redacted JSON output.

## Refresh

Publish a full directory on first use and 24 hours after each successfully completed full refresh. On discovery, send just new, restored and renamed projects. Keep topic assignments across renames and archives. Removing a project is silent. An empty directory sends nothing. Earlier messages can remain in history. Use a 48-hour server cache in the example so a new phone can discover projects between refreshes.

A failed row must not cause acknowledged rows to be replayed on normal retries or a restart. Keep deliveries independent across directories. As with other alerts, a crash between server acceptance and local persistence can duplicate a message.
