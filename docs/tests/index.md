# Test Plan Index

## Purpose

This folder is the quality-engineering view of the Go GraphQL-SSE AI Chat BFF. It expands the high-level testing strategy in [../tdd.md](../tdd.md) into feature-level test plans that trace back to backlog stories, technical designs, and PRD acceptance criteria.

## Shared Conventions

- Feature IDs: `F01` to `F07`
- Test case IDs: `<FeatureID>-TCNN`
- PRD acceptance criteria references:
  - `AC1` authenticated happy path
  - `AC2` idempotent retry
  - `AC3` replay after reconnect
  - `AC4` cancellation propagation
  - `AC5` validation failure handling
  - `AC6` ownership enforcement
  - `AC7` upstream timeout and unavailable handling
  - `AC8` terminal outcome visible in session detail
  - `AC9` safe logs and traces
  - `AC10` terminology and contract consistency

## Test Environments

| Environment | Purpose | Dependencies | Notes |
| --- | --- | --- | --- |
| `unit` | fast domain and adapter checks | none or in-memory doubles | runs on every change |
| `contract` | FE GraphQL and upstream AI contract validation | schema snapshots, JSON Schema, fixtures | catches breaking boundary changes |
| `integration` | end-to-end feature behavior | Postgres, Redis, mock AI service | covers ownership, replay, and failure paths |
| `load` | performance and concurrency checks | same as integration plus load harness | validates streaming and replay behavior under pressure |

## Traceability Rules

- Every feature file references its backlog story IDs and PRD acceptance criteria.
- Every test case identifies its intended automation mode.
- Contract tests validate both external boundaries:
  - FE-facing GraphQL contract
  - upstream AI REST and SSE contract
- Named fixtures must be deterministic and safe to store in `testdata` during implementation.

## PRD Acceptance Matrix

| PRD AC | Summary | Features | Test Files |
| --- | --- | --- | --- |
| `AC1` | authenticated user can create, submit, stream, and complete | `F01`, `F02`, `F03`, `F05` | [01-identity-access.md](./01-identity-access.md), [02-session-management.md](./02-session-management.md), [03-turn-submission-idempotency.md](./03-turn-submission-idempotency.md), [05-chat-streaming-replay.md](./05-chat-streaming-replay.md) |
| `AC2` | duplicate submit returns original identifiers | `F03` | [03-turn-submission-idempotency.md](./03-turn-submission-idempotency.md) |
| `AC3` | reconnect after `afterSequence` replays ordered events | `F05` | [05-chat-streaming-replay.md](./05-chat-streaming-replay.md) |
| `AC4` | cancel stops upstream and returns `STREAM_CANCELLED` | `F06` | [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `AC5` | malformed upstream data becomes `VALIDATION_FAILED` | `F04`, `F06` | [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md), [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `AC6` | cross-user query, stream, and cancel are blocked | `F01`, `F02`, `F05`, `F06` | [01-identity-access.md](./01-identity-access.md), [02-session-management.md](./02-session-management.md), [05-chat-streaming-replay.md](./05-chat-streaming-replay.md), [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `AC7` | upstream timeout and unavailability yield stable failure codes | `F04`, `F06` | [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md), [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `AC8` | terminal outcomes remain visible in session detail | `F02`, `F06` | [02-session-management.md](./02-session-management.md), [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `AC9` | logs and traces exclude sensitive material | `F01`, `F04`, `F07` | [01-identity-access.md](./01-identity-access.md), [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md), [07-operations-observability.md](./07-operations-observability.md) |
| `AC10` | terminology and contract stay consistent | `F03`, `F04`, `F05` | [03-turn-submission-idempotency.md](./03-turn-submission-idempotency.md), [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md), [05-chat-streaming-replay.md](./05-chat-streaming-replay.md) |

## Entry And Exit Criteria

Entry criteria:

- feature backlog and technical design documents exist and reference the same IDs
- required deterministic fixtures are defined for the feature
- environment dependencies are available for the intended automation level

Exit criteria:

- all `P0` and `P1` automated scenarios for the feature pass
- contract tests for touched boundaries pass without compatibility drift
- negative-path and observability checks pass
- any deferred manual checks are explicitly recorded and risk-accepted
