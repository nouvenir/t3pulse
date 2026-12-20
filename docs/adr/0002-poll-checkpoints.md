# Save polled events and their cursors together

[Push notifications](../../internal/t3/mcp.go) wake the bridge. Only a poll returns a batch with its matching resume cursor. Advancing the cursor on a wake-up could skip work after a crash.

The [service loop](../../internal/bridge/service.go) keeps the last saved snapshot separate while it applies a batch. It saves changed cursors and pending deliveries together before publishing. An idle poll that leaves the snapshot unchanged costs a comparison but avoids a file sync and rename.
