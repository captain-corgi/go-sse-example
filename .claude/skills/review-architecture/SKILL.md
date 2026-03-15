---
name: review-architecture
description:
  Validates that code follows the clean architecture dependency rules.
  Checks that inner layers never import outer layers and that interfaces are
  defined where consumed. Runs automatically as a Claude-only background check.
---

# Architecture Dependency Review

Run this review after significant code changes or before completing a feature.

## Dependency Rules

```
domain ← application ← adapters ← platform
  ↑          ↑            ↑
  └──────────┴────────────┘  (imports flow inward only)
```

Strict hierarchy — no skipping layers:

- `domain/` MUST NOT import `application/`, `adapters/`, `platform/`, or any external packages
- `application/` MUST NOT import `adapters/` or `platform/`
- `adapters/` MAY import `domain/` and `application/` only
- `platform/` MAY import any layer

## Interface Placement Rules

From CLAUDE.md: "Define interfaces where consumed, not where implemented"

- Repository interfaces belong in `domain/` (consumed by application)
- Service interfaces belong in `application/` (consumed by adapters)
- Transport interfaces (HTTP handlers, GraphQL) belong in `adapters/`
- Platform interfaces (config, logging) belong in `platform/`

## API Convention Checks

1. `context.Context` must be the first argument on all public methods
2. Streaming state must be handled explicitly (not deferred)
3. Cancellation must use context cancellation patterns
4. Functions must "accept interfaces, return structs"

## Bounded Context Boundaries

Each bounded context should have its own package structure:

- `internal/domain/identityaccess/`
- `internal/domain/conversation/`
- `internal/domain/streamrelay/`
- `internal/domain/aigateway/`

Cross-context references within domain layer should go through domain services or events, not direct imports.

## Review Process

1. **Scan imports**: For each `.go` file, extract import paths and check layer membership
2. **Detect violations**: Flag any import that violates the dependency hierarchy
3. **Check interfaces**: Verify interfaces are defined in the consuming layer
4. **Check signatures**: Verify public method signatures follow conventions
5. **Report**: Output violations as `file:line — violation description — suggested fix`

## Output Format

```
## Architecture Review Results

### Violations
- internal/domain/conversation/session.go:5 — imports "github.com/external/pkg" (domain must not import external packages)
- internal/adapters/graphql/resolver.go:12 — imports "internal/platform/config" (adapters must not import platform)

### Warnings
- internal/application/usecase.go:20 — interface Authorizer defined here but consumed only in adapters (move to adapters)

### Passed
- Domain layer: no external imports detected
- Application layer: imports domain only
```
