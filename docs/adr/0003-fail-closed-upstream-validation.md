# ADR-0003: Fail-Closed Upstream Validation

- Status: Accepted
- Date: 2026-03-15

## Context

The upstream AI service is an untrusted boundary from the perspective of the frontend contract. Raw provider events may be malformed, unsupported, oversized, or contain fields that should not be exposed directly to the UI.

## Decision

Validate and normalize every upstream event before it becomes a frontend `ChatEvent`. If validation fails, stop consuming the upstream stream, mark the turn failed, and emit one terminal normalized failure event with code `VALIDATION_FAILED`.

Raw provider frames must never be forwarded to the frontend.

Validation includes:

- expected provider event type
- required fields
- well-formed payload shape
- correct stream and turn correlation
- terminal event ordering rules

## Consequences

Positive:

- stable frontend contract
- reduced provider coupling
- stronger safety and debugging boundaries

Tradeoffs:

- more adapter and test complexity
- provider contract drift is surfaced as explicit failures

Rejected alternative:

- pass through raw upstream SSE frames
