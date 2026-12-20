# t3pulse

## Engineering principles

- Keep the bridge read-only toward T3 Code.
- Preserve existing topic assignments across project renames.
- Never expose credentials, prompts or command contents in notifications.
- Keep code and configuration comment-free. Record non-obvious decisions in [numbered ADRs](docs/adr/). Run `go test ./internal/lint` to check the rule. Remove baseline entries as comments disappear and never add new ones.
- Run gofmt, go vet ./... and go test -race ./... before finishing changes.
- Keep documentation, examples and configuration suitable for public release.

## References

- For development, read the [domain guide](docs/agents/domain.md).
- For issues, follow the [tracker conventions](docs/agents/issue-tracker.md).
- For triage, use the [standard labels](docs/agents/triage-labels.md).
