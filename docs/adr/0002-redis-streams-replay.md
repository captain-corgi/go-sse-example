# ADR-0002: Redis Streams Replay Strategy

- Status: Accepted
- Date: 2026-03-15

## Context

The product requires reconnect replay through `afterSequence`, ordered live streaming, and a clean split between durable business state and ephemeral stream state. Postgres alone is not ideal for low-latency replay and live tailing of token-level events.

## Decision

Use Redis Streams as the replay and live-tail store for normalized `ChatEvent` records.

Rules:

- one Redis Stream per `streamId`
- append only normalized events, never raw provider frames
- keep events replayable for 24 hours after terminal event
- persist terminal stream outcome and turn state in Postgres
- replay only events with `sequence > afterSequence`

## Consequences

Positive:

- ordered append and replay semantics match the chat stream domain
- reconnect behavior is explicit and efficient
- live tail and replay use the same normalized event model

Tradeoffs:

- adds Redis as an infrastructure dependency
- requires cleanup and TTL handling

Rejected alternatives:

- Postgres-only token replay
- in-memory replay cache
