# Diagnose a missing alert

Run these commands in a private terminal on the T3 host, using the same account and [paths](configuration.md#files-and-overrides) as the bridge.

```sh
t3pulse doctor
t3pulse projects
```

[`doctor`](cli.md#doctor) checks the connections. Check the subscription against the listed topic and your phone’s server address. If the bridge publishes over loopback, the phone needs the [HTTPS address](configuration.md#set-the-phone-address) instead. Keep topic names out of logs and screenshots.

## Check phone delivery

1. Put ntfy in the background and lock the phone. Run `t3pulse test` for a single feed or `t3pulse test TOPIC` for a subscribed project.
2. Check the lock screen before opening ntfy. If you use several phones, check each one. Confirm the server and topic match and the subscription is unmuted on each phone.
3. Repeat after 15 minutes with the screen locked. Try cellular too if you rely on alerts away from home.

A successful `doctor` checks connectivity. A successful `test` confirms that ntfy accepted the message. Only the phone can confirm receipt. A message that appears only after you open ntfy counts as a missed lock-screen alert.

- **The test arrived but real alerts did not.** Check [forwarding](background.md), [notification preferences](preferences.md) and the [project subscription](projects.md). The test command can run while the bridge is stopped.
- **The alert appears only inside ntfy.** Follow the [iPhone](iphone.md) or [Android](android.md) checks on the affected phone.
- **The alert arrived but tapping did nothing.** [Check the thread link](threads.md#verify-the-destination).

## Troubleshooting

| Symptom | What to check |
| --- | --- |
| Setup reports a file error after granting access | Check `t3pulse doctor` and `t3pulse projects` privately before retrying. If complete, run in the foreground or repair service installation. If partial, preserve files, revoke the new grant in T3 and use fresh paths. |
| Android directory missing | Check [the phone address](configuration.md#set-the-phone-address) in the text report from `t3pulse doctor`. The plain directory also works on Android. |
| No active projects | Start forwarding. Wait for discovery and check the selected T3 environment. For reserved topics, assign the listed IDs. |
| Test rejected or no lock-screen alert | Verify write access, topic and subscription, then [check phone delivery](#check-phone-delivery). A health check never publishes. |
| Manager error | Check the current login session and definition ownership. Run `t3pulse service status` with the original paths. Retry removal after fixing the manager. Never delete an unfamiliar service file. |
| Destination or state mismatch | Stop forwarding. [Restore the matching files](recovery.md#restore-a-backup) and check the server address. |

## Renew T3 access

Local mode uses the T3 CLI for read-only pairing. T3 Code 0.1.16 grants [30-day sessions](https://github.com/pingdotgg/t3code/blob/v0.1.16/apps/server/src/auth/EnvironmentAuth.ts#L88-L90). During the last 72 hours t3pulse checks the old grant before and after obtaining a replacement. Grants can overlap. If access expires, stop forwarding, run `t3pulse login` and restart. Check the local runtime origin and environment if T3 moved.

To disable access, stop the bridge first and revoke all its grants in T3. An account trusted to run the T3 CLI can still create a new grant.
