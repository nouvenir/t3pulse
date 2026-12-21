# Upgrade and recover an installation

Use `t3pulse migrate` once for an **unversioned config and version 1 state** on the original protected, self-hosted ntfy server. Version 2 setups already have a saved destination. New installs start with [init](../README.md#run-it-on-the-t3-host).

## Before replacing the binary

**Check directory access first.** With a protected prefix and directory enabled, a non-loopback HTTPS origin enables a second directory automatically. Check read and write permissions for both `t3-projects` and `t3-projects-android` using your prefix. Mirror any exact denies on the new topic before starting the new version. Increase the server cache from 24 to 48 hours to cover daily refreshes. Loopback publishers can set [the phone address](configuration.md#choose-subscriptions) after upgrading. The first scan replaces any pending aggregate with individual project messages.

1. Locate the running binary, service definition, [config and data paths](configuration.md#files-and-overrides). Record the service's environment privately. Stop `serve` and prevent its supervisor from restarting it. Keep the previous binary for rollback.
2. Back up the original config and data directory together, including `state.json` and `session.json`. Keep tokens private. Verify ownership. The dedicated config and data directories need mode `0700` and private files need `0600`. An old setup made with `mkdir -p` may have a `0755` config directory. Never change permissions on a shared parent directory to satisfy this check.
3. Use the **same environment as the old service**, including URL, prefix, T3 settings and path overrides. Resolve any competing [credential sources](configuration.md#publisher-credentials) first. Older versions preferred the environment token. Verify which credential belongs to the original server.
4. [Build or unpack](installation.md) the new binary separately. Run it from the build directory, keeping the old service stopped.

## Confirm the original destination

```sh
"$build/t3pulse" migrate
```

Version 1 never recorded which ntfy server received the messages. Compare the effective URL in the preview with the old service and verify that only trusted readers have access to the prefix. Check the listed overrides, Scratch and subagent settings. Press Enter to cancel if unsure. Piped input cannot confirm.

Migration makes no network requests. It writes private `.v1.bak` copies next to the config and state, replaces the state and writes the config last. It leaves `session.json` alone. The new config keeps file settings and makes old defaults explicit. Environment overrides stay in the environment. The state binds to the confirmed effective destination.

Existing project topics, pending deliveries, cursors, the directory and system topic survive. Routing becomes `per-project` with `prefix` allocation. The initial settings are `all` and `detailed`. An omitted legacy `includeScratch` means true. Project renames keep their original subscriptions.

```sh
"$build/t3pulse" doctor
"$build/t3pulse" projects
```

Inspect topics locally. If necessary, renew access with the new binary's `login` command while stopped. After verification, put the new binary at the path the service uses and [restart forwarding](deployment.md#background-services). Test a subscribed project. Keep both backups private.

## Recover safely

- **Interrupted migration.** Stop all writers. Preserve every original, backup and partially upgraded file separately. If both `config.yml.v1.bak` and `state.json.v1.bak` are complete and from this attempt, restore copies of **both** to their original paths with mode `0600`. A custom config name gets the same suffix. If either backup is missing, use the complete pre-upgrade backup. Archive the suffix files privately before retrying. Migration refuses to overwrite them.
- **Rollback.** Restore the matching old config, data and binary together while stopped. Newer deliveries may replay from an older backup. Verify the service environment and original server before starting.
- **Lost state or changed identity.** Preserve what remains. Restore a matching private backup. Neither `login` nor a copied example reconstructs assignments. If there is no usable backup, create a separate setup and subscribe again.
- **Changed destination or legacy ntfy.sh.** Migration cannot transfer subscriptions to a different host or confirm a protected prefix on ntfy.sh. Use fresh `T3PULSE_CONFIG` and `T3PULSE_DATA_DIR` paths, a new grant and credentials specific to that destination. Unset old overrides. Never copy old credentials, queued deliveries or state to the new server.

For an interrupted first installation, see [setup troubleshooting](deployment.md#troubleshooting).
