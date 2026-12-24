# Architecture

t3pulse runs beside T3 Code. Its read-only grant lets it observe a run. Publishing uses a separate connection to ntfy. A phone can receive an alert while it has no route to the T3 host.

![T3 Code and t3pulse share a host. The notification goes through ntfy to iPhone and Android.](assets/architecture.svg)

## Where to start reading

| Package | Responsibility |
| --- | --- |
| [cmd/t3pulse](https://github.com/nouvenir/t3pulse/tree/main/cmd/t3pulse) | Command parsing, setup, service installation, diagnostics and T3 access |
| [internal/t3](https://github.com/nouvenir/t3pulse/tree/main/internal/t3) | Local runtime discovery, authentication and the MCP client |
| [internal/bridge](https://github.com/nouvenir/t3pulse/tree/main/internal/bridge) | Project topics, event reconciliation, pending work and ntfy delivery |
| [internal/private](https://github.com/nouvenir/t3pulse/tree/main/internal/private) | Checks on private directories and files |

## Trace an approval request

Suppose a run asks to execute a command. You answer on the computer before the phone gets a notification. Where should the bridge suppress the alert?

1. **Read the event.** A stream wakes the service. In `internal/t3/mcp.go`, `Session.Poll` returns a batch and its resume cursor. The bridge also reads the current threads.
2. **Check whether anyone still needs to act.** In `internal/bridge/engine.go`, `State.apply` pairs requests with resolutions by thread and request ID. A resolution clears the pending request. A thread that no longer needs input stays silent.
3. **Save progress.** The service records pending deliveries and cursors together before publishing. After a restart it can resume pending work even if the source event has already scrolled out of the current batch.
4. **Check again before sending.** In `delivery.go`, `State.notice` checks the current thread and selects the destination. If the thread no longer needs input, the bridge drops the pending alert before retrying.
5. **Publish.** `format.go` builds the minimal or detailed message. `ntfy.go` checks the server response. A [publish acknowledgement](concepts.md#what-a-delivery-test-proves) allows the bridge to retire that delivery. A crash before saving the acknowledgement can cause a duplicate.

Run the [resolution and retry tests](testing.md#choose-a-test) before changing this path.

## Trace a project directory update

Use the [phone guide](projects.md#add-a-project-from-your-phone) to compare the two message formats. In `internal/bridge`, follow a rename through these files.

1. `projects.go` keeps the saved project topic. `directory.go` compares the visible project labels and schedules a message for each enabled directory when the label changes.
2. `delivery.go` processes alerts before directory messages. Each directory tracks its own retries and full refresh time. A retry should leave acknowledged entries alone.
3. `format.go` puts the project topic in the message body. Only the Android directory adds a `view` action. Check that its `ntfy://` link preserves the phone host and port and encodes the display name.

Run the focused tests below, then use the [device checklist](acceptance.md#owner-device-checks) to verify copying and subscribing.

```sh
go test ./internal/bridge ./cmd/t3pulse -run 'Test(Directory|PhoneOrigin)'
```

## Design decisions

- [Why save pending alerts and poll cursors together?](https://github.com/nouvenir/t3pulse/blob/main/docs/adr/0002-poll-checkpoints.md) Advancing a cursor on a stream wake-up could skip alerts.
- [Why keep a topic when a project disappears?](https://github.com/nouvenir/t3pulse/blob/main/docs/adr/0003-project-topic-reconciliation.md) Reusing a topic can expose a different project to old subscribers.
- [Why recheck the original grant?](https://github.com/nouvenir/t3pulse/blob/main/docs/adr/0006-renewal-revocation.md) An operator can revoke access while a replacement is being issued.

[Add a notification type](add-notification.md) · [Run the tests](testing.md)
