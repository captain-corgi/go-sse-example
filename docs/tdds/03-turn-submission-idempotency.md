# F03 Technical Design: Turn Submission & Idempotency

## Purpose And Scope

This feature defines the durable command path for `submitChatMessage`: validate session ownership, reserve `clientRequestId`, persist the `ChatTurn`, create the `streamId`, and return the handoff payload required by the later stream subscription.

## Traceability

- Backlog stories: `F03-US01`, `F03-US02`, `F03-US03`, `F03-US04`
- DDD contexts: `Conversation`, `StreamRelay`
- ADRs: [ADR-0004](../adr/0004-submit-then-stream-flow.md)

## Touched Interfaces

- GraphQL operations:
  - `Mutation.submitChatMessage`
- Domain types:
  - `ChatSession`
  - `ChatTurn`
  - `ChatStream`
  - `FailureReason`
- Ports:
  - `ChatRepository`
  - `IdempotencyRepository`
  - stream orchestration handoff into `StreamRelay`

## Layer Responsibilities

- `domain`
  - define turn invariants, including one `streamId` per turn
  - define idempotent submission semantics at the business level
- `application`
  - orchestrate session ownership checks
  - reserve or resolve `clientRequestId`
  - persist turn plus initial stream metadata in one transactional flow
- `adapters`
  - GraphQL mutation resolver
  - Postgres repository implementations for turns and idempotency
- `platform`
  - transaction boundary and request correlation
  - stream handoff trigger after successful commit

## Submission Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant GQL as GraphQL Resolver
    participant APP as TurnSubmissionService
    participant REPO as ChatRepository
    participant IDEMP as IdempotencyRepository
    participant DB as Postgres
    participant RELAY as StreamCoordinator

    FE->>GQL: submitChatMessage(sessionId, clientRequestId, content)
    GQL->>APP: Submit turn
    APP->>REPO: Check session ownership/state
    REPO->>DB: SELECT session
    DB-->>REPO: session row
    APP->>IDEMP: Reserve or resolve clientRequestId
    IDEMP->>DB: INSERT/SELECT idempotency key
    DB-->>IDEMP: reserved or existing mapping
    APP->>REPO: Insert ChatTurn and initial ChatStream metadata
    REPO->>DB: INSERT turn + stream seed
    DB-->>REPO: persisted identifiers
    APP->>RELAY: Start stream orchestration after commit
    APP-->>GQL: turnId + streamId + initial status
    GQL-->>FE: submitChatMessage payload
```

## Idempotency Decision Flow

```mermaid
flowchart TD
    A[submitChatMessage] --> B{clientRequestId already reserved?}
    B -- no --> C[Reserve idempotency key]
    C --> D[Persist turn and stream seed]
    D --> E[Return new turnId and streamId]
    B -- yes --> F{mapping already points to completed submit?}
    F -- yes --> G[Return original turnId and streamId]
    F -- no --> H[Fail safely with retryable internal error]
```

## Storage And State Impact

- Postgres owns:
  - durable `ChatTurn`
  - `clientRequestId` reservation and resolution
  - initial stream metadata sufficient for later replay and terminal audit linkage
- Redis is not written directly by this feature.

## Failure Modes And Security Notes

- session ownership failure -> authorization failure
- non-existent or closed session -> business error
- idempotency collision with an existing completed turn -> return prior identifiers
- transaction failure after reservation but before turn persistence -> return a retryable failure and avoid duplicate turn creation

## Observability Notes

- emit counters for new submissions vs idempotent replays
- include `sessionId`, `turnId`, `streamId`, and `clientRequestId` hashes or redacted forms where needed
- capture mutation latency separately from downstream AI generation latency

## Implementation Constraints

- do not wait for full upstream AI generation inside the mutation response path
- keep idempotency resolution durable, not process-local
- make the stream handoff post-commit so the FE never gets a `streamId` for a non-existent turn
