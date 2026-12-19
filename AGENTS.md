# t3pulse

t3pulse is a Go notification bridge from T3 Code to ntfy.

## Engineering principles

- Keep the bridge read-only toward T3 Code.
- Preserve existing topic assignments across project renames.
- Never expose credentials, prompts or command contents in notifications.
- Run gofmt, go vet ./... and go test -race ./... before finishing changes.
- Keep documentation, examples and configuration suitable for public release.

## Agent skills

### Issue tracker

Use GitHub Issues in revezie/t3pulse.
See docs/agents/issue-tracker.md.

### Triage labels

Use the five standard triage labels.
See docs/agents/triage-labels.md.

### Domain docs

Use a single bounded context.
See docs/agents/domain.md.
