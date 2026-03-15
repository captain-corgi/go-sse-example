# F04 Technical Design: AI Gateway & Event Normalization

## Purpose And Scope

This feature defines the adapter boundary to the upstream AI service. It covers request translation, SSE parsing, validation, normalization into `ChatEvent`, and stable failure mapping for malformed or unavailable upstream behavior.

## Traceability

- Backlog stories: `F04-US01`, `F04-US02`, `F04-US03`, `F04-US04`
- DDD contexts: `AIGateway`, `StreamRelay`
- ADRs: [ADR-0003](../adr/0003-fail-closed-upstream-validation.md)

## Touched Interfaces

- GraphQL operations:
  - indirect support for `Mutation.submitChatMessage`
  - indirect support for `Subscription.chatStream`
- Domain types:
  - `ChatEvent`
  - `ChatStream`
  - `FailureReason`
- Ports:
  - `AIStreamClient`
  - internal event normalization boundary consumed by `StreamRelay`

## Layer Responsibilities

- `domain`
  - define stable normalized `ChatEvent` categories and failure reasons
- `application`
  - coordinate stream relay consumption of normalized events
  - enforce fail-closed behavior when normalization rejects input
- `adapters`
  - build provider REST requests
  - open SSE streams
  - parse raw frames into adapter-level provider events
  - normalize valid provider events into domain events
- `platform`
  - configure timeouts, headers, base URL, and request tracing

## Upstream Relay Flow

```mermaid
sequenceDiagram
    participant RELAY as StreamCoordinator
    participant AI as AIStreamClient
    participant UP as Upstream AI Service
    participant NORM as EventNormalizer
    participant STORE as StreamRelay consumer

    RELAY->>AI: Submit request and open stream
    AI->>UP: REST submit + SSE connect
    UP-->>AI: provider SSE frame
    AI->>NORM: provider event
    NORM-->>AI: ChatEvent or validation error
    AI-->>STORE: normalized ChatEvent
    STORE-->>RELAY: append/publish ready
```

## Normalization Pipeline

```mermaid
flowchart TD
    A[Provider REST request] --> B[Upstream SSE frame]
    B --> C[Frame parser]
    C --> D{Well-formed provider event?}
    D -- no --> E[Emit terminal VALIDATION_FAILED]
    D -- yes --> F{Supported event type?}
    F -- no --> E
    F -- yes --> G[Normalize into ChatEvent]
    G --> H[Return normalized event to StreamRelay]
```

## Storage And State Impact

- This feature does not own independent durable storage.
- It produces normalized events consumed by `F05` for append and replay.
- Terminal failure mapping must carry enough information for `F06` to persist outcome summaries later.

## Failure Modes And Security Notes

- malformed frame -> `VALIDATION_FAILED`
- unsupported provider event -> `VALIDATION_FAILED`
- connect failure -> upstream unavailable failure code
- provider payloads are untrusted and must not be exposed raw to FE or logs
- provider-specific fields that do not belong in the public contract must be dropped

## Observability Notes

- separate metrics for connect failures, parser failures, normalization failures, and successful normalized events
- trace upstream request/stream spans with `streamId`
- log provider error category without raw payload bodies

## Implementation Constraints

- provider-specific schemas must stop at the adapter boundary
- normalization should return domain events, not provider-typed structs
- parser and normalizer must be deterministic against stored fixtures for contract testing
