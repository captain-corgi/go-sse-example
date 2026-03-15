# Implementation Status

Last updated: 2026-03-15

## Summary

| Feature | Name | Status | Reviews |
|---------|------|--------|---------|
| F01 | Identity Access | **Done** | Passed |
| F02 | Session Management | **Done** | Passed |
| F03 | Turn Submission & Idempotency | **Done** | Passed |
| F04 | AI Gateway & Event Normalization | **Done** | Passed |
| F05 | Chat Streaming & Replay | **Done** | Passed (warnings) |
| F06 | Cancellation, Timeouts & Failures | **Done** | Passed |
| F07 | Operations & Observability | **Done** | Passed |

## Verification

```
go vet ./...          — clean
go test -race ./...   — 16/16 packages pass
```

## F04: AI Gateway & Event Normalization

### Domain Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/domain/streamrelay/value_objects.go` | Modified | Added `ChatEventType` (9 types), `ChatEvent` value object, `FailureReason` |
| `internal/domain/streamrelay/errors.go` | Modified | Added `ErrInvalidEventType`, `ErrInvalidFailureCode`, `ErrInvalidFailureMessage` |
| `internal/domain/streamrelay/ports.go` | Modified | Added `EventNormalizer`, `StreamEventStore`, `StreamPublisher` ports |
| `internal/domain/aigateway/entities.go` | Created | `AIRequest`, `AIResponseHandle`, `AIStreamEvent` |
| `internal/domain/aigateway/ports.go` | Created | `AIStreamClient` port interface |
| `internal/domain/aigateway/value_objects.go` | Created | Placeholder |
| `internal/domain/aigateway/services.go` | Created | Placeholder |
| `internal/domain/aigateway/aigateway_test.go` | Created | Unit tests |

### Application Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/application/streamrelay/usecases.go` | Modified | Added `StreamCoordinator` use case |

### Adapters Layer (impl-bravo)

| File | Change | Description |
|------|--------|-------------|
| `internal/adapters/aigateway/sse_parser.go` | Created | SSE frame parser (multi-line, continuation) |
| `internal/adapters/aigateway/normalizer.go` | Created | Provider event → domain `ChatEvent` normalizer (fail-closed) |
| `internal/adapters/aigateway/client.go` | Created | HTTP/SSE AI stream client |
| `internal/adapters/aigateway/mock_client.go` | Created | Mock client for testing |
| `internal/adapters/aigateway/testdata/fixtures.go` | Created | Deterministic SSE test fixtures |
| `internal/adapters/aigateway/aigateway_test.go` | Created | 19 tests (parser, normalizer, mock client) |
| `internal/adapters/streamrelay/mem_event_store.go` | Created | In-memory `StreamEventStore` |
| `internal/adapters/streamrelay/mem_publisher.go` | Created | In-memory `StreamPublisher` |
| `internal/adapters/streamrelay/mem_event_store_test.go` | Created | Event store tests |
| `internal/adapters/streamrelay/mem_publisher_test.go` | Created | Publisher tests |

### GraphQL

| File | Change | Description |
|------|--------|-------------|
| `api/graphql/schema.graphql` | Modified | Added `ChatEvent`, `ChatEventType` enum, `chatStream` subscription, `cancelChatStream` mutation |
| `internal/adapters/graphql/stream_resolver.go` | Created | Stream resolver scaffold |

### Test Coverage (F04 Test Plan)

| Scenario | ID | Status |
|----------|----|----|
| Valid delta frame parses and normalizes | F04-TC01 | Covered |
| Malformed JSON frame rejected | F04-TC02 | Covered |
| Unsupported provider event rejected | F04-TC03 | Covered |
| Upstream REST request contract | F04-TC04 | Covered |
| Normalized event contract | F04-TC05 | Covered |
| Valid SSE stream relays normalized events | F04-TC06 | Covered |
| Duplicate provider terminal handled safely | F04-TC07 | Covered |
| Upstream disconnect maps to failure | F04-TC08 | Covered |

### Reviews

| Reviewer | Result | Notes |
|----------|--------|-------|
| arch-reviewer | **PASS** | No violations |
| domain-reviewer | **PASS** | No violations |

---

## F05: Chat Streaming & Replay

### Domain Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/domain/streamrelay/entities.go` | Modified | Added `AcceptsEvent`, `CanReplayAfter`, `HasTerminalEvent`, `TransitionStatus` |
| `internal/domain/streamrelay/errors.go` | Modified | Added `ErrInvalidStatusTransition`, `ErrDuplicateTerminalEvent`, `ErrUnauthorizedSubscription`, `ErrInvalidAfterSequence`, `ErrStreamAlreadyClaimed` |
| `internal/domain/streamrelay/ports.go` | Modified | Added `StreamRepository` port (GetStream, SaveStream, ClaimStream, ReleaseStream) |

### Application Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/application/streamrelay/usecases.go` | Modified | Enhanced `StreamCoordinator` (single-writer via ClaimStream/ReleaseStream), added `ReplayService` (replay → live tail → terminal close) |

### Adapters Layer (impl-bravo)

| File | Change | Description |
|------|--------|-------------|
| `internal/adapters/streamrelay/mem_stream_repository.go` | Created | In-memory `StreamRepository` with claim/release ownership |
| `internal/adapters/streamrelay/mem_stream_repository_test.go` | Created | 9 tests |
| `internal/adapters/streamrelay/redis_event_store.go` | Created | Redis Streams `StreamEventStore` (XADD/XRANGE, 24h TTL) — build-tagged |
| `internal/adapters/streamrelay/redis_publisher.go` | Created | Redis Pub/Sub `StreamPublisher` — build-tagged |
| `internal/adapters/graphql/stream_resolver.go` | Modified | Wired `ReplayService`, 15s keepalive, terminal close |

### Server Wiring

| File | Change | Description |
|------|--------|-------------|
| `internal/server/server.go` | Modified | Added `streamResolver` parameter to `NewHandler` |
| `internal/server/server_test.go` | Modified | Updated call sites for new signature |
| `cmd/api/main.go` | Modified | Updated call site for new signature |

### Test Coverage (F05 Test Plan)

| Scenario | ID | Status |
|----------|----|----|
| Sequence increases strictly | F05-TC01 | Covered |
| Second terminal event blocked | F05-TC02 | Covered |
| Subscription payload contract | F05-TC03 | Covered |
| Subscribe from afterSequence=0 | F05-TC04 | Covered |
| Reconnect from last seen sequence | F05-TC05 | Covered |
| Unauthorized subscription denied | F05-TC06 | Covered |
| Terminal event closes stream | F05-TC07 | Covered |

### Reviews

| Reviewer | Result | Notes |
|----------|--------|-------|
| arch-reviewer | **PASS** (warnings) | Server wiring call sites fixed post-review |
| domain-reviewer | **PASS** (warnings) | `StreamStatusActive` vs TDD "Streaming" naming — low severity, no functional impact |

---

## F06: Cancellation, Timeouts & Failures

### Domain Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/domain/streamrelay/entities.go` | Modified | Added `lastEventAt` field, `RecordEvent()`, `IsIdleTimeout()`, `TimeUntilIdleTimeout()`, `CanCancel()`, `TryCancel()` methods |
| `internal/domain/streamrelay/value_objects.go` | Modified | Added `StreamTimeout` configuration VO, `CancellationResult` VO |
| `internal/domain/streamrelay/errors.go` | Modified | Added `ErrInvalidTimeout` |
| `internal/domain/streamrelay/streamrelay_test.go` | Modified | Added tests for timeout tracking, cancellation idempotency, StreamTimeout validation |

### Application Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/application/streamrelay/usecases.go` | Modified | Idempotent `CancelStream()`, `TimeoutService` for idle timeout monitoring, `OnEvent()` records timestamps |
| `internal/application/streamrelay/streamrelay_test.go` | Modified | Added tests for TimeoutService and idempotent cancellation |

### Adapters Layer (impl-bravo)

| File | Change | Description |
|------|--------|-------------|
| `internal/adapters/graphql/stream_resolver.go` | Modified | Updated `CancelStream` to return idempotent no-op for terminal streams |
| `internal/adapters/graphql/stream_resolver_test.go` | Modified | Updated test for idempotent cancel behavior |

### Reviews

| Reviewer | Result | Notes |
|----------|--------|-------|
| arch-reviewer | **PASS** | No violations |
| domain-reviewer | **PASS** | No violations |

---

## F07: Operations & Observability

### Domain Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/domain/streamrelay/events.go` | Created | `DomainEvent` VO, `DomainEventType` (7 types), `StreamMetrics` for telemetry |
| `internal/domain/streamrelay/events_test.go` | Created | Tests for DomainEvent creation, predicates, metric key/tags, StreamMetrics lifecycle |

### Application Layer (impl-alpha)

| File | Change | Description |
|------|--------|-------------|
| `internal/application/streamrelay/usecases.go` | Modified | Added `MetricsEmitter` port, `ObservabilityService` with typed event methods |
| `internal/application/streamrelay/streamrelay_test.go` | Modified | Added mock MetricsEmitter and ObservabilityService tests |

### Adapters + Platform Layer (impl-bravo)

| File | Change | Description |
|------|--------|-------------|
| `internal/platform/metrics/metrics.go` | Created | Prometheus-compatible MetricsEmitter (counter, gauge, histogram) |
| `internal/platform/metrics/metrics_test.go` | Created | Tests for all metric types and Prometheus format output |
| `internal/server/server.go` | Modified | Added MetricsEmitter and DependencyChecker to Dependencies, metrics endpoint wiring |

### Reviews

| Reviewer | Result | Notes |
|----------|--------|-------|
| arch-reviewer | **PASS** | No violations |
| domain-reviewer | **PASS** | No violations |

---

## Known Warnings (Non-blocking)

1. **F05 naming**: TDD state diagram uses "Streaming", implementation uses "Active" (`StreamStatusActive`). Established in F03, idiomatic Go. No functional impact.
2. **Redis adapters build-tagged**: `redis_event_store.go` and `redis_publisher.go` use `//go:build ignore_redis` to avoid requiring `go-redis` dependency at build time. Remove tags and run `go get github.com/redis/go-redis/v9` to enable.
3. **gqlgen regeneration**: `StreamResolver` is wired manually; gqlgen code generation may need updating for full subscription support.
4. **F07 dependency checkers**: Health readiness endpoint dependency checkers for Postgres/Redis are stubbed — require real infrastructure connections to enable.
