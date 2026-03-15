# ADR-0004: Submit Then Stream Flow

- Status: Accepted
- Date: 2026-03-15

## Context

The product needs idempotent message submission, immediate mutation acknowledgement, stream replay on reconnect, and a clean operational boundary between command processing and long-lived streaming. A single mixed request-response flow makes retries and reconnect logic harder to reason about.

## Decision

Use a two-step chat interaction model:

1. `submitChatMessage` persists the turn, enforces `clientRequestId`, creates `streamId`, and starts relay orchestration.
2. `chatStream(streamId, afterSequence)` replays cached events and tails live normalized events until one terminal event is emitted.

## Consequences

Positive:

- clean retry semantics for the mutation path
- explicit reconnect and replay behavior
- simpler separation between durable turn creation and live stream consumption

Tradeoffs:

- FE must manage two linked operations instead of one
- stream state must be queryable by `streamId`

Rejected alternative:

- a single mutation that also owns the full streaming lifecycle
