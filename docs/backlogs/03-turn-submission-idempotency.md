# F03 Backlog: Turn Submission & Idempotency

## Feature Goal

Accept a user message through `submitChatMessage`, persist the `ChatTurn`, enforce `clientRequestId` idempotency, and return the `turnId` plus `streamId` needed for later streaming.

## Expected Outcome

- duplicate submissions do not create duplicate turns
- turn state is durable before upstream relay begins
- the FE receives a stable handoff from mutation to subscription

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F03-US01` | `P0` | `5` | `F01`, `F02` | Persist a user turn through `submitChatMessage` |
| `F03-US02` | `P0` | `5` | `F03-US01` | Enforce `clientRequestId` idempotency per `(subjectId, sessionId)` |
| `F03-US03` | `P0` | `3` | `F03-US01` | Create `streamId` and initial stream status for FE handoff |
| `F03-US04` | `P1` | `3` | `F03-US01`, `F03-US02`, `F03-US03` | Record transactional submission failures safely |

## User Stories

### `F03-US01` Persist Turn Through Mutation

As an authenticated user, I need `submitChatMessage` to create a durable `ChatTurn` so that my request exists before any upstream AI work starts.

Acceptance criteria:

- the mutation validates session ownership before creating a turn
- the turn stores the submitted user content and references the owning session
- the mutation fails cleanly if the target session cannot accept new turns

### `F03-US02` Idempotent Submission

As the frontend, I need `clientRequestId` idempotency so that retries do not create duplicate turns or duplicate stream orchestration.

Acceptance criteria:

- `(subjectId, sessionId, clientRequestId)` is unique
- a retry with the same key returns the original `turnId` and `streamId`
- idempotency is resolved against durable state instead of in-memory request tracking

### `F03-US03` Return Stream Handoff Data

As the frontend, I need `turnId`, `streamId`, and initial stream status in the mutation response so that I can subscribe to the stream immediately.

Acceptance criteria:

- the mutation response contains the identifiers needed for `chatStream(streamId, afterSequence)`
- initial stream status is stable even before the first upstream event arrives
- the mutation response does not block on full AI generation

### `F03-US04` Safe Transactional Failure Handling

As QA and operations, I need durable and observable mutation failure behavior so that partial submission failures are not mistaken for successful turns.

Acceptance criteria:

- transactional persistence errors fail the mutation without creating ambiguous duplicate state
- idempotency reservation and turn creation are coordinated safely
- failure paths capture request correlation without logging raw secrets

## Non-Goals And Deferred Items

- batching multiple user messages into one submission
- attachment uploads beyond metadata references
- optimistic stream-start guarantees before the upstream adapter exists

## Delivery Risks

- idempotency can break if reservation and turn persistence are split across inconsistent transaction boundaries
- mutation latency can creep upward if it waits on upstream generation instead of handing off to stream orchestration

## Assumptions

- `clientRequestId` is supplied by the FE for every submit request
- the upstream relay is triggered after turn persistence, not before

## Rollout Notes

- implementation should land before the upstream adapter and streaming features so the FE can integrate the command path early
- treat repeated submit retries as a standard product scenario, not an exceptional path
