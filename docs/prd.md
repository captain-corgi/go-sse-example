# Product Requirements Document: Go GraphQL-SSE AI Chat BFF

## Overview

This product is a Go backend-for-frontend for an AI chat web application. It provides a stable GraphQL contract to the frontend and shields the frontend from upstream AI provider details. The system owns authentication and authorization boundaries, request orchestration, stream validation, replay behavior, and operational reliability.

## Product Goals

- Deliver a GraphQL-first backend contract for chat and session management.
- Provide a responsive streaming chat experience through GraphQL subscription over SSE.
- Ensure upstream AI service output is validated, normalized, and observable.
- Provide enough auth, authz, and reliability behavior for a serious internal or beta deployment.
- Enable backend, frontend, QA, and platform teams to develop against a stable v1 contract.

## Non-Goals

- Full identity provider integration in v1
- Multi-AI-provider failover or routing in v1
- Long-term archival of every streamed token or raw upstream frame
- Crash-resume of an already-open upstream stream
- Native mobile SDK support beyond the browser-oriented GraphQL contract

## Personas

### End User

A signed-in user who expects reliable session history, low-latency AI responses, and understandable errors when something goes wrong.

### Frontend Engineer

An engineer who needs one predictable GraphQL contract, stable event semantics, and clear reconnect behavior without learning provider-specific SSE details.

### QA Engineer

An engineer who needs deterministic acceptance criteria for happy path, reconnect, cancel, timeout, auth failure, and validation failure scenarios.

### Platform Reviewer

A reviewer who needs clarity on data boundaries, streaming behavior, observability, graceful shutdown, and core infrastructure dependencies.

## User Journeys

### 1. Start A New Chat

1. User loads the app and calls `me`.
2. User creates a new session through `createChatSession`.
3. User sends a message through `submitChatMessage`.
4. UI receives `turnId` and `streamId`.
5. UI opens `chatStream(streamId, afterSequence: 0)`.
6. Normalized assistant events stream to the UI until one terminal event closes the turn.

### 2. Continue An Existing Session

1. User lists prior sessions with `chatSessions`.
2. User opens a session via `chatSession(id)`.
3. User submits another message and attaches a new `clientRequestId`.
4. Stream lifecycle matches the new chat flow.

### 3. Recover After Temporary Disconnect

1. User has an active stream.
2. Browser connection drops.
3. Client remembers the last seen `sequence`.
4. Client reconnects with `chatStream(streamId, afterSequence: lastSeenSequence)`.
5. BFF replays cached normalized events and continues tailing live ones.

### 4. Cancel An In-Flight Response

1. User clicks stop during streaming.
2. FE calls `cancelChatStream(streamId)`.
3. BFF cancels the relay and upstream request.
4. FE receives a terminal `STREAM_CANCELLED` event.

### 5. Handle Upstream Validation Failure

1. Upstream AI service emits a malformed or unsupported event.
2. BFF rejects the event.
3. BFF emits a terminal `STREAM_FAILED` event with `error.code = VALIDATION_FAILED`.
4. Session and turn remain visible with failed status and actionable error metadata.

## Functional Requirements

### Authentication And Authorization

- The system must require an authenticated subject for all chat session, turn, and stream operations.
- JWT verification must be stubbed in v1 behind a replaceable verification boundary.
- Authorization must default to owner-based access control.
- Roles must be represented as `user`, `admin`, and `service` even if only owner-based rules are active in v1.

### Session Management

- The system must let an authenticated user create a chat session.
- The system must let a user list their sessions with cursor-based pagination defaults.
- The system must let a user fetch one session with its recent turns and terminal stream state.
- The system must never expose another user's sessions or turns.

### Message Submission

- The system must accept `submitChatMessage` with `sessionId`, `clientRequestId`, and message content.
- The system must treat `clientRequestId` as an idempotency key scoped to `(subjectId, sessionId)`.
- The system must persist the user turn before attempting upstream streaming.
- The mutation response must include `turnId`, `streamId`, and initial stream status so the FE can subscribe immediately.

### Streaming

- The frontend contract must remain GraphQL-first, including chat streaming exposed through GraphQL subscription over SSE.
- The BFF must never forward raw upstream provider events to the FE.
- The BFF must normalize validated upstream events into a stable `ChatEvent` envelope.
- The subscription must support `afterSequence` for replay on reconnect.
- The BFF must assign strictly increasing `sequence` numbers per `streamId`.
- Each stream must emit at most one terminal event.
- The system must keep replayable normalized events available for 24 hours after stream termination.

### Cancellation

- The system must let the FE cancel an active stream by `streamId`.
- Cancellation must propagate to the local relay and upstream AI service.
- A cancelled stream must end with terminal type `STREAM_CANCELLED`.

### Failure Handling

- The system must fail closed on malformed or unsupported upstream events.
- The system must record terminal failure reason for later session rendering and support debugging.
- The system must produce distinguishable failure codes for auth failure, upstream timeout, upstream unavailable, internal failure, cancellation, and validation failure.

### Observability And Operations

- Each request and stream must carry correlation identifiers suitable for logs, traces, and metrics.
- The system must expose readiness, liveness, and metrics endpoints when implementation begins.
- The system must support graceful shutdown so active streams are terminated cleanly and not silently abandoned.

## Interaction Contract Summary

Planned GraphQL operations for v1:

- `Query.me`
- `Query.chatSession(id: ID!)`
- `Query.chatSessions(after: String, limit: Int)`
- `Mutation.createChatSession(input)`
- `Mutation.submitChatMessage(input)`
- `Mutation.cancelChatStream(streamId: ID!)`
- `Subscription.chatStream(streamId: ID!, afterSequence: Int!)`

Planned normalized event categories:

- `STREAM_STARTED`
- `MESSAGE_DELTA`
- `TOOL_CALL`
- `TOOL_RESULT`
- `WARNING`
- `USAGE`
- `STREAM_COMPLETED`
- `STREAM_FAILED`
- `STREAM_CANCELLED`

## Non-Functional Requirements

### Reliability

- `submitChatMessage` must be safe to retry with the same `clientRequestId`.
- Stream replay must preserve ordering from `afterSequence + 1`.
- Terminal state must remain queryable after the live replay window expires.
- Upstream connect timeout default: 5 seconds.
- Upstream idle timeout default: 30 seconds.
- GraphQL SSE keepalive interval default: 15 seconds.

### Performance

- The mutation acknowledgement path should complete in under 500 ms p95 excluding upstream model generation time.
- After a successful submission, the system should emit either `STREAM_STARTED` or a terminal failure event within 2 seconds p95 when the upstream AI service is reachable.
- Reconnect replay should begin within 300 ms p95 for typical stream histories under the Redis replay window.

### Security

- Message content must not be logged by default in shared environments.
- Access tokens and internal credentials must never be echoed in GraphQL errors or stream payloads.
- The BFF must treat upstream payloads as untrusted input until validated.

### Operability

- Logs, metrics, and traces must use stable identifiers such as `requestId`, `subjectId`, `sessionId`, `turnId`, and `streamId`.
- Failure alerts should differentiate between upstream dependency issues and internal validation or persistence issues.

## Acceptance Criteria

1. An authenticated user can create a chat session, submit a message, subscribe to `chatStream`, and receive ordered events until one terminal event is emitted.
2. If the FE retries `submitChatMessage` with the same `(subjectId, sessionId, clientRequestId)`, the system returns the original `turnId` and `streamId` instead of creating a duplicate turn.
3. If the FE disconnects after receiving sequence `N`, reconnecting with `afterSequence: N` replays only events after `N` and preserves original order.
4. If the user cancels an active response, upstream relay activity stops and the FE receives `STREAM_CANCELLED`.
5. If the upstream AI service emits malformed or unsupported data, the FE receives `STREAM_FAILED` with `VALIDATION_FAILED`, and no raw upstream event is exposed.
6. A user cannot query, subscribe to, or cancel a stream they do not own.
7. If the upstream AI service is unavailable or times out, the system emits a terminal failure with a clear failure code and records the failed turn state.
8. After a terminal event, the session view shows the turn and its terminal outcome even if the live stream is no longer connected.
9. Logs and trace data include stable identifiers but exclude raw secret material and raw provider payloads by default.
10. The docs remain internally consistent on the meanings of `ChatSession`, `ChatTurn`, `ChatStream`, `clientRequestId`, `sequence`, and `afterSequence`.

## Deferred From V1

- Production IdP integration and token refresh flows
- Multiple upstream AI providers and routing policy
- Resume of an in-flight upstream stream after BFF restart
- Permanent archival of all normalized event deltas
- Cross-device live synchronization of multiple active browser tabs beyond the documented v1 streaming limit
