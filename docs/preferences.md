# Only alert me when T3 needs input

Choose `input-only` if you want approvals and questions without completion or failure alerts. Choose `action-required` to keep failures too. This changes alerts for every subscriber to this bridge.

## Change what everyone receives

For a new public feed, run [`init`](cli.md#init) with your preference and continue with [phone setup](quick-start.md#subscribe-on-your-phone).

```sh
t3pulse init --preference input-only
```

For a configured bridge, edit the existing `notifications` section in [your config](configuration.md#files-and-overrides). Leave the other fields in place.

```yaml
notifications:
  preference: input-only
```

[Restart forwarding](background.md#restart-forwarding). A routine completion should stay silent. Leave a real approval request pending and check for **Approval needed**. [`t3pulse test`](cli.md#test) still sends a test message regardless of the preference.

## Mute one phone instead

Open the subscription in ntfy. On Android, tap the bell in the topic header and choose how long to mute it. Other subscribers keep receiving alerts.

![Android topic history with Test notification and the bell menu for muting this topic](assets/ntfy-verify.png)

*The example uses a local test server. In the topic history, the bell controls only that subscription.*

See [all notification preferences](configuration.md#choose-when-to-hear-from-t3) or [limit what appears on the lock screen](configuration.md#choose-lock-screen-content).
