# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Greenfield Go backend-for-frontend (BFF) for an AI chat web application. Exposes a **GraphQL-only** contract to the frontend, brokers requests to an upstream AI service (REST + SSE), and adds auth, validation, replay, and reliability layers.

## Build & Test Commands

```bash
go build ./cmd/api          # Build the API server
go test ./...               # Run all tests
go test ./internal/domain/...   # Run domain unit tests
go test -run TestName ./internal/adapters/...  # Run a single test
go test -race ./...         # Run tests with race detection (required for streaming packages)
go vet ./...                # Static analysis
```

Integration tests require running Postgres, Redis, and a mock AI service.

## Architecture

Clean architecture with four layers. Dependency rule: inner layers never depend on outer layers.

- **`internal/domain`** — Entities (`ChatSession`, `ChatTurn`, `ChatStream`), value objects (`ChatEvent`, `FailureReason`, `UserMessage`), domain services, error codes, invariants. No framework or infrastructure imports.
- **`internal/application`** — Use cases, orchestration, transaction boundaries. Depends only on domain abstractions.
- **`internal/adapters`** — GraphQL transport (resolvers), Postgres repositories, Redis `StreamEventStore`, AI provider client (SSE parser + normalizer), auth stub. Implements ports defined in domain/application.
- **`internal/platform`** — Config, logging, tracing, metrics, HTTP server wiring, graceful shutdown.
- **`api/graphql`** — GraphQL SDL schema files.
- **`cmd/api`** — Application entrypoint.
- **`testdata`** — Deterministic SSE fixtures for tests.

### Bounded Contexts

| Context | Responsibility |
|---|---|
| **IdentityAccess** | JWT stub verification, `Subject` mapping, owner-based authorization |
| **Conversation** | Session/turn CRUD, idempotency via `clientRequestId` per `(subjectId, sessionId)` |
| **StreamRelay** | Stream lifecycle, `ChatEvent` normalization, sequence assignment, replay/live-tail, cancellation |
| **AIGateway** | Upstream REST calls + SSE consumption. Provider-specific schemas stay here — never leak into domain |

### Key Ports (interfaces defined where consumed)

- `ChatRepository` — session/turn persistence (Postgres)
- `IdempotencyRepository` — `clientRequestId` dedup (Postgres)
- `StreamEventStore` — append & replay normalized events (Redis Streams, 24h TTL)
- `StreamPublisher` — fan-out to live subscribers
- `AIStreamClient` — upstream REST/SSE interaction
- `TokenVerifier` / `Authorizer` — auth boundary

## Key Design Decisions (ADRs)

1. **GraphQL subscription over SSE** (not WebSocket) for streaming. One active stream per tab in v1. 15s keepalive.
2. **Redis Streams** for replayable event storage. One stream per `streamId`, 24h TTL after terminal. Postgres owns durable audit state.
3. **Fail-closed validation** — every upstream event is validated/normalized before becoming a `ChatEvent`. Raw provider frames never reach the frontend. Validation failure is terminal.
4. **Submit-then-stream flow** — `submitChatMessage` persists the turn and returns `streamId`, then FE subscribes via `chatStream(streamId, afterSequence)`. This separates command acknowledgement from streaming.

## GraphQL Contract (v1)

Queries: `me`, `chatSession(id)`, `chatSessions(after, limit)`
Mutations: `createChatSession(input)`, `submitChatMessage(input)`, `cancelChatStream(streamId)`
Subscription: `chatStream(streamId, afterSequence)`

Normalized event types: `STREAM_STARTED`, `MESSAGE_DELTA`, `TOOL_CALL`, `TOOL_RESULT`, `WARNING`, `USAGE`, `STREAM_COMPLETED`, `STREAM_FAILED`, `STREAM_CANCELLED`

## Go Conventions

- Define interfaces where consumed, not where implemented
- Accept interfaces, return structs
- `context.Context` as first argument on all public methods
- Streaming state and cancellation handled explicitly (not deferred)
- Table-driven tests for domain rules and adapters; fuzz tests for SSE parser

## Implementation Order

Features follow dependency chain: **F01** Identity → **F02** Sessions → **F03** Turn Submission → **F04** AI Gateway → **F05** Streaming/Replay → **F06** Cancellation/Timeouts → **F07** Observability. See `docs/backlogs/index.md` for the full backlog.

## Documentation Map

- `docs/prd.md` — Product requirements and acceptance criteria
- `docs/ddd.md` — Domain model, aggregates, services, repositories
- `docs/tdd.md` — Test strategy, thin vertical slices, CI gates
- `docs/adr/` — Architecture Decision Records
- `docs/backlogs/` — Feature backlogs with story IDs (F01–F07)
- `docs/tdds/` — Technical designs per feature
- `docs/tests/` — Test plans per feature
