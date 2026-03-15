# Test-Driven Delivery Plan: Go GraphQL-SSE AI Chat BFF

## Testing Philosophy

Implementation should follow RED-GREEN-REFACTOR with thin vertical slices. Each slice must start from an executable failing test, add the smallest code needed to pass, and then refactor without changing behavior.

The test strategy is contract-first on both external boundaries:

- FE-facing GraphQL schema and operation contract
- upstream AI REST request and SSE event contract

## Quality Targets

- Prefer table-driven tests for domain rules and adapters.
- Use subtests for scenario grouping and failure clarity.
- Add fuzz tests for the SSE parser and event normalization boundary.
- Target at least 80 percent line coverage in `internal/domain` and `internal/application`.
- Treat adapter correctness as scenario-driven rather than coverage-driven.

## Test Layers

### Unit Tests

Focus:

- domain invariants
- idempotency behavior
- authorization rules
- sequence assignment
- terminal event enforcement
- timeout and cancellation decisions
- SSE parsing and normalization edge cases

Expected tools and patterns:

- Go `testing`
- table-driven tests
- subtests
- fuzz tests for parser inputs
- benchmarks for hot-path parser and replay logic

### Contract Tests

#### Frontend GraphQL Contract

Use:

- schema snapshot or compatibility checks on the GraphQL SDL
- operation-level tests for queries, mutations, subscription payload shapes, and error shapes
- breaking-change detection in CI before FE-facing changes merge

Validate:

- field names, nullability, enum values, and payload shape
- `submitChatMessage` response semantics
- `chatStream(streamId, afterSequence)` event envelope stability

#### Upstream AI Contract

Use:

- REST request fixture validation
- JSON Schema or equivalent validation for provider event payloads after SSE parsing
- deterministic mock SSE fixture playback for provider streams

Validate:

- required request headers and payload shape
- supported provider event types
- malformed, missing, duplicated, and unsupported event behavior

### Integration Tests

Run against:

- Postgres
- Redis
- mock AI service exposing REST plus SSE
- GraphQL HTTP and SSE entrypoints

Focus:

- end-to-end session creation
- idempotent message submission
- live stream relay
- reconnect replay with `afterSequence`
- cancellation propagation
- terminal outcome persistence
- malformed upstream event handling
- auth and authorization enforcement
- graceful shutdown while a stream is active

### Load And Benchmark Tests

Measure:

- concurrent `submitChatMessage` calls for one user and many users
- concurrent live streams
- replay latency with realistic event history
- parser throughput and allocation profile
- Redis stream append and read behavior under load

## Deterministic Test Fixtures

Fixtures to create during implementation:

- valid upstream SSE stream with token deltas
- valid stream including tool call and tool result events
- slow stream with heartbeat gaps
- malformed JSON event
- unsupported event type
- duplicate provider terminal event
- upstream timeout before first token
- upstream disconnect mid-stream

All fixtures should be deterministic, human-readable, and safe to store in `testdata`.

## Thin Vertical Slices

### Slice 1: Identity Boundary And Basic Query

RED:

- failing tests for token verification stub
- failing tests for owner-based authorization
- failing GraphQL test for `Query.me`

GREEN:

- minimal identity models and auth context wiring
- `me` resolver backed by stub claims

REFACTOR:

- centralize auth helpers and error codes

Exit criteria:

- unauthenticated requests fail predictably
- authenticated requests return a stable `MeView`

### Slice 2: Session Creation And Session Query

RED:

- failing tests for `ChatSession` invariants
- failing GraphQL tests for `createChatSession`, `chatSession`, and `chatSessions`

GREEN:

- minimal Postgres-backed session persistence
- basic read models for session list and detail

REFACTOR:

- separate domain state from query projections

Exit criteria:

- users can create and read only their own sessions
- session pagination defaults are stable

### Slice 3: Turn Submission And Idempotency

RED:

- failing tests for `clientRequestId` uniqueness per `(subjectId, sessionId)`
- failing mutation contract tests for `submitChatMessage`
- failing integration test that retries the same submission safely

GREEN:

- persist `ChatTurn`
- reserve and resolve idempotency keys
- return stable `turnId` and `streamId`

REFACTOR:

- isolate turn creation transaction logic

Exit criteria:

- duplicate submissions do not create duplicate turns
- turn state is durable before upstream relay begins

### Slice 4: Upstream AI Adapter And Event Normalization

RED:

- failing adapter tests for REST request shape
- failing SSE parser tests for valid and invalid provider fixtures
- failing domain tests for normalized `ChatEvent` rules

GREEN:

- minimal AI client
- provider SSE parser
- event normalizer with failure codes

REFACTOR:

- separate provider-specific parsing from domain normalization

Exit criteria:

- raw provider frames never cross the adapter boundary
- malformed or unsupported events produce terminal `VALIDATION_FAILED`

### Slice 5: Live Streaming Subscription And Replay

RED:

- failing GraphQL subscription tests for `chatStream`
- failing replay tests for `afterSequence`
- failing sequence ordering tests

GREEN:

- Redis-backed `StreamEventStore`
- sequence assignment
- subscription replay followed by live tail

REFACTOR:

- tighten stream lifecycle state handling and cleanup

Exit criteria:

- reconnect from `afterSequence` yields ordered events with no duplicates
- exactly one terminal event is emitted per stream

### Slice 6: Cancellation, Timeout, And Failure Propagation

RED:

- failing tests for `cancelChatStream`
- failing integration tests for upstream connect timeout and idle timeout
- failing tests for authorization on cancel and subscription

GREEN:

- cancellation orchestration from GraphQL to relay to upstream
- timeout handling and terminal failure mapping

REFACTOR:

- consolidate failure reason mapping and terminal transition logic

Exit criteria:

- cancellation always stops further event append
- timeout and availability failures surface stable failure codes

### Slice 7: Operational Hardening

RED:

- failing tests for request and stream correlation IDs in context
- failing tests for graceful shutdown behavior
- failing smoke tests for health and metrics wiring

GREEN:

- readiness, liveness, and metrics endpoints
- graceful shutdown coordination
- structured logs, traces, and stream-scoped metrics

REFACTOR:

- remove duplicated instrumentation setup

Exit criteria:

- active streams are terminated explicitly on shutdown
- observability uses stable identifiers without leaking secrets

## Minimum CI Gates For Implementation

- `go test ./...`
- race-enabled tests on streaming and concurrency-sensitive packages
- GraphQL contract compatibility check
- upstream contract fixture validation
- integration suite against Postgres, Redis, and mock AI service

## Core Scenarios QA Must Be Able To Derive

- authenticated happy path from session creation through stream completion
- unauthorized session or stream access
- duplicate submission with same `clientRequestId`
- reconnect from `afterSequence`
- cancel active stream
- upstream malformed event
- upstream timeout before first token
- upstream disconnect after partial stream
- service shutdown during active stream
- Redis unavailable during replay

## Stop Conditions During Implementation

Pause implementation and revisit design if any of these appear:

- FE requires multiple concurrent stream subscriptions per tab in HTTP/1.1 environments
- upstream provider contract cannot be normalized into the agreed `ChatEvent` model without leaking provider details
- replay requirements expand beyond the 24-hour Redis window or require durable token-level history
- auth requirements demand real IdP semantics before the JWT stub boundary is complete
