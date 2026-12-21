# How alerts reach your phone

You can get an alert while your phone has no connection to T3 Code. Opening the thread is a separate step.

## The bridge

[t3pulse](index.md) runs on the computer running T3 Code. It reads T3 events with a read-only grant and sends [selected alerts](configuration.md#choose-when-to-hear-from-t3) to an ntfy server. Your phone subscribes to that server. The bridge cannot approve a request for you.

![T3 Code passes events to t3pulse on the same host. t3pulse publishes to ntfy, which delivers alerts to iPhone and Android.](assets/architecture.svg)

Your phone needs a route to ntfy to receive messages. T3 and its local MCP endpoint can stay private. On a self-hosted server, [iPhone wake-ups](iphone.md) and [Android connections](android.md) use different delivery paths.

## Topics and subscriptions

A topic is a delivery address on one ntfy server. A subscription tells one phone to listen to that address. Two phones can subscribe to the same topic and mute it independently. The [notification preference](configuration.md#choose-when-to-hear-from-t3) changes what the bridge sends to everyone.

A single feed covers future projects automatically. With [per-project routing](configuration.md#choose-subscriptions), each project has its own project topic. Renaming a project preserves its topic. A different project with the same name gets a different topic.

**Scratch** is a shared workspace outside ordinary projects. Enabling it can expose alerts from other users' threads.

## Project directory

When a teammate adds a project, how do you find its topic from your phone? A protected project directory publishes one message per active project. The title names the project. The body contains only its topic. For example, **Portal** might have the body `t3-portal-a3f2`.

The directory helps you discover projects. A separate subscription delivers each project’s alerts. [Add a project on iPhone or Android](projects.md#add-a-project-from-your-phone).

## What a delivery test proves

A **publish acknowledgement** means ntfy accepted the message. **Phone delivery** means the intended device received it. A message in the app's history after a refresh cannot tell you whether the lock screen alerted you. [Test with the screen locked](quick-start.md#verify-delivery).

## Opening a thread

A [detailed alert](configuration.md#choose-lock-screen-content) can include a link to the thread. Your device needs a connection to the matching T3 environment to open it. Minimal alerts, directory messages and tests have no thread link. [Open a thread from an alert](threads.md).
