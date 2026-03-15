# F07 Test Plan: Operations & Observability

## Objective And Traceability

- Feature: `F07`
- Stories: `F07-US01`, `F07-US02`, `F07-US03`, `F07-US04`
- PRD acceptance criteria: `AC7`, `AC9`
- Technical design: [../tdds/07-operations-observability.md](../tdds/07-operations-observability.md)

## Fixtures, Environments, And Data Setup

- runtime fixtures:
  - healthy Postgres and Redis
  - degraded Postgres
  - degraded Redis
  - active stream during shutdown
- telemetry fixtures:
  - request carrying `requestId`
  - stream carrying `streamId`
  - redaction-sensitive log and error cases
- environments:
  - `unit` for config and redaction helpers
  - `integration` for health endpoints and shutdown behavior
  - `load` for metrics stability under concurrent traffic

## Coverage By Level

- Unit:
  - redaction helpers
  - configuration defaults for timeouts and keepalive
- Contract:
  - health endpoint response shape if documented externally
- Integration:
  - liveness and readiness
  - metrics presence
  - request and stream correlation
  - graceful shutdown with active streams
- Load:
  - telemetry overhead and shutdown behavior under concurrent active streams

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F07-TC01` | Unit | Automated | config defaults are stable | keepalive, timeout, retention, and shutdown defaults resolve correctly |
| `F07-TC02` | Unit | Automated | telemetry redaction | secrets, tokens, and raw provider payloads are excluded |
| `F07-TC03` | Integration | Automated | liveness endpoint stays green while process is healthy | liveness is independent from dependency readiness |
| `F07-TC04` | Integration | Automated | readiness reflects dependency degradation | readiness fails when required dependencies are unavailable |
| `F07-TC05` | Integration | Automated | metrics expose request and stream counters | expected metrics families are present |
| `F07-TC06` | Integration | Automated | trace correlation across GraphQL, stores, and upstream | request and stream IDs appear consistently across spans and logs |
| `F07-TC07` | Integration | Automated | graceful shutdown during active stream | server stops new work and actively drains or terminates streams predictably |
| `F07-TC08` | Load | Automated | telemetry overhead under concurrent streams | logging and metrics stay within acceptable overhead bounds |
| `F07-TC09` | Integration | Future Manual | operational guardrail review for one-active-stream-per-tab guidance | runbook and deployment notes match documented behavior |

## Negative Cases

- readiness remains green while a required dependency is down
- shutdown silently drops streams without terminal handling
- logs accidentally include raw credential or provider payload data

## Observability Checks

- metrics separate dependency failures from internal failures
- shutdown emits explicit lifecycle log entries
- traces preserve correlation IDs across GraphQL, Postgres, Redis, and AI adapter boundaries

## Exit Criteria

- readiness, liveness, metrics, and shutdown behavior all pass in integration coverage
- telemetry redaction checks pass
- any future manual operational review items are explicitly recorded with owners
