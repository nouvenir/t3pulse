# Backup and recovery

Your phone follows specific topics. To keep those subscriptions working after a disk failure, save the bridge's configuration and state together. A new setup can assign different topics.

## Back up the bridge

1. Stop [background forwarding](background.md) or press Ctrl+C in the terminal running `t3pulse serve`. Keep the bridge stopped until the copy finishes.
2. Save the [config and data directory](configuration.md#files-and-overrides) together, including `state.json` and `session.json`. Record custom paths and environment overrides privately.
3. Store the backup securely. The session grants read access to T3. Keep the [publisher credentials](configuration.md#publisher-credentials) in a secure location and record where to restore them.
4. Restart forwarding.

## Restore a backup

1. Stop forwarding and preserve any remaining files separately. Restore a matching config and data directory from the same backup. Give the service account ownership. Use mode `0700` for dedicated directories and `0600` for private files.
2. Check that the T3 environment, ntfy server, credentials and overrides match the backup. Restoring older state can replay alerts.
3. Run [`t3pulse doctor`](cli.md#doctor) privately. If the grant expired, [renew access](diagnostics.md#renew-t3-access) while forwarding is stopped. Check [`t3pulse projects`](cli.md#projects) against the topics on your phone.
4. [Restart forwarding](background.md) and [test a locked phone](diagnostics.md#check-phone-delivery).

## Start a separate setup

Use a separate setup if you lost the topic assignments or want to change the destination. Renewing access cannot reconstruct lost assignments.

Stop the current bridge. Choose new, private paths for `T3PULSE_CONFIG` and `T3PULSE_DATA_DIR`. Clear overrides for the previous server and follow [setup](quick-start.md#set-up-the-host) with credentials for the intended destination. Keep the previous state and queued deliveries separate. Subscribe to the new topics and verify delivery.
