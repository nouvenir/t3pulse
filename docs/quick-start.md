# Get your first alert

Get a notification on your lock screen when a T3 Code run finishes. One subscription covers all your projects, including new ones.

## Install t3pulse

Open a terminal on your Mac or Linux host under the account that runs T3 Code.

```sh
brew install nouvenir/tap/t3pulse
```

Without Homebrew, [install a release archive](installation.md#from-a-release-archive). To delegate setup, [use a coding agent](agent-setup.md).

## Set up the host

Start T3 Code. Run `t3 --version` to check the T3 Code CLI. If the command is missing, [set up the CLI](installation.md#check-t3-code).

This setup uses a random topic on ntfy.sh. No account or Docker is required. Alerts show only the event type. **Anyone who knows the topic can read or send alerts.** If you need access controls, [choose a protected server](deployment.md) before continuing.

```sh
t3pulse init
```

1. Press Enter to accept **All projects**.
2. Type `y` to grant read-only access to T3 Code.
3. Copy the topic printed under `Subscribe in ntfy on https://ntfy.sh`. Keep it private.
4. At **Run in the background at login?**, type `y` to start forwarding now and at login. Type `n` if you prefer to run it in a terminal.

## Subscribe on your phone

On your phone, install [ntfy](https://docs.ntfy.sh/subscribe/phone/) and allow notifications. Open **Subscribed topics**. Tap **+** at the top right on iPhone or the bottom right on Android.

![The add button is at the top right on iPhone and the bottom right on Android](assets/ntfy-add.png)

1. Paste your own topic. The screenshots use `t3-demo` as an example.
2. Leave **Use another server** off if your default server is ntfy.sh. If you changed the default, turn it on and enter `https://ntfy.sh`.
3. Tap **Subscribe**.

![Both topic forms show a sample name with Use another server off](assets/ntfy-subscribe.png)

## Verify delivery

Lock your phone. In the terminal on your computer, run the test.

```sh
t3pulse test
```

Look for **Test notification** on the lock screen before opening ntfy. If it never appears or only shows up inside the app, [check phone delivery](diagnostics.md#check-phone-delivery).

## Start forwarding

The test sends a message even if forwarding is off. If you chose **y** at the background prompt, skip this command. If you chose **n**, run it and leave the terminal open.

```sh
t3pulse serve
```

## Check a real run

1. Lock your phone again. In T3 Code, open a project and start a short run. For example, ask it to summarize the README.
2. Let the run finish. Wait at least ten seconds before starting another run in that thread.
3. Look for **Completed** on your lock screen. This confirms that t3pulse forwarded a real T3 event.

If the test arrived but **Completed** did not, [check forwarding and subscriptions](diagnostics.md#check-phone-delivery).

## Next steps

- [Get alerts only when T3 needs input](preferences.md)
- [Follow individual projects](projects.md)
- [Choose what appears on the lock screen](configuration.md#choose-lock-screen-content)
