# F07 Technical Design: Operations & Observability

## Purpose And Scope

This feature adds the operational runtime behavior needed to run the BFF safely: health surfaces, structured telemetry, graceful shutdown, and explicit guardrails for streaming defaults and platform behavior.

## Traceability

- Backlog stories: `F07-US01`, `F07-US02`, `F07-US03`, `F07-US04`
- DDD contexts: cross-cutting across all bounded contexts
- ADRs: [ADR-0001](../adr/0001-graphql-sse-transport.md) for SSE operational constraints

## Touched Interfaces

- GraphQL operations:
  - no new GraphQL schema surface
  - applies to all queries, mutations, and subscriptions
- Domain types:
  - `ChatSession`
  - `ChatTurn`
  - `ChatStream`
  - `FailureReason`
- Ports:
  - no new domain port required; this feature wraps existing ports with telemetry and lifecycle behavior

## Layer Responsibilities

- `domain`
  - no new domain behavior; reuse existing identifiers and status models
- `application`
  - propagate correlation IDs across use cases and stream lifecycles
  - participate in graceful shutdown by refusing new work and winding down active work
- `adapters`
  - expose health, readiness, and metrics endpoints
  - attach logging and tracing around GraphQL, repositories, Redis, and AI adapter calls
- `platform`
  - host configuration for keepalive, timeouts, replay retention, and shutdown timeout
  - own the HTTP server lifecycle

## Graceful Shutdown Flow

```mermaid
sequenceDiagram
    participant SIG as Process Signal
    participant HTTP as HTTP Server
    participant APP as Application
    participant STREAM as Active Streams
    participant STORE as Durable Stores

    SIG->>HTTP: shutdown signal
    HTTP->>APP: stop accepting new requests
    APP->>STREAM: request stream wind-down
    STREAM->>STORE: persist terminal outcomes where needed
    STORE-->>STREAM: write complete
    STREAM-->>APP: active streams drained or bounded timeout reached
    APP-->>HTTP: shutdown complete
```

## Runtime Telemetry Topology

```mermaid
flowchart TD
    A[GraphQL HTTP and SSE] --> B[Request middleware]
    B --> C[Application use cases]
    C --> D[(Postgres)]
    C --> E[(Redis Streams)]
    C --> F[AIStreamClient]
    B --> G[Structured logs]
    B --> H[Traces]
    B --> I[Metrics]
    F --> H
    D --> H
    E --> H
```

## Storage And State Impact

- No feature-owned application data is introduced.
- Metrics, logs, and traces are operational outputs only.
- Graceful shutdown may trigger durable terminal state updates owned by existing conversation and stream features.

## Failure Modes And Security Notes

- readiness must degrade when required dependencies are unavailable
- shutdown must not silently abandon active streams without terminal handling
- telemetry must never include raw credentials, secrets, or provider payloads
- operational defaults must not mutate the public GraphQL contract

## Observability Notes

- health endpoints should separate process liveness from dependency readiness
- metrics should include request counts, active stream counts, replay counts, error counts, and shutdown counters
- trace propagation should connect GraphQL requests to Postgres, Redis, and upstream AI spans

## Implementation Constraints

- keep configuration centralized for timeouts, keepalives, retention, and shutdown duration
- do not add new public endpoints beyond health and metrics surfaces
- maintain the documented one-active-stream-per-tab guardrail as an operational note, not a hidden transport-side behavior change
