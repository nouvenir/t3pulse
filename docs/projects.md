# Follow individual projects

Use separate feeds to follow **Portal** on your phone while a teammate follows **Website**. If you already have a [project directory](concepts.md#project-directory), [start on your phone](#add-a-project-from-your-phone).

## Find your project on the host

1. Choose **Per project** during [setup](cli.md#init). A new public setup can also use `t3pulse init --strategy per-project`. Already using one feed? [Switch strategies](configuration.md#switch-strategies) and restart forwarding. For [reserved topics](configuration.md#assign-reserved-topics), assign a reservation to each project.
2. Start [forwarding](quick-start.md#start-forwarding). In another terminal, run [`t3pulse projects`](cli.md#projects) privately. Find the line for your project.
3. Subscribe to that project topic on [ntfy.sh](quick-start.md#subscribe-on-your-phone) or [your own server](self-hosting.md#subscribe-to-a-private-server). Lock the phone and run [`t3pulse test TOPIC`](cli.md#test) with the exact topic. Keep private topic names out of shared shell history.

## Add a project from your phone

Ask the operator for the [private server address](self-hosting.md#subscribe-to-a-private-server) and prefix. The examples use `t3`. If you run the bridge, [enable the project directory](#enable-the-project-directory) first.

In ntfy, tap **+**, turn on **Use another server** and enter the server address. Choose one [project directory](concepts.md#project-directory) and find the latest message for your project.

- **iPhone.** Subscribe to `t3-projects`. Tap the **Portal** message to copy its body. Return to **Subscribed topics**, tap **+** and paste the copied topic on the same server. Tap **Subscribe**.
- **Android.** Subscribe to `t3-projects-android`. Tap **Subscribe** under **Portal**. The [ntfy link](https://docs.ntfy.sh/subscribe/phone/#ntfy-links) opens the project topic. A new subscription takes the name **Portal**. An existing one keeps its display name.

![The iPhone directory shows a copyable topic under Portal. The Android directory adds a Subscribe button under each project.](assets/ntfy-directory.png)

*In this example, tapping Portal on iPhone copies only `t3-portal-a3f2`. The Android emulator uses a local test server. Use your own HTTPS address on your phone.*

**No Subscribe button?** The plain directory works on either phone. Copy the entire message body and add it as a separate topic on the same server. If the Android directory is missing, [check the phone address](configuration.md#set-the-phone-address).

**Verify the subscription.** Keep the directory for future projects. Check that the project appears separately in ntfy. Lock the phone and run [`t3pulse test TOPIC`](cli.md#test) on the host with the actual project topic. To [test a thread link](concepts.md#opening-a-thread), open a detailed alert for a real thread on a paired phone.

## Enable the project directory

Use a [self-hosted ntfy server](self-hosting.md) with `per-project` routing and `prefix` allocation. **Protect both directories and all project topics before starting the bridge.** Directory messages reveal all active project names and topics even when alert content is minimal. Mirror any explicit read restrictions on both directory topics.

- **New installation.** Follow the [protected prefix setup](self-hosting.md) with `--strategy per-project --directory`.
- **Existing per-project prefix installation.** Set `routing.directory: true` in the generated config. Check [the phone address](configuration.md#set-the-phone-address) and [restart forwarding](background.md).

Run [`t3pulse projects`](cli.md#projects) privately to see the enabled directories and current project topics. An empty directory sends nothing. Each enabled directory publishes one minimum-priority message per active project on first use and 24 hours after the previous full refresh finishes. New, restored and renamed projects appear on discovery. Archived projects disappear from future refreshes. Older entries can remain in ntfy history.

In per-project mode with the `t3` prefix, operators can subscribe to `t3-system` for system alerts. For `random` and `reserved` per-project setups, the directory and system reports stay on the host. Check [service diagnostics](diagnostics.md#troubleshooting) for outages and expiring access.
