# Replace the configuration last during migration

The config and state files cannot be replaced atomically as a pair. Writing state first leaves the legacy config in place if the [migration stops between writes](../../internal/bridge/migrate_test.go). The bridge refuses that config before it can start forwarding, leaving both backups available for [recovery](../upgrade.md#recover-safely).
