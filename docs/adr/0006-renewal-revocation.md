# Recheck the original grant before accepting its replacement

The T3 CLI can issue an independent grant while an operator revokes the original. [Rechecking the original after the exchange](../../cmd/t3pulse/init_test.go) lets the bridge reject the replacement if it detects that revocation. The operator still needs to [revoke all grants](../diagnostics.md#renew-t3-access) to disable access.
