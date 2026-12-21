# Troubleshoot iPhone notifications

If a [locked-phone test](diagnostics.md#check-phone-delivery) appears only after opening ntfy, first check iOS notification permissions and the topic’s mute setting.

The [ntfy iOS app (v1.7.0)](https://github.com/binwiederhier/ntfy-ios/blob/v1.7.0/ntfy/Views/Settings/SettingsView.swift) has no WebSocket selector. If you subscribe directly to ntfy.sh, skip the server changes below. Check that iOS allows lock-screen alerts for ntfy.

## Enable wake-ups on a private server

iOS can suspend ntfy in the background. For [timely self-hosted alerts](https://docs.ntfy.sh/config/#ios-instant-notifications), set these values in the [ntfy server configuration](../deploy/ntfy/server.example.yml). Replace the example address with the exact server URL used by the phone.

```yaml
base-url: https://notify.example.com
upstream-base-url: https://ntfy.sh
```

The server sends a wake-up request for each message to ntfy.sh with the message ID and a hash of the topic URL. Firebase and Apple Push Notification service (APNs) relay the wake-up. The phone fetches the message body directly from your server. Without the upstream, alerts can take hours.

## Check the symptom

- **Only “New message” appears.** Check the phone's access to your server, including its credentials, certificate and VPN or tunnel.
- **No alert appears.** Check notification permissions and the subscription's mute setting. Verify that the running ntfy server has the upstream enabled and check its logs for forwarding errors. Even with the upstream enabled, a quick test can pass while a [longer lock-screen check](acceptance.md#follow-up-phone-checks) fails.

Restart ntfy on the server after a configuration change. Repeat the [delivery test](diagnostics.md#check-phone-delivery) with the phone locked for 15 minutes.
