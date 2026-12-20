# Replace the configuration last during migration

The state and configuration files can each be replaced atomically, but the pair cannot. [Migration](../../internal/bridge/migrate.go) backs up both originals and writes the new state first. A crash between renames leaves a legacy configuration beside version 2 state.

The [interruption test](../../internal/bridge/migrate_test.go) recreates that exact state by restoring just the old configuration. The bridge refuses the mixed installation and preserves both backups for [recovery](../upgrade.md#recover-safely).
