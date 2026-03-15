# Technical Design Index

## Purpose

This folder is the software-architect view of the Go GraphQL-SSE AI Chat BFF. Each file deepens one feature backlog into implementation-ready technical design while staying consistent with the existing [PRD](../prd.md), [DDD](../ddd.md), [TDD delivery plan](../tdd.md), and ADR set in [../adr](../adr).

## Shared Conventions

- Feature IDs: `F01` to `F07`
- Story IDs: defined in [../backlogs](../backlogs)
- Each feature file includes:
  - purpose and scope
  - traceability to backlog stories, DDD contexts, and ADRs
  - touched GraphQL operations, domain types, and ports
  - layer responsibilities across `domain`, `application`, `adapters`, and `platform`
  - one `sequenceDiagram`
  - one additional Mermaid diagram

## Feature Mapping

| Feature | Primary Contexts | ADRs | Public Interfaces | File |
| --- | --- | --- | --- | --- |
| `F01` | `IdentityAccess` | None direct | `Query.me`, `TokenVerifier`, `Authorizer` | [01-identity-access.md](./01-identity-access.md) |
| `F02` | `Conversation`, `IdentityAccess` | None direct | `createChatSession`, `chatSessions`, `chatSession`, `ChatRepository` | [02-session-management.md](./02-session-management.md) |
| `F03` | `Conversation`, `StreamRelay` | [ADR-0004](../adr/0004-submit-then-stream-flow.md) | `submitChatMessage`, `ChatRepository`, `IdempotencyRepository` | [03-turn-submission-idempotency.md](./03-turn-submission-idempotency.md) |
| `F04` | `AIGateway`, `StreamRelay` | [ADR-0003](../adr/0003-fail-closed-upstream-validation.md) | `AIStreamClient`, `ChatEvent`, `FailureReason` | [04-ai-gateway-event-normalization.md](./04-ai-gateway-event-normalization.md) |
| `F05` | `StreamRelay`, `IdentityAccess` | [ADR-0001](../adr/0001-graphql-sse-transport.md), [ADR-0002](../adr/0002-redis-streams-replay.md) | `chatStream`, `StreamEventStore`, `StreamPublisher` | [05-chat-streaming-replay.md](./05-chat-streaming-replay.md) |
| `F06` | `StreamRelay`, `AIGateway`, `Conversation` | [ADR-0003](../adr/0003-fail-closed-upstream-validation.md), [ADR-0004](../adr/0004-submit-then-stream-flow.md) | `cancelChatStream`, `AIStreamClient`, `FailureReason` | [06-cancellation-timeouts-failures.md](./06-cancellation-timeouts-failures.md) |
| `F07` | `Platform`, all bounded contexts | [ADR-0001](../adr/0001-graphql-sse-transport.md) | health endpoints, metrics, shutdown hooks | [07-operations-observability.md](./07-operations-observability.md) |

## Shared Interface Catalog

Interfaces already established by the existing docs and reused in these designs:

- `TokenVerifier`
- `Authorizer`
- `ChatRepository`
- `IdempotencyRepository`
- `StreamEventStore`
- `StreamPublisher`
- `AIStreamClient`

Core domain types carried through these designs:

- `Subject`
- `ChatSession`
- `ChatTurn`
- `ChatStream`
- `ChatEvent`
- `FailureReason`

## Cross-Feature Design Dependencies

- `F01` defines the request identity and ownership checks required by every GraphQL operation.
- `F02` defines durable conversation containers consumed by `F03`.
- `F03` defines the command handoff from mutation to stream lifecycle and is the root dependency for `F04` and `F05`.
- `F04` defines normalized event production; `F05` depends on normalized events and never on raw provider frames.
- `F06` adds terminal stream behavior on top of the lifecycle model established in `F05`.
- `F07` must remain cross-cutting and must not introduce new product semantics.

## Design Guardrails

- Do not add new browser-facing endpoints outside the GraphQL contract already defined in [../prd.md](../prd.md).
- Do not let provider-specific SSE event types cross the `AIGateway` adapter boundary described in [../ddd.md](../ddd.md).
- If implementation discovers a real gap in an existing ADR, capture it as a candidate ADR follow-up rather than editing behavior in only one feature design.
