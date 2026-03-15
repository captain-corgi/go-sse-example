# F06 Technical Design: Cancellation, Timeouts & Failures

## Purpose And Scope

This feature defines how active streams end when users cancel them, when upstream dependencies time out or become unavailable, or when validation rejects upstream content. The goal is to keep terminal behavior explicit, stable, and queryable.

## Traceability

- Backlog stories: `F06-US01`, `F06-US02`, `F06-US03`, `F06-US04`
- DDD contexts: `StreamRelay`, `AIGateway`, `Conversation`
- ADRs: [ADR-0003](../adr/0003-fail-closed-upstream-validation.md), [ADR-0004](../adr/0004-submit-then-stream-flow.md)

## Touched Interfaces

- GraphQL operations:
  - `Mutation.cancelChatStream`
  - indirect behavior for `Subscription.chatStream`
- Domain types:
  - `ChatStream`
  - `ChatTurn`
  - `FailureReason`
  - `ChatEvent`
- Ports:
  - `AIStreamClient`
  - `StreamEventStore`
  - `ChatRepository`
  - `Authorizer`

## Layer Responsibilities

- `domain`
  - define terminal transition rules and stable failure code categories
- `application`
  - authorize cancellation
  - coordinate upstream cancellation and local stream termination
  - map timeout and availability conditions into `FailureReason`
- `adapters`
  - GraphQL cancellation resolver
  - upstream adapter timeout handling
  - terminal event append and publish
- `platform`
  - timeout defaults and graceful stop coordination

## Cancellation Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant GQL as GraphQL Resolver
    participant AZ as Authorizer
    participant APP as StreamCoordinator
    participant AI as AIStreamClient
    participant STORE as StreamEventStore
    participant DB as ChatRepository

    FE->>GQL: cancelChatStream(streamId)
    GQL->>AZ: CanAccessStream(subject, streamId)
    AZ-->>GQL: allow
    GQL->>APP: Cancel stream
    APP->>AI: Cancel upstream request
    AI-->>APP: cancellation acknowledged
    APP->>STORE: Append STREAM_CANCELLED terminal event
    APP->>DB: Persist terminal turn outcome
    APP-->>GQL: cancellation accepted
    GQL-->>FE: cancelChatStream result
```

## Failure Mapping Flow

```mermaid
flowchart TD
    A[Relay issue detected] --> B{User initiated cancel?}
    B -- yes --> C[STREAM_CANCELLED]
    B -- no --> D{Connect timeout?}
    D -- yes --> E[UPSTREAM_TIMEOUT]
    D -- no --> F{Idle timeout?}
    F -- yes --> E
    F -- no --> G{Validation rejected?}
    G -- yes --> H[VALIDATION_FAILED]
    G -- no --> I{Upstream unavailable?}
    I -- yes --> J[UPSTREAM_UNAVAILABLE]
    I -- no --> K[INTERNAL_ERROR]
```

## Storage And State Impact

- Append exactly one terminal event to Redis for cancel or failure outcomes.
- Persist terminal outcome summary to Postgres so session detail remains coherent after replay TTL expiry.
- Ensure `ChatTurn` terminal state matches final `ChatStream` status.

## Failure Modes And Security Notes

- cancellation race after terminal completion -> treated as no-op or conflict, but must not produce a second terminal event
- connect or idle timeout -> single terminal failure event plus durable turn update
- validation failure -> terminal failure without raw provider payload exposure
- unauthorized cancel -> auth failure without revealing another subject's stream status

## Observability Notes

- separate metrics for cancel, timeout, validation failure, and upstream unavailable outcomes
- log terminal failure codes with `streamId` and `turnId`
- trace cancellation latency from GraphQL request to upstream acknowledgement and terminal append

## Implementation Constraints

- centralize timeout values so the adapter and relay do not diverge
- make terminal append idempotent at the lifecycle boundary
- treat failure codes as FE-visible contract data, not internal-only strings
