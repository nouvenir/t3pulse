# Troubleshoot Android notifications

For self-hosted subscriptions, Android connects directly to your ntfy server. Android alone does not need `upstream-base-url`. Keep it enabled if an iPhone also uses the server. See the [lock-screen comparison](acceptance.md#android-with-and-without-the-ios-relay).

**Alerts arrive only after unlocking or refreshing.** Check notification permissions, allow background activity for ntfy and review battery and mobile data restrictions. For ntfy.sh subscriptions, try [Instant delivery](https://docs.ntfy.sh/subscribe/phone/#instant-delivery) if available. The F-Droid build always uses instant delivery and hides the switch. Lock the phone and repeat the test after each change.

## Check the connection protocol

**The app shows Reconnecting.** Check [proxy support and topic permissions](https://docs.ntfy.sh/troubleshooting/). From **Subscribed topics**, tap **⋮ → Settings**. Scroll to **Advanced** and tap **Connection protocol**. Both **WebSockets** and **JSON stream over HTTP** worked in our tests. If your proxy cannot pass WebSocket connections, try the HTTP stream. When using WebSockets, check **Exact alarms** in the same section so ntfy can reconnect in the background.

![Android Advanced settings and the Connection protocol choices, JSON stream over HTTP and WebSockets](assets/ntfy-protocol.png)

After each change, [send another test](diagnostics.md#check-phone-delivery) before opening ntfy. For a missing **Subscribe** button, check [which directory you joined](projects.md#add-a-project-from-your-phone).
