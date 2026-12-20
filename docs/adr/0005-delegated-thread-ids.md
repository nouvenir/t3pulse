# Preserve escaped colons in delegated thread IDs

A delegated thread ID can contain a command ID with literal `%3A` sequences. [Validate](../../internal/t3/mcp.go) these as colons but keep the original bytes for lookups. Decoding them in storage changes the identity of the thread.

When constructing a link, escape the whole ID once. The [delegated thread test](../../internal/bridge/pages_test.go) checks that `%3A` travels as `%253A` and returns to its original form when the link is decoded.
