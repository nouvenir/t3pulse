# Recheck the original grant after local renewal

The local T3 CLI can obtain a new read-only grant while someone revokes the old one. A successful exchange alone would let the bridge continue after that revocation.

[Automatic renewal](../../internal/t3/auth.go) checks the original grant before pairing and again after the exchange. If the second check fails, the bridge discards the replacement. The grants are independent, so [disabling access](../deployment.md#renew-t3-access) still requires stopping the bridge and revoking all its grants.
