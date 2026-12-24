# Add a notification type

Use **Question** as a worked example. T3 reports a request with kind `user_input`. The bridge should send one localized question while the request is pending. The prompt itself must stay out of the payload.

Start with the [approval lifecycle](architecture.md#trace-an-approval-request). All the files below are in [internal/bridge](https://github.com/nouvenir/t3pulse/tree/main/internal/bridge) unless noted.

## 1. Define the behavior in a test

In `engine_test.go`, `scenario` creates two projects. Thread `two` in project `b` is waiting for input. The helper `input("a")` creates a request with ID `a`. Use a fresh request ID for each distinct request.

Start from `TestResolutionAndRetry`. Cover both orders of events before wiring in a new kind.

| Input | Expected delivery |
| --- | --- |
| Pending question on a waiting thread | One question on the selected topic |
| The same event twice | One delivery |
| Question and matching resolution in one poll | No delivery |
| A resolution while ntfy is unavailable | No stale question when delivery resumes |

## 2. Map the event

In `engine.go`, find the `t3.Input` branch of `State.apply`. It maps `user_input` to `question` and falls back to `input` when the kind is unknown. Use the existing request key so the corresponding resolution cancels the right notification.

For a new upstream event shape, first add a fixture in [internal/t3](https://github.com/nouvenir/t3pulse/tree/main/internal/t3). Decide whether it represents a pending request or a run outcome. A run outcome uses a run ID and the replay window.

## 3. Check routing and retries

In `delivery.go`, `State.notice` requires a waiting thread for a question. In `routing.go`, `discardMuted` applies the [notification preference](configuration.md#choose-when-to-hear-from-t3). A question survives all three preferences. Check both the single feed and per-project routes.

## 4. Define the phone payload

In `format.go`, supply English and Chinese labels and handle the new kind in `format`. Add the case to `TestFormat` and `TestThreadPayloadFields` in `ntfy_test.go`. Assert the entire payload so unexpected fields fail the test.

For a minimal question in English, the payload has exactly these fields.

```json
{"topic":"demo","title":"t3pulse","message":"Question"}
```

A detailed question can add the project, provider and thread title. Only include a thread link when the environment and identifiers pass the existing checks.

## 5. Verify the result

```sh
go test ./internal/bridge -run 'Test(ResolutionAndRetry|PreferencesLiveReplayAndRetries|Format|ThreadPayloadFields)$'
```

Update the [preference table](configuration.md#choose-when-to-hear-from-t3) if the event changes what users receive. Run the [full suite](testing.md) and use a synthetic request for the [phone checks](acceptance.md#first-notification).
