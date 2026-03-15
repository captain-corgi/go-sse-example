# ADR-0001: GraphQL SSE Transport

- Status: Accepted
- Date: 2026-03-15

## Context

The frontend must consume a GraphQL-first API, including chat streaming. The browser-facing edge may still be HTTP/1.1, so connection count matters. We need a transport that is browser-friendly, easy to observe, and simpler than a persistent bidirectional socket for a primarily server-to-client stream.

## Decision

Use GraphQL subscriptions over Server-Sent Events for chat streaming.

The frontend will:

1. call `submitChatMessage`
2. receive `streamId`
3. subscribe to `chatStream(streamId, afterSequence)`

Operational defaults:

- one active chat stream per browser tab in v1
- 15-second keepalive interval
- reconnect via `afterSequence`

## Consequences

Positive:

- keeps the frontend GraphQL-first
- works well for one-way token streaming
- simpler infrastructure and debugging than WebSocket

Tradeoffs:

- HTTP/1.1 browser connection limits are now a product constraint
- command and stream flow must be separated cleanly

Rejected alternatives:

- dedicated browser SSE endpoint outside GraphQL
- GraphQL over WebSocket for v1
