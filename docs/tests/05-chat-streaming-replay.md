# F05 Test Plan: Chat Streaming & Replay

## Objective And Traceability

- Feature: `F05`
- Stories: `F05-US01`, `F05-US02`, `F05-US03`, `F05-US04`
- PRD acceptance criteria: `AC1`, `AC3`, `AC6`, `AC10`
- Technical design: [../tdds/05-chat-streaming-replay.md](../tdds/05-chat-streaming-replay.md)

## Fixtures, Environments, And Data Setup

- stream fixtures:
  - `stream_replay_zero`
  - `stream_replay_after_sequence`
  - `stream_live_tail_with_terminal`
  - `stream_duplicate_terminal_attempt`
- data setup:
  - owned `streamId` with cached events in Redis
  - foreign `streamId`
  - terminal stream with expired live subscriber but active replay window
- environments:
  - `unit` for sequence and lifecycle invariants
  - `contract` for subscription payload shape
  - `integration` with Redis and GraphQL SSE
  - `load` for subscriber and replay fan-out

## Coverage By Level

- Unit:
  - sequence monotonicity
  - terminal event single-write rules
  - replay cursor filtering
- Contract:
  - `chatStream` payload shape and error semantics
- Integration:
  - subscribe from zero
  - reconnect with `afterSequence`
  - authorization on stream subscription
  - terminal event delivery and cleanup
- Load:
  - replay latency under realistic event counts
  - concurrent subscribers across multiple streams

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F05-TC01` | Unit | Automated | `sequence` increases strictly within one stream | out-of-order append is rejected |
| `F05-TC02` | Unit | Automated | second terminal event is blocked | lifecycle logic accepts only one terminal outcome |
| `F05-TC03` | Contract | Automated | subscription payload contract | normalized `ChatEvent` payload matches GraphQL schema |
| `F05-TC04` | Integration | Automated | subscribe from `afterSequence = 0` | client receives replay then live tail in order |
| `F05-TC05` | Integration | Automated | reconnect from last seen sequence | only events after the cursor are replayed |
| `F05-TC06` | Integration | Automated | unauthorized stream subscription is denied | no replayed events are exposed |
| `F05-TC07` | Integration | Automated | terminal event closes stream cleanly | subscriber receives one terminal event and stops |
| `F05-TC08` | Load | Automated | replay latency under realistic history size | replay starts within target latency bounds |

## Negative Cases

- negative or malformed `afterSequence`
- missing `streamId`
- replay request after Redis retention expiry with terminal summary still durable elsewhere

## Observability Checks

- metrics capture replay size, live subscriber count, and terminal delivery count
- traces include `afterSequence` and `streamId`
- heartbeat events are observable separately from business events

## Exit Criteria

- replay and live-tail flows are stable in integration coverage
- one-terminal-event rule is proven under unit and integration scenarios
- ownership enforcement on subscriptions matches the auth model used elsewhere
