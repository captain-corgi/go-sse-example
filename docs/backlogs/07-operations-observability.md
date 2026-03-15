# F07 Backlog: Operations & Observability

## Feature Goal

Add the runtime hardening needed for a dependable backend service, including health endpoints, structured logs, metrics, tracing, graceful shutdown, and explicit operational guardrails.

## Expected Outcome

- the service exposes health and metrics endpoints suitable for deployment
- requests and streams are traceable across GraphQL, persistence, and upstream AI calls
- shutdown behavior is predictable for active streams

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F07-US01` | `P1` | `3` | `F01-US01` | Health, readiness, and metrics endpoints |
| `F07-US02` | `P1` | `3` | `F03-US01`, `F05-US01` | Structured logs, correlation IDs, and traces |
| `F07-US03` | `P1` | `3` | `F05-US03` | Graceful shutdown for active requests and streams |
| `F07-US04` | `P2` | `2` | `F05-US04`, `F06-US02` | Document and enforce operational limits and safe defaults |

## User Stories

### `F07-US01` Health And Metrics

As platform operations, I need liveness, readiness, and metrics surfaces so that the service can be monitored and deployed safely.

Acceptance criteria:

- readiness distinguishes dependency health from process liveness
- health endpoints exist independently from GraphQL routes
- metrics include request, stream, and failure counters without leaking sensitive payloads

### `F07-US02` Structured Telemetry

As engineering and QA, I need stable request and stream identifiers in logs and traces so that distributed failures can be investigated.

Acceptance criteria:

- logs and traces consistently carry `requestId`, `sessionId`, `turnId`, and `streamId` where available
- telemetry ties GraphQL requests to upstream AI calls
- raw tokens, secrets, and provider payloads are excluded by default

### `F07-US03` Graceful Shutdown

As the service owner, I need graceful shutdown behavior so that active streams are closed explicitly instead of being silently abandoned.

Acceptance criteria:

- shutdown waits for in-flight work up to a bounded timeout
- active streams receive explicit terminal handling
- shutdown does not leave ambiguous active state in durable storage

### `F07-US04` Operational Limits And Defaults

As platform and frontend teams, I need explicit runtime guardrails so that deployment and browser behavior remain predictable.

Acceptance criteria:

- documented defaults include keepalive, connect timeout, idle timeout, and replay retention
- the one-active-stream-per-tab guardrail is captured as an operational constraint
- operational guardrails do not change the FE contract shape

## Non-Goals And Deferred Items

- autoscaling policy tuning
- multi-region failover
- production alert routing configuration
- long-term metrics retention strategy

## Delivery Risks

- operational behavior can drift from documented defaults if values are scattered through the codebase later
- missing correlation IDs can make stream incidents nearly impossible to debug

## Assumptions

- platform deployment will consume standard health and metrics endpoints
- observability is additive and must not change the public GraphQL contract

## Rollout Notes

- ship health and telemetry early in shared environments even if some feature behavior is still behind feature flags
- treat graceful shutdown behavior as a release gate for any environment with live user traffic
