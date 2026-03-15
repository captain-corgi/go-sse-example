# Product Backlogs Index

## Purpose

This folder is the project-manager view of the Go GraphQL-SSE AI Chat BFF roadmap. It translates the existing PRD, DDD, and TDD documents into a delivery backlog with stable feature IDs, story IDs, priorities, rough points, and dependency ordering.

## Shared Conventions

- Feature IDs: `F01` through `F07`
- Story IDs: `<FeatureID>-USNN`
- Priority: `P0` critical, `P1` important, `P2` follow-on
- Points: rough planning estimate only, not a commitment
- Status legend:
  - `Drafted`: documented but not implementation-ready
  - `Ready`: clear enough for implementation planning
  - `Blocked`: depends on unresolved upstream work
  - `Deferred`: explicitly outside the current delivery wave

## Portfolio View

| Feature | Name | Priority | Status | Milestone | Depends On | File |
| --- | --- | --- | --- | --- | --- | --- |
| `F01` | Identity Access | `P0` | `Ready` | `M1 Foundation` | None | [01-identity-access.md](./01-identity-access.md) |
| `F02` | Session Management | `P0` | `Ready` | `M1 Foundation` | `F01` | [02-session-management.md](./02-session-management.md) |
| `F03` | Turn Submission & Idempotency | `P0` | `Ready` | `M1 Foundation` | `F01`, `F02` | [03-turn-submission-idempotency.md](./03-turn-submission-idempotency.md) |
| `F04` | AI Gateway & Event Normalization | `P0` | `Ready` | `M2 Streaming Core` | `F03` | [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md) |
| `F05` | Chat Streaming & Replay | `P0` | `Ready` | `M2 Streaming Core` | `F03`, `F04` | [05-chat-streaming-replay.md](./05-chat-streaming-replay.md) |
| `F06` | Cancellation, Timeouts & Failures | `P1` | `Ready` | `M3 Resilience` | `F01`, `F04`, `F05` | [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `F07` | Operations & Observability | `P1` | `Ready` | `M3 Resilience` | `F01`, `F03`, `F05` | [07-operations-observability.md](./07-operations-observability.md) |

## Milestones

### `M1 Foundation`

- `F01` Identity Access
- `F02` Session Management
- `F03` Turn Submission & Idempotency

Exit target:

- authenticated users can create sessions, submit a message, and receive a stable `turnId` plus `streamId`

### `M2 Streaming Core`

- `F04` AI Gateway & Event Normalization
- `F05` Chat Streaming & Replay

Exit target:

- normalized AI output is streamed through GraphQL SSE with ordered replay via `afterSequence`

### `M3 Resilience`

- `F06` Cancellation, Timeouts & Failures
- `F07` Operations & Observability

Exit target:

- the system behaves predictably under cancellation, timeout, malformed upstream data, and operational lifecycle events

## Dependency Graph

```mermaid
flowchart LR
    F01[F01 Identity Access] --> F02[F02 Session Management]
    F01 --> F03[F03 Turn Submission & Idempotency]
    F02 --> F03
    F03 --> F04[F04 AI Gateway & Event Normalization]
    F03 --> F05[F05 Chat Streaming & Replay]
    F04 --> F05
    F04 --> F06[F06 Cancellation, Timeouts & Failures]
    F05 --> F06
    F01 --> F07[F07 Operations & Observability]
    F03 --> F07
    F05 --> F07
```

## Release Sequencing Notes

- `F01` must land first because every frontend-facing operation is authenticated and owner-scoped.
- `F03` is the bridge between the durable conversation model and the eventual stream pipeline, so it closes the foundation milestone.
- `F04` and `F05` should be designed together but implemented in order because replay depends on normalized events.
- `F06` can start once `F05` establishes stream lifecycle ownership and terminal event behavior.
- `F07` spans all features and should add only operational behavior, not new product semantics.

## Backlog Hygiene Rules

- Do not invent new GraphQL operations beyond those already listed in [../prd.md](../prd.md).
- Do not rename domain concepts defined in [../ddd.md](../ddd.md).
- If a story uncovers a product or architecture gap, record it as an assumption or candidate ADR follow-up instead of changing behavior ad hoc.
