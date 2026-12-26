# Acceptance checklist

Record the T3, ntfy server, phone app and OS versions. Use synthetic projects and thread titles. Keep screenshots, logs, credentials and real hostnames out of the repository.

## First notification

### Five-minute first-use check

Run this after onboarding changes with someone who has never used t3pulse. Repeat with a different first-time user for each phone platform. Use a clean macOS or Linux account with Homebrew and a running T3 Code installation, its CLI and a harmless sample project. Have a phone ready with app store access. Record whether ntfy was already installed.

Give the participant only the [README](../README.md) and this task.

> Set up your phone so you can walk away from the computer and know when a T3 Code run finishes. Show me how you know it worked.

1. Start the timer when the participant opens the README. Allow linked documentation. Do not point out a link, command or setting.
2. Record the first place they hesitate, what they try next and any help they request. Pause if a real credential or private topic would be exposed.
3. Record the test notification and a real run completion separately. Stop the timer when **Completed** appears on the locked phone before anyone opens ntfy.
4. Mark **pass** only for an unassisted completion within five minutes. Record a timeout at five minutes even if the participant finishes later. Mark an unavailable tap or unreachable service as **blocked** and record where the attempt stopped.
5. Ask what they expected to see at the first point of confusion. Fix the instruction or link there and retest with a new participant.

Keep a separate record for each attempt. Use elapsed times from the same start. Mark an unobserved step as such.

| Platform and install method | Test alert on lock screen | Completed on lock screen | First obstacle or help given | Result |
| --- | --- | --- | --- | --- |
| iPhone | Pending | Pending | | Not run |
| Android | Pending | Pending | | Not run |

### Delivery checks

Use [a new installation](quick-start.md#set-up-the-host) and a synthetic question. Record the publish acknowledgement, phone delivery and any thread opening separately. A CLI test or a subscriber on the host cannot establish phone delivery.

1. Try a single feed with `t3pulse test` and per-project routing with `t3pulse test TOPIC`. Keep public topic names private. Verify that minimal alerts have no project, title or link.
2. Try a protected topic with detailed alerts. Verify the intended readers, title and link.

## Before opening the tunnel

For the protected prefix tests, enable per-project routing and the directory. Use synthetic projects only.

1. Verify `t3pulse doctor` with T3 Connect off. Send a test to a saved project topic. A successful health probe cannot prove write permission.
2. Verify anonymous read and publish fail. Confirm the publisher can write but cannot read. Both phone accounts should read project topics and be denied writes. Only the operator should read the system topic.
3. Add two projects and a shared one. Check the current directory within a minute. Rename one project and check that the exact topic stays unchanged. Restart the service with the same data directory.
4. Test a question, approval, failure, completion, cancellation and child run. A completion waits 10 seconds. Start another run during that window and confirm the previous success stays silent. With the service offline, answer an outstanding question. It should stay silent on reconnect.
5. Verify lock-screen content is acceptable. Never use real secrets as test input. Confirm an archived project is absent from the next full refresh and that shared Scratch alerts reach only its subscribers.

### Project directory checks

Use the [directory setup](projects.md#enable-the-project-directory) on a disposable server. Check both paths before testing on phones.

1. Publish over loopback without a phone address. Confirm `t3pulse doctor` warns that the Android directory is disabled. Verify `t3pulse projects` lists only the plain directory alongside the system and project topics.
2. Set [the phone address](configuration.md#set-the-phone-address) and restart. Verify the text report shows the explicit address and the JSON report omits both URLs. Confirm both directories appear.
3. With minimal alerts, verify each directory still shows one message per active project. Rename a project and confirm only its entry updates in each directory. The topic must stay the same.

## Owner device checks

Start with [phone delivery](diagnostics.md#check-phone-delivery). On iPhone test the sample upstream setting on a reachable self-hosted server. Record whether you see the actual alert or only a wake-up placeholder. On Android [compare both upstream settings](#android-with-and-without-the-ios-relay).

The shared-server tests below assume the sample protected prefix, directory and multiple readers.

| Check | Expected result |
| --- | --- |
| iOS and Android subscriptions | On iPhone, copy a message from `t3-projects` and verify only the topic is copied and no action appears. On Android, tap **Subscribe** in `t3-projects-android`. Verify the new subscription uses the project name and correct server. Repeat with a non-default HTTPS port and a Unicode project name. Verify only selected alerts arrive. |
| Home Wi-Fi, Tailscale off | Lock both phones. Verify title, body and delivery time for a real pending question. If using split DNS, check the HTTPS certificate and LAN resolution. |
| Cellular, Tailscale off | Repeat with both screens locked. Verify ntfy can fetch the full text through the tunnel without a browser challenge. Keep T3 Connect off. |
| Thread links | On LAN, tap and verify the exact environment and thread. Repeat on cellular before and after restoring Tailscale. Include an MCP-created thread whose ID contains a colon. Record unsupported links or an unavailable host. |
| Per-device behavior | Mute one topic on one phone. Verify the other phone still receives it. Check English and Chinese, directory refresh at minimum priority, and an operator-only test. |

If the app opens but no alert arrives, [check phone delivery](diagnostics.md#check-phone-delivery). If the notification arrives but the link fails, troubleshoot T3 device pairing and reachability separately.

### Android with and without the iOS relay

Use an isolated self-hosted ntfy instance so testing leaves existing iPhone notifications running. Keep t3pulse and the Android app pointed at that same instance throughout. Record the Android version, ntfy app version and source (Play Store, F-Droid or APK), Instant delivery setting if visible, and battery restrictions.

1. Omit `upstream-base-url` from the test server configuration and restart ntfy. Verify the phone can reach the server and the subscription has reconnected.
2. Put ntfy in the background and lock the phone. Run `t3pulse test` for one feed or `t3pulse test TOPIC` against the subscribed project. Record when ntfy accepts the message and when the alert appears. Repeat on cellular with Wi-Fi off.
3. Set `upstream-base-url: https://ntfy.sh`, restart ntfy and repeat both checks. Keep the phone, topic, app settings, network route and idle time the same between runs.

The following results cover one Android phone running the Google Play build of ntfy with background activity allowed and one iPhone. Both subscribed to the same test topic. Only the Android app changed connection protocol. Each cell records which phones showed the alert while locked. Later delivery and exact latency were not measured.

| Server upstream and Android protocol | Locked on Wi-Fi | Locked on cellular |
| --- | --- | --- |
| Omitted, HTTP stream | Android only | Android only |
| ntfy.sh, HTTP stream | Both | Both |
| ntfy.sh, WebSockets | Both | Both |

Record elapsed time or the observation window if nothing arrived. Note separately if the message appeared only after unlocking or opening ntfy. Mark an unreachable server as a network issue. Neither a server acknowledgement nor a message visible only after refresh passes the lock-screen check.

### Follow-up phone checks

- **Separate subscriptions.** Each phone received only the test sent to its subscribed topic. Muting a shared topic on Android silenced its lock-screen alert. The message still appeared in ntfy and the iPhone still alerted.
- **Reconnection.** Android received the missed message after reconnecting without opening ntfy.
- **Project links.** On Android, a tester added a project from the directory and opened T3 from a detailed alert in ntfy history. On iPhone, tapping a detailed completion alert opened the expected thread.
- **Longer idle time.** With the upstream enabled, Android showed a completion alert after 15 minutes locked. No iPhone alert was observed at the time for that completion or the first follow-up test. A second test on the same project reached the locked iPhone without a server configuration change. The cause is unknown. The full 15-minute interval has not been repeated.

## Managed service checks

Pending on native macOS and Linux. Use a disposable account with no existing service. Follow [background setup](background.md).

1. Decline background operation, run in the foreground and stop with Ctrl+C. Install the managed service, check status immediately and again after a minute. Verify a real synthetic question arrives.
2. Log out and back in. Check the expected session behavior, delivery and CLI renewal environment. Check local diagnostics for each platform. Record the Linux user manager and lingering settings.
3. Uninstall and verify the job stops. Check that the config, state, tokens, session and subscriptions survive. Reinstall and verify the same topic works. Test refusal alongside the manual template separately.

## Development checks

See the [development guide](development.md) for local checks, integration fixtures and release builds.
