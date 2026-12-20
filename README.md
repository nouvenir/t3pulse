# ![t3pulse](docs/assets/logo.svg)

Get a phone alert when [T3 Code](https://t3.codes/) needs your input, finishes a run or hits an error. t3pulse runs on your Mac or Linux host with read-only access to T3. It sends notifications through [ntfy](https://ntfy.sh/).

> **t3pulse**
>
> Approval needed

[Install t3pulse](docs/installation.md) · [Upgrade an existing setup](docs/upgrade.md) · [Set up with an agent](docs/agent-setup.md)

## Run it on the T3 host

Start T3 Code and install the [ntfy app](https://docs.ntfy.sh/subscribe/phone/) on your phone. The quickest setup uses ntfy.sh. You can skip Docker, an ntfy account and T3 Connect.

**Anyone who knows the random topic can read or send alerts.** Keep it private. The default alert omits project names, thread titles and links. For access controls, [choose a protected topic](docs/deployment.md).

1. Run `t3pulse init` as the user running T3. Press Enter for one subscription and approve read-only access. Choose background operation if you want alerts whenever you log in.
2. In ntfy, subscribe to the topic printed by setup. Leave the server set to `ntfy.sh`.
3. Lock your phone and run `t3pulse test`. Look for **Test notification** before reopening ntfy. A successful command means the server accepted the message. [No alert?](docs/deployment.md#check-phone-delivery)
4. If you declined background operation, run `t3pulse serve` and leave it running.

## Choose your setup

| You want | Start here |
| --- | --- |
| One feed or a separate subscription per project | [Anonymous ntfy.sh](docs/deployment.md#anonymous-ntfysh) |
| Private topics without running a server | [Reserved topics on ntfy.sh](docs/deployment.md#reserved-topics-on-ntfysh) |
| Your own server on a LAN or VPN | [Self-hosted ntfy](docs/deployment.md#self-hosted-ntfy) |
| Access away from home without a phone VPN | [Cloudflare Tunnel](docs/deployment.md#cloudflare-tunnel) |

All four setups support both routing choices. Each phone can mute its own subscriptions. To silence completions for everyone, set `notifications.preference` to `action-required`. Opening a thread on your computer or phone leaves notifications enabled.

**Self-hosting?** Set up [iPhone wake-ups](docs/deployment.md#iphone) if any subscriber uses an iPhone. [Android](docs/deployment.md#android) connects directly to your server. Opening a thread also requires a connection to T3.

## Set up with an agent

Open the checkout or unpacked archive on the T3 host and copy this prompt.

> Follow [`docs/agent-setup.md`](docs/agent-setup.md) to set up t3pulse. Check for an existing setup first. Ask me about privacy and authorization. Keep topics and secrets out of chat. Let me subscribe and confirm the lock-screen test.

[Configuration](docs/configuration.md) · [Background services](docs/deployment.md#background-services) · [Troubleshooting](docs/deployment.md#troubleshooting) · [Acceptance checks](docs/acceptance.md) · [Glossary](GLOSSARY.md) · [MIT license](LICENSE)
