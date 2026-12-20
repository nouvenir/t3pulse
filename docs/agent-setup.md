# Set up t3pulse with an agent

Use this guide for a local installation on macOS or Linux. The user chooses who can read alerts, approves access and verifies delivery. The agent can check connectivity and server acceptance.

## Discover before writing

1. Check `command -v t3pulse`, `t3pulse --help` and `t3 --version` locally. Keep paths out of chat. If a binary is missing, use [installation](installation.md). Confirm T3 Code is running under this account.
2. Check for the config, session and state at the [effective paths](configuration.md#files-and-overrides) without reading their contents into chat. Check for overrides by **name only**. Unset conflicting variables only with permission. Never dump the environment, local runtime files or tokens.
3. If any installation file exists, stop setup. Use `t3pulse doctor --json` for an existing installation only after the user approves contacting its configured servers. For legacy or incomplete files, use [upgrade and recovery](upgrade.md). Never delete state, repeat authorization or change servers to get past a failure.

## Ask before granting access

Explain that the default sends generic event types to a public ntfy.sh topic. Anyone who learns the topic can subscribe or publish. Offer [protected alternatives](deployment.md), a single feed or one topic per project, and [notification preferences](configuration.md). Keep defaults unless the user chooses otherwise. A token belongs in a private file the user prepares locally.

For a new installation, run each command separately after the user approves the public destination, one minimal feed and a read-only T3 grant. It grants access **without another prompt** and leaves background operation off.

```sh
t3pulse init --ntfy-url https://ntfy.sh --non-interactive
t3pulse doctor --json
```

Stop on any nonzero exit. Keep the user's subscription out of tool output. Ask them to run `t3pulse projects` in a private terminal and subscribe in ntfy. Never paste the result into a ticket or conversation. For per-project routing, start forwarding with permission first so the local list can populate. The user handles [reserved assignments](configuration.md#assign-reserved-topics) locally.

## Read the diagnostic

Expect one JSON object on stdout. Check `version` before interpreting it. A passing check looks like this, with an illustrative expiry.

```json
{
  "version": 1,
  "failure": "",
  "config": "ok",
  "sessionExpires": "2027-01-01T00:00:00Z",
  "routing": "current",
  "t3": "ok",
  "ntfy": "ok",
  "publish": "unchecked",
  "phone": "unverified"
}
```

| Result | Next step |
| --- | --- |
| `config` or `credentials` failure | Check version, file permissions and competing overrides. Never ask for a token value. |
| `session` or `state` failure | Check the selected setup and [recovery steps](upgrade.md). Keep files intact. |
| `t3` failure | Check the T3 process, access and event support. |
| `ntfy` failure | Check server reachability, TLS and authentication. |
| `routing: pending` with no failure | [Restart forwarding](deployment.md#background-services) with permission before listing or testing topics. |

An unchecked field means the check did not run. An empty expiry means no session expiry was read. The health check never publishes a notification.

## Confirm the result

After the user subscribes, ask them to lock their phone. With their permission, run `t3pulse test` once for single-topic routing. For per-project routing, have the user run `t3pulse test TOPIC` privately. Report server acceptance separately. Mark phone delivery unverified until they see the alert on the locked phone. If it fails, follow [phone delivery checks](deployment.md#check-phone-delivery).

Ask whether to leave `t3pulse serve` in the foreground or install a [background service](deployment.md#background-services). Never start a second writer. Report the selected mode, diagnostic result, test result and remaining user checks without identifiers.
