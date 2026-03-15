# F05 Technical Design: Chat Streaming & Replay

## Purpose And Scope

This feature exposes normalized `ChatEvent` objects to the frontend through GraphQL subscription over SSE, supports reconnect replay via `afterSequence`, and enforces ordered stream lifecycle behavior including a single terminal event.

## Traceability

- Backlog stories: `F05-US01`, `F05-US02`, `F05-US03`, `F05-US04`
- DDD contexts: `StreamRelay`, `IdentityAccess`
- ADRs: [ADR-0001](../adr/0001-graphql-sse-transport.md), [ADR-0002](../adr/0002-redis-streams-replay.md)

## Touched Interfaces

- GraphQL operations:
  - `Subscription.chatStream(streamId, afterSequence)`
- Domain types:
  - `ChatStream`
  - `ChatEvent`
  - `FailureReason`
- Ports:
  - `StreamEventStore`
  - `StreamPublisher`
  - `Authorizer`

## Layer Responsibilities

- `domain`
  - define stream lifecycle invariants, especially sequence monotonicity and single terminal event
- `application`
  - authorize subscription access
  - replay cached events after `afterSequence`
  - switch subscribers to live tail mode
- `adapters`
  - GraphQL SSE subscription transport
  - Redis Streams-backed event store and publisher implementations
- `platform`
  - keepalive heartbeat and transport lifecycle coordination

## Replay And Live Tail Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant GQL as GraphQL SSE Adapter
    participant AZ as Authorizer
    participant APP as ReplayService
    participant REDIS as StreamEventStore
    participant PUB as StreamPublisher

    FE->>GQL: chatStream(streamId, afterSequence)
    GQL->>AZ: CanAccessStream(subject, streamId)
    AZ-->>GQL: allow
    GQL->>APP: Subscribe(streamId, afterSequence)
    APP->>REDIS: Load events where sequence > afterSequence
    REDIS-->>APP: replay batch
    APP-->>GQL: replay events
    APP->>PUB: Attach live subscriber
    PUB-->>APP: new ChatEvent
    APP-->>GQL: live event
    GQL-->>FE: ordered stream
```

## Stream Lifecycle

```mermaid
stateDiagram-v2
    [*] --> Pending
    Pending --> Streaming: first non-terminal event
    Pending --> Completed: terminal completion
    Pending --> Failed: terminal failure
    Pending --> Cancelled: terminal cancellation
    Streaming --> Completed: terminal completion
    Streaming --> Failed: terminal failure
    Streaming --> Cancelled: terminal cancellation
    Completed --> [*]
    Failed --> [*]
    Cancelled --> [*]
```

## Storage And State Impact

- Redis Streams stores normalized `ChatEvent` entries per `streamId`.
- Replay reads only normalized events where `sequence > afterSequence`.
- Postgres is used only for ownership or terminal summary lookups; token replay remains in Redis.

## Failure Modes And Security Notes

- unauthorized stream access -> authorization failure before replay
- missing stream ID -> not found or authorization failure based on ownership policy
- duplicate terminal event append must be rejected by stream lifecycle rules
- HTTP/1.1 browser limits remain an operational constraint; v1 assumes one active chat stream per tab

## Observability Notes

- track replay batch size, replay latency, live subscriber count, and terminal event counts
- emit heartbeat metrics separately from business events
- tag subscription traces with `streamId` and `afterSequence`

## Implementation Constraints

- replay and live tail must use the same normalized `ChatEvent` format
- do not emit new events after terminal append
- close subscriptions promptly after terminal delivery to support the v1 browser constraint
