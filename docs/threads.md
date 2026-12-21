# Open a thread from your phone

A detailed alert can take you back to the exact T3 Code thread. You need both a working [ntfy subscription](quick-start.md) and a phone paired with the T3 environment that produced the alert.

## Enable thread links

1. Confirm that you trust everyone who can read the topic. Detailed alerts can reveal project and thread titles. Use a [protected topic](deployment.md#reserved-topics-on-ntfysh) for private work.
2. Check [lock-screen content](configuration.md#choose-lock-screen-content). Protected setups default to `detailed`. If needed, set `notifications.content` to `detailed` and [restart forwarding](background.md#restart-forwarding).
3. Open T3 Code on the phone and check that the same environment is reachable. Away from home, check your [T3 remote connection](https://t3.codes/docs/remote-access).

## Verify the destination

Start a run with a recognizable, non-sensitive title. Leave an approval request pending. Tap the alert in ntfy and confirm the environment and thread before responding in T3 Code.

If a message arrives but the thread stays closed, check [which alerts carry links](concepts.md#opening-a-thread). A test notification checks delivery only. **Subscribe** in a project directory opens an ntfy topic. It never opens or approves a T3 request.
