# Domain-Driven Design Notes: Go GraphQL-SSE AI Chat BFF

## Ubiquitous Language

| Term | Meaning |
| --- | --- |
| `subject` | The authenticated actor represented by token claims |
| `chat session` | User-owned conversation container that groups turns |
| `chat turn` | One user message submission and its assistant response lifecycle |
| `chat stream` | Ordered normalized event stream associated with one turn |
| `clientRequestId` | FE-supplied idempotency key for message submission |
| `sequence` | Strictly increasing server-assigned event number within a stream |
| `afterSequence` | Client cursor used to replay events after a known sequence |
| `terminal event` | Final stream event that closes the stream as completed, failed, or cancelled |
| `validation failure` | Failure caused by rejecting an upstream event that does not meet policy |

## Context Map

### IdentityAccess

Responsibilities:

- verify JWT-like credentials through a stub boundary
- map token claims to a `Subject`
- apply owner-based authorization rules
- expose subject identity and role information to application services

Core concepts:

- `Subject`
- `Role`
- `TokenClaims`
- `AccessPolicy`

### Conversation

Responsibilities:

- manage chat sessions and user turns
- enforce ownership and idempotent message submission rules
- persist durable business state
- expose query models for session history and turn status

Core concepts:

- `ChatSession`
- `ChatTurn`
- `UserMessage`
- `AssistantOutcome`

### StreamRelay

Responsibilities:

- create and manage `ChatStream`
- normalize upstream AI events into `ChatEvent`
- assign `sequence`
- publish, replay, and terminate stream lifecycles
- coordinate cancellation and timeout behavior

Core concepts:

- `ChatStream`
- `ChatEvent`
- `StreamStatus`
- `FailureReason`

### AIGateway

Responsibilities:

- translate application requests into upstream REST requests
- open and close upstream SSE streams
- parse provider frames into adapter-level provider events
- keep provider-specific schemas and event quirks out of the domain model

Core concepts:

- `AIRequest`
- `AIResponseHandle`
- `ProviderEvent` in the adapter layer only

Important boundary:

- upstream provider event formats remain adapter-only and outside the domain model

## Aggregates, Entities, And Value Objects

### `ChatSession` Aggregate

Purpose:

- durable conversation container owned by one subject

State:

- `sessionId`
- `subjectId`
- `title`
- `status`
- `createdAt`
- `updatedAt`

Invariants:

- a session belongs to exactly one subject
- only the owner or an authorized service/admin can access it
- archived or deleted sessions cannot accept new turns

### `ChatTurn` Entity Within `ChatSession`

Purpose:

- represent a single user prompt and the resulting assistant lifecycle

State:

- `turnId`
- `sessionId`
- `clientRequestId`
- `userMessage`
- `status`
- `streamId`
- `createdAt`
- `completedAt`
- `terminalFailureCode`

Invariants:

- `clientRequestId` is unique per `(subjectId, sessionId)`
- a turn references at most one `streamId`
- a turn status must align with the terminal status of its stream when the stream ends

### `ChatStream` Aggregate

Purpose:

- own the realtime lifecycle of a turn response

State:

- `streamId`
- `turnId`
- `subjectId`
- `status`
- `lastSequence`
- `startedAt`
- `endedAt`
- `terminalFailureReason`

Invariants:

- a stream belongs to exactly one turn
- `sequence` values are strictly increasing and assigned only by the BFF
- exactly one terminal event may be emitted
- no new events may be appended after a terminal event

### Value Objects

- `UserMessage`
  - normalized content plus optional metadata references
- `ChatEvent`
  - immutable normalized event envelope
- `FailureReason`
  - stable code and display-safe message
- `SubjectRef`
  - stable reference to authenticated identity

## Domain Services

### IdentityAccess Services

- `TokenVerifier`
  - verifies a JWT-like token and returns `TokenClaims`
- `Authorizer`
  - enforces access rules for session, turn, and stream resources

### Conversation Services

- `SessionService`
  - creates sessions and returns session query models
- `TurnSubmissionService`
  - validates ownership, enforces `clientRequestId` idempotency, persists the new turn, and starts stream orchestration

### StreamRelay Services

- `StreamCoordinator`
  - creates the stream, manages relay worker ownership, and coordinates cancellation
- `EventNormalizer`
  - validates upstream adapter events and emits `ChatEvent`
- `ReplayService`
  - loads replayable events after `afterSequence` and tails live events

### AIGateway Services

- `AIStreamClient`
  - submits upstream requests, opens SSE streams, and sends cancellation requests

## Domain Events

Durable or meaningful domain events to model in implementation:

- `SessionCreated`
- `TurnSubmitted`
- `StreamStarted`
- `MessageDeltaAppended`
- `ToolCallObserved`
- `ToolResultObserved`
- `UsageReported`
- `StreamCompleted`
- `StreamFailed`
- `StreamCancelled`

`StreamFailed` carries a stable failure code such as:

- `AUTHORIZATION_FAILED`
- `UPSTREAM_TIMEOUT`
- `UPSTREAM_UNAVAILABLE`
- `INTERNAL_ERROR`
- `VALIDATION_FAILED`

## Repositories And Ports

Interfaces should be defined where consumed and implemented in adapters.

Core ports:

- `ChatRepository`
  - create and query sessions and turns
- `IdempotencyRepository`
  - reserve and resolve `clientRequestId` submissions
- `StreamEventStore`
  - append and replay normalized events
- `StreamPublisher`
  - fan out new normalized events to subscribers
- `AIStreamClient`
  - interact with upstream REST and SSE endpoints
- `TokenVerifier`
  - verify tokens
- `Authorizer`
  - authorize resource access

Persistence ownership:

- Postgres owns durable session, turn, idempotency, and terminal stream audit state.
- Redis Streams owns replayable normalized event history and live tail coordination for active or recently finished streams.

## Clean Architecture Mapping

Planned package responsibilities:

- `internal/domain`
  - entities, value objects, domain services, error codes, invariants
- `internal/application`
  - use cases, orchestration, transaction boundaries, resource ownership checks
- `internal/adapters`
  - GraphQL transport, Postgres repositories, Redis event store, AI provider client, auth stub
- `internal/platform`
  - config, logging, tracing, metrics, HTTP server wiring, shutdown management

Rules:

- domain layer does not depend on adapters
- application layer depends on domain abstractions
- adapters implement ports consumed by application services
- provider-specific SSE event shapes stop at the AIGateway adapter boundary

## Reliability And Lifecycle Rules

- `submitChatMessage` persists the `ChatTurn` before the relay starts.
- Relay ownership is single-writer per `streamId`.
- `afterSequence` replay includes only events where `sequence > afterSequence`.
- Stream replay window lasts 24 hours after the terminal event.
- Terminal outcome is persisted to Postgres even after Redis replay expires.
- Cancellation moves a stream to terminal `cancelled` state and blocks any future appends.
- Validation failure is terminal and must stop further provider consumption.

## Authorization Rules

- Users may access only their own sessions, turns, and streams.
- Services may access resources they created or are explicitly granted.
- Admin access is reserved for internal tooling and audit use cases.
- Subscription authorization must check stream ownership before replay or live tail begins.

## Read Models

Query-side read models needed by the frontend:

- `MeView`
- `ChatSessionListItemView`
- `ChatSessionDetailView`
- `ChatTurnView`
- `ChatStreamStatusView`

Read models may denormalize data for GraphQL responses, but they must derive from the durable Conversation state plus terminal stream audit state.

## Explicit Boundaries For V1

- `ChatSession`, `ChatTurn`, and `ChatStream` are core conversation-side concepts.
- Provider-specific event names, token deltas, and SSE quirks are not domain objects.
- Replay is a product behavior, not an implementation accident, and therefore belongs in the StreamRelay context.
- Crash-resume of a live upstream stream after process death is not part of the v1 domain behavior.
