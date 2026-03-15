# F06 Test Plan: Cancellation, Timeouts & Failures

## Objective And Traceability

- Feature: `F06`
- Stories: `F06-US01`, `F06-US02`, `F06-US03`, `F06-US04`
- PRD acceptance criteria: `AC4`, `AC5`, `AC6`, `AC7`, `AC8`
- Technical design: [../tdds/06-cancellation-timeouts-failures.md](../tdds/06-cancellation-timeouts-failures.md)

## Fixtures, Environments, And Data Setup

- upstream behavior fixtures:
  - `upstream_slow_connect`
  - `upstream_idle_stall`
  - `upstream_unavailable`
  - `upstream_validation_failure`
- stream fixtures:
  - active owned stream
  - active foreign stream
  - already-terminal stream
- environments:
  - `unit` for failure mapping
  - `integration` with Redis, Postgres, and mock AI
  - focused `contract` checks for cancel mutation result shape
  - `load` for repeated cancellation and timeout stress

## Coverage By Level

- Unit:
  - failure-code mapping
  - cancellation idempotency and terminal-transition rules
- Contract:
  - `cancelChatStream` result and error shape
- Integration:
  - user cancellation
  - unauthorized cancel
  - connect timeout
  - idle timeout
  - validation failure
  - upstream unavailable
  - terminal outcome visible in session detail
- Load:
  - repeated cancellation under many active streams

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F06-TC01` | Unit | Automated | cancel maps to `STREAM_CANCELLED` | terminal code and event type are stable |
| `F06-TC02` | Unit | Automated | timeout mapping logic | connect and idle timeout map to the expected failure code |
| `F06-TC03` | Contract | Automated | `cancelChatStream` contract | response shape and error behavior remain stable |
| `F06-TC04` | Integration | Automated | owner cancels active stream | upstream work stops and one terminal cancel event is emitted |
| `F06-TC05` | Integration | Automated | foreign user cancel is denied | no stream mutation occurs and no terminal event is appended |
| `F06-TC06` | Integration | Automated | upstream connect timeout | terminal failure code is stable and queryable later |
| `F06-TC07` | Integration | Automated | upstream idle timeout | stalled stream terminates once with expected failure code |
| `F06-TC08` | Integration | Automated | validation failure propagates safely | terminal `VALIDATION_FAILED` event appears without raw payload leakage |
| `F06-TC09` | Integration | Automated | upstream unavailable before stream | stable failure outcome is persisted on the turn |
| `F06-TC10` | Load | Automated | repeated cancels under concurrency | no double-terminal events are produced under stress |

## Negative Cases

- cancel request arrives after stream already reached terminal state
- timeout and cancel race each other
- upstream cancel acknowledgement never arrives but local terminal handling must still finish

## Observability Checks

- separate counters for cancel, timeout, validation failure, and unavailable outcomes
- logs include final failure code with `streamId` and `turnId`
- traces show cancel request path through upstream adapter and durable state update

## Exit Criteria

- all terminal outcomes are stable, single-write, and durable in integration coverage
- session detail remains coherent after cancel and failure scenarios
- failure-code semantics are clear enough for FE display and QA triage
