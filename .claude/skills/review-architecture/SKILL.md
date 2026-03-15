---
name: review-architecture
description:
  Use when verifying clean architecture dependency rules after writing code across
  layers, creating new packages, or after receiving architecture review feedback.
---

# Architecture Dependency Review

## When to Use

- After completing a vertical slice or feature implementation
- After creating new packages or moving code between layers
- After receiving architecture review feedback
- Before merging code that spans multiple layers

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

1. **Scan imports**: Run `grep -rn 'import' internal/domain/ | grep -v '^\s*"' | grep -E '(application|adapters|platform|github\.com)'` to detect forbidden domain imports. Repeat for each layer with its own allowlist.
2. **Detect violations**: Flag any import that violates the dependency hierarchy
3. **Check interfaces**: Verify interfaces are defined in the consuming layer using `grep -rn 'type .* interface' internal/` and cross-reference with import locations
4. **Check signatures**: Verify public method signatures follow conventions using `grep -rn 'func [A-Z]' internal/` and inspect parameter lists
5. **Run static analysis**: `go vet ./...`
6. **Report**: Output violations as `file:line — violation description — suggested fix`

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

## Common Mistakes

- Only checking the file you edited — dependency violations can cascade through transitive imports
- Defining repository interfaces in `adapters/` instead of `domain/`
- Adding external package imports to `domain/` (even indirectly through a vendored path)
- Forgetting to check `go.mod` — new dependencies can violate layer boundaries
