# F06 Backlog: Cancellation, Timeouts & Failures

## Feature Goal

Make stream interruption behavior predictable by supporting user-driven cancellation, upstream timeout handling, upstream availability failures, and validation-failure propagation through stable terminal events.

## Expected Outcome

- users can cancel an active `ChatStream`
- timeout and upstream availability failures become stable terminal outcomes
- failure handling does not leak provider internals

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F06-US01` | `P1` | `3` | `F05-US01`, `F05-US03` | Cancel an active stream through `cancelChatStream` |
| `F06-US02` | `P1` | `3` | `F04-US01`, `F05-US03` | Map upstream connect and idle timeouts to terminal failure codes |
| `F06-US03` | `P1` | `3` | `F04-US04`, `F05-US03` | Propagate validation failure and upstream unavailable outcomes consistently |
| `F06-US04` | `P2` | `2` | `F06-US01`, `F06-US02`, `F06-US03` | Ensure terminal failure outcomes remain queryable in session detail |

## User Stories

### `F06-US01` User Cancellation

As an authenticated user, I need to stop an in-flight response so that the UI can halt streaming and mark the turn as cancelled.

Acceptance criteria:

- `Mutation.cancelChatStream(streamId)` exists and is owner-scoped
- cancellation propagates to the relay worker and upstream AI request
- terminal stream status becomes `STREAM_CANCELLED`

### `F06-US02` Timeout Handling

As the platform, I need connect and idle timeouts to become stable failures so that the service does not hang indefinitely on upstream dependencies.

Acceptance criteria:

- upstream connect timeout uses the documented default
- upstream idle timeout uses the documented default
- timeout failures map to stable codes and terminate the stream exactly once

### `F06-US03` Validation And Availability Failure Propagation

As the frontend and QA team, I need failure categories to be explicit so that malformed upstream data and unavailable upstream services are distinguishable.

Acceptance criteria:

- malformed provider data results in terminal `VALIDATION_FAILED`
- upstream dependency failures map to stable failure codes without leaking raw payloads
- failure events remain consistent with the `ChatEvent` contract

### `F06-US04` Queryable Terminal Failure Outcome

As a user reopening a session, I need failed or cancelled turns to remain visible in session detail so that conversation history stays coherent.

Acceptance criteria:

- terminal failure or cancellation summary persists beyond the live connection
- session detail surfaces the final status for the affected `ChatTurn`
- failed turns do not disappear because replay retention expires later

## Non-Goals And Deferred Items

- automatic retry of failed upstream streams
- crash-resume of an already-open upstream stream after server restart
- end-user remediation workflows beyond stable error display

## Delivery Risks

- cancellation races can produce double terminal events if stream lifecycle ownership is weak
- timeout behavior can vary across adapters and transports if defaults are not centralized

## Assumptions

- terminal outcome persistence is handled alongside turn state updates
- the FE will stop listening after terminal cancellation or failure events

## Rollout Notes

- validate timeout and cancellation behavior in pre-production with deterministic slow and stalled fixtures
- treat failure-code stability as part of the public FE contract
