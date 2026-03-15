# F05 Backlog: Chat Streaming & Replay

## Feature Goal

Expose normalized chat events to the frontend through GraphQL subscription over SSE, with ordered replay via `afterSequence` and a single terminal event per `ChatStream`.

## Expected Outcome

- the FE can subscribe to `chatStream(streamId, afterSequence)`
- reconnect behavior is stable and replayed events remain ordered
- live tail and replay use the same normalized event store

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F05-US01` | `P0` | `5` | `F03-US03`, `F04-US03` | GraphQL SSE subscription for normalized chat events |
| `F05-US02` | `P0` | `5` | `F05-US01` | Ordered replay with `afterSequence` |
| `F05-US03` | `P0` | `5` | `F05-US01`, `F05-US02` | Live tail with strictly increasing `sequence` and single terminal event |
| `F05-US04` | `P1` | `3` | `F05-US01`, `F05-US03` | SSE keepalive and subscription guardrails |

## User Stories

### `F05-US01` GraphQL SSE Subscription

As the frontend, I need a GraphQL SSE subscription so that chat streaming stays inside the GraphQL-first integration model.

Acceptance criteria:

- `Subscription.chatStream(streamId, afterSequence)` is the only browser-facing chat stream interface
- subscription authorization checks stream ownership before replay or live tail begins
- the FE receives only normalized `ChatEvent` payloads

### `F05-US02` Ordered Replay

As the frontend, I need `afterSequence` replay so that reconnecting after a network drop resumes from the last seen event.

Acceptance criteria:

- replay returns only events where `sequence > afterSequence`
- replay preserves original ordering
- replay uses the same normalized event representation as the live tail

### `F05-US03` Live Tail And Terminal Event Semantics

As the chat experience, I need a stable live tail so that the FE sees a consistent stream lifecycle from start through terminal completion.

Acceptance criteria:

- `sequence` is strictly increasing within one `streamId`
- each stream emits at most one terminal event
- no new events are published after a terminal event

### `F05-US04` Keepalive And Subscription Guardrails

As operations, I need keepalives and clear product guardrails so that SSE behavior is stable under browser and proxy constraints.

Acceptance criteria:

- keepalive heartbeat behavior is explicit and documented
- v1 supports one active chat stream per browser tab
- terminal event delivery is followed by subscription cleanup guidance

## Non-Goals And Deferred Items

- browser-facing WebSocket transport
- multiple concurrent chat streams per tab in HTTP/1.1 environments
- long-term replay beyond the documented Redis retention window

## Delivery Risks

- sequence gaps or duplicate terminal events can break FE reconnect behavior
- subscription ownership checks can drift from mutation-time ownership rules if they do not share the same authorization model

## Assumptions

- Redis Streams is the replay window store for normalized events
- the FE will persist the last seen `sequence` during reconnect scenarios

## Rollout Notes

- release subscription replay only after end-to-end fixture coverage exists for disconnect and reconnect scenarios
- document the per-tab stream guardrail in FE integration notes
