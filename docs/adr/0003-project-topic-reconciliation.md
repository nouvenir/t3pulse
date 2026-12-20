# Update active projects and their topics together

A single-topic installation can have active projects without individual topics. When switching to per-project routing with automatic allocation, [clear the active list](../../internal/bridge/routing.go) and retain the saved assignments. The first scan rebuilds the list and fills in missing topics. With reserved allocation, projects without topics stay visible so the operator can assign them.

[Reconciliation](../../internal/bridge/projects.go) stages changes until the entire scan succeeds. Even a Scratch identity conflict on the last project must leave the previous list and assignments intact. Otherwise a rejected scan could change where subscribers receive alerts.
