# Brainstorm: Go GraphQL-SSE AI Chat BFF

## Problem Statement

We need a backend-for-frontend (BFF) for an AI chat web application with a ChatGPT-like experience. The frontend should integrate through GraphQL only, including realtime chat streaming. The BFF will broker chat requests to an upstream AI agent service that exposes a REST API plus SSE streaming. The BFF must add security boundaries, reliability controls, and event validation instead of acting as a raw proxy.

## Goals

- Expose a GraphQL-first contract to the web frontend.
- Support realtime chat streaming through GraphQL subscription over SSE.
- Call the upstream AI service through REST for request submission and SSE for streamed output.
- Normalize and validate upstream events before forwarding them to the frontend.
- Provide v1 backend foundations for authentication, authorization, replay, cancellation, observability, and graceful degradation.
- Keep the implementation aligned with clean architecture and idiomatic Go package design.

## Non-Goals

- Production identity provider integration in v1.
- Multi-provider AI routing in v1.
- Long-term storage of raw upstream SSE frames.
- Crash-resume of an already-open upstream stream after BFF process death.
- Tool execution orchestration beyond passing through validated tool-related events.

## Stakeholders

- End users chatting with the AI agent.
- Frontend engineers integrating a stable GraphQL contract.
- Backend engineers implementing the BFF.
- QA engineers validating happy path and failure modes.
- Platform and SRE reviewers concerned with operational behavior.

## System Context

```text
Browser FE
  | GraphQL queries/mutations over HTTP
  | GraphQL subscription over SSE
  v
Go BFF
  | authn/authz boundary
  | conversation orchestration
  | stream normalization and replay
  | observability and reliability controls
  |\
  | \-> Postgres (durable chat/auth state, idempotency, terminal audit)
  \--> Redis Streams (ordered stream events, replay window, live tail)
   \
    \-> Upstream AI Service
         | REST submit/cancel endpoints
         \ SSE response stream
```

## Constraints And Defaults

- The repository is greenfield, so we can choose a clean initial layout.
- The frontend contract must stay GraphQL-first. No dedicated REST or raw SSE endpoint will be exposed to the browser for chat in v1.
- The browser-facing edge may still be HTTP/1.1. To avoid over-design, v1 will support one active chat stream per tab and rely on GraphQL-over-SSE keepalives.
- Authentication and authorization are required as stubs now, but their interfaces must allow later replacement with a real IdP.
- Upstream AI events must be validated and normalized. Raw provider frames are never forwarded to the frontend.

## Key Product Decisions

| Decision Area | Choice | Why |
| --- | --- | --- |
| Frontend API | GraphQL only | One contract surface for FE queries, commands, and streaming |
| Streaming transport | GraphQL subscription over SSE | Matches browser friendliness and operational simplicity better than WebSocket for v1 |
| Chat flow | `submitChatMessage` then `chatStream(streamId, afterSequence)` | Separates command acknowledgement from stream lifecycle, improves retry and replay |
| Durable state | Postgres | Durable source of truth for sessions, turns, auth subjects, and terminal stream outcomes |
| Replay state | Redis Streams with TTL | Efficient ordered event replay and live tailing without storing raw upstream frames forever |
| Auth boundary | JWT verification stub and owner-based authorization | Gives v1 security boundaries without locking into a specific IdP |
| Upstream relay | Fail-closed normalization | Prevents malformed or unsafe provider events from reaching the FE |

## Candidate Options Considered

### Browser Streaming

1. GraphQL subscription over SSE
   - Pros: browser-native, simple infrastructure, good fit for one-way server push, easy reconnection semantics
   - Cons: HTTP/1.1 connection limits require product constraints in v1
2. Dedicated SSE endpoint outside GraphQL
   - Pros: simpler server implementation
   - Cons: breaks the GraphQL-first requirement and creates two FE integration models
3. GraphQL subscription over WebSocket
   - Pros: broad library support and multiplexing
   - Cons: operationally heavier than needed and diverges from the stated SSE requirement

Decision: use GraphQL subscription over SSE.

### Persistence Split

1. Postgres only
   - Pros: fewer moving parts
   - Cons: awkward for low-latency replay and live stream fan-out
2. Postgres plus Redis Streams
   - Pros: clear split between durable business state and ephemeral ordered stream replay
   - Cons: higher operational complexity
3. In-memory only
   - Pros: fastest prototype
   - Cons: no durability or horizontal reliability

Decision: use Postgres plus Redis Streams.

### Upstream Event Handling

1. Pass through raw upstream SSE
   - Pros: lowest implementation effort
   - Cons: leaks provider coupling, weak validation, poor FE stability
2. Normalize and validate all upstream events
   - Pros: stable FE contract, security control point, better error semantics
   - Cons: more implementation work

Decision: normalize and validate all upstream events.

## Planned Domain Language

- `subject`: authenticated actor represented by JWT claims
- `chat session`: user-owned conversation container
- `chat turn`: one user submission plus its assistant response lifecycle
- `chat stream`: the ordered event stream for one turn
- `clientRequestId`: client-supplied idempotency key for message submission
- `sequence`: monotonically increasing server-assigned number for normalized stream events
- `terminal event`: the single final event that closes a stream as completed, failed, or cancelled
- `validation failure`: server-side rejection of an upstream event that does not satisfy policy

## Initial Interaction Model

1. FE calls `createChatSession` or loads an existing session.
2. FE calls `submitChatMessage(sessionId, clientRequestId, content, ...)`.
3. BFF authenticates and authorizes the subject, persists the turn, creates a `streamId`, and starts one relay worker.
4. FE opens `chatStream(streamId, afterSequence)` through GraphQL SSE.
5. BFF replays cached normalized events from Redis Streams and then tails live events until the terminal event.
6. FE may call `cancelChatStream(streamId)` to stop the upstream request.

## Proposed Normalized Event Envelope

The frontend receives a stable `ChatEvent` model instead of raw provider frames.

Core fields:

- `streamId`
- `sequence`
- `type`
- `isTerminal`
- `occurredAt`
- `traceId`
- `delta`
- `message`
- `toolCall`
- `toolResult`
- `warning`
- `error`
- `usage`

Event types in v1:

- `STREAM_STARTED`
- `MESSAGE_DELTA`
- `TOOL_CALL`
- `TOOL_RESULT`
- `WARNING`
- `USAGE`
- `STREAM_COMPLETED`
- `STREAM_FAILED`
- `STREAM_CANCELLED`

Validation failures surface as `STREAM_FAILED` with `error.code = VALIDATION_FAILED`.

## Reliability Model

- `clientRequestId` is unique per `(subjectId, sessionId)` and makes `submitChatMessage` idempotent.
- `sequence` is assigned by the BFF and is strictly increasing within one `streamId`.
- Redis Streams stores normalized events for replay from `afterSequence`.
- Replay window in v1 is 24 hours after the terminal event.
- Terminal stream outcome and error summary are persisted in Postgres for audit and session rendering.
- Upstream connection timeout is 5 seconds. Upstream idle timeout is 30 seconds.
- GraphQL SSE keepalive heartbeat is emitted every 15 seconds.
- Cancellation must propagate from FE to BFF to upstream AI service.

## Security Model

- JWT verification is stubbed in v1 through a local verifier boundary.
- Authorization is owner-based by default: users can access only their own sessions, turns, and streams.
- Reserved roles in v1 are `user`, `admin`, and `service`.
- Logs and metrics must avoid raw message content by default unless explicitly enabled for local development.

## Risks And Mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| HTTP/1.1 browser connection limits | Too many open SSE subscriptions can stall the FE | Limit v1 to one active chat stream per tab and close the stream immediately after terminal event |
| Upstream malformed SSE events | FE contract breakage or unsafe data leakage | Fail closed, emit terminal validation error, and stop relay |
| Duplicate FE submissions | Duplicate turns and confusing UX | Enforce `clientRequestId` idempotency |
| Redis outage during streaming | Replay unavailable or stream fan-out degraded | Persist turn state in Postgres, emit operational failure, and fail fast rather than silently dropping events |
| BFF restart during active stream | In-flight relay is lost | Mark crash-resume as out of scope for v1 and require client retry |
| Provider contract drift | Broken adapter behavior | Use contract tests and deterministic mock AI fixtures |

## Initial Project Shape

When implementation starts, the repo should begin with this structure:

```text
cmd/api
api/graphql
internal/domain
internal/application
internal/adapters
internal/platform
testdata
docs
```

Guiding Go patterns:

- keep packages small and explicit
- define interfaces where they are consumed
- accept interfaces and return structs
- propagate `context.Context` as the first argument
- keep streaming state and cancellation explicit

## ADR Index

- [ADR-0001 GraphQL SSE Transport](./adr/0001-graphql-sse-transport.md)
- [ADR-0002 Redis Streams Replay Strategy](./adr/0002-redis-streams-replay.md)
- [ADR-0003 Fail-Closed Upstream Validation](./adr/0003-fail-closed-upstream-validation.md)
- [ADR-0004 Submit Then Stream Flow](./adr/0004-submit-then-stream-flow.md)

## Deferred Topics

- Production IdP integration and key rotation management
- Multi-provider routing and model selection policy
- Long-term event archival beyond terminal audit data
- Cross-region replay and disaster recovery behavior
- Server-driven title generation and conversation summarization
