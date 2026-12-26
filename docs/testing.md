# Testing

Start with Go 1.25 or later. From the checkout root, run the same checks as [CI](https://github.com/nouvenir/t3pulse/blob/main/.github/workflows/ci.yml).

```sh
go mod verify
go vet ./...
go test -race ./...
go run ./cmd/t3pulse --help
```

Leave the integration variables below unset. The local suite needs neither a running T3 host nor an ntfy account.

## Choose a test

| Change | Start with |
| --- | --- |
| Commands, setup or services | `go test ./cmd/t3pulse` |
| Replay, routing or delivery | `go test ./internal/bridge` |
| T3 discovery or authentication | `go test ./internal/t3` |
| Examples and archive contents | `go test ./internal/lint` |
| Request resolution and pending retries | `go test ./internal/bridge -run TestResolutionAndRetry` |

## Verify phone behavior

For onboarding changes, run the [five-minute first-use check](acceptance.md#five-minute-first-use-check) with a new participant on each platform.

Use the [device checklist](acceptance.md#owner-device-checks) with synthetic projects. Record phone delivery separately from server acceptance. A local unit test cannot tell whether a locked phone showed an alert.

## Integration fixtures

The optional integration tests are for disposable fixtures only. They can create real read-only sessions and publish synthetic directories. Keep their environment variables unset for the normal unit suite.

- `T3PULSE_TEST_BASE`, `T3PULSE_TEST_URL`, `T3PULSE_TEST_CLI` and `T3PULSE_TEST_CURSOR` require a separate T3 0.1.16 base, local MCP URL, absolute CLI path and a retained cursor captured before seeding. Include managed Scratch and an ordinary project, approval and resolution, question, failed and completed runs. Leave the server idle while testing replay.
- `T3PULSE_TEST_NTFY` points to a private fixture directory with `live.yml` configured for a test publisher at `http://127.0.0.1:46439`, and `phone.token` containing a read-only token. Use a dedicated local server without upstream forwarding.
