# Save pending alerts and poll cursors together

Only a poll pairs a batch with its resume cursor. Advancing on a stream wake-up could skip alerts after a crash.

The bridge [saves the cursor and pending alerts together before publishing](../../internal/bridge/pages_test.go). A crash after ntfy accepts an alert but before the bridge records success can cause a duplicate.
