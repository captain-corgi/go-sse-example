---
name: scaffold-layer
description:
  Use when creating a new package directory under internal/{layer}/ for the first
  time. Do NOT use for adding files to existing packages.
---

# Scaffold Architecture Layer

## Arguments

- $LAYER: Layer name (domain, application, adapters, platform)
- $PACKAGE: Package name within the layer (e.g., "conversation", "streamrelay")
- $COMPONENTS: Comma-separated list of components to stub (e.g., "ChatSession,ChatTurn,ChatRepository")

## Pre-flight Checks

1. Verify the layer is valid (domain, application, adapters, platform)
2. Check if the package directory already exists — if so, warn and confirm
3. Read `docs/ddd.md` to validate component names against the domain model
4. Read `CLAUDE.md` for architecture context

## Layer-Specific Rules

### domain

- **No external imports** — only Go stdlib allowed
- Contains: entities, value objects, domain services, repository interfaces (ports)
- Package doc: `// Package {name} implements the {BoundedContext} bounded context.`
- Files: `entities.go`, `value_objects.go`, `services.go`, `ports.go`, `{name}_test.go`

### application

- **Imports**: domain layer only
- Contains: use cases, orchestration, transaction boundaries
- Package doc: `// Package {name} implements use cases for {domain concept}.`
- Files: `usecases.go`, `orchestrator.go`, `{name}_test.go`

### adapters

- **Imports**: domain and application layers
- Contains: GraphQL resolvers, repository implementations, external clients
- Package doc: `// Package {name} provides adapter implementations for {port}.`
- Files: `repository.go`, `client.go`, `resolver.go`, `{name}_test.go`

### platform

- **Imports**: any layer
- Contains: config, logging, tracing, metrics, HTTP server, graceful shutdown
- Package doc: `// Package {name} provides platform-level {concern}.`
- Files: `config.go`, `server.go`, `{name}_test.go`

## Process

### 1. Create directory structure

```
internal/{layer}/{package}/
```

### 2. Generate package files

For each component, use the appropriate template:

**Entity:**
```go
type {Name} struct {
    ID   string
    // fields from ddd.md
}

func New{Name}(/* params */) (*{Name}, error) {
    // validate invariants
    return &{Name}{}, nil
}
```

**Value Object:**
```go
type {Name} struct {
    // immutable fields
}

func New{Name}(/* params */) ({Name}, error) {
    // validate on construction
    return {Name}{}, nil
}

func (v {Name}) IsZero() bool { ... }
```

**Interface/Port:**
```go
// {Name} is defined where consumed, not where implemented.
type {Name} interface {
    Method(ctx context.Context, ...) (..., error)
}
```

**Domain Service:**
```go
type {Name}Service interface {
    DoSomething(ctx context.Context, ...) error
}
```

### 3. Generate test file

- Read the feature TDD (`docs/tdds/{NN-name}.md`) and test plan (`docs/tests/{NN-name}.md`) before writing tests
- Pre-fill test case names from the TDD's acceptance criteria and domain invariants
- Use table-driven test skeleton:

```go
func Test{Name}(t *testing.T) {
    tests := []struct {
        name    string
        setup   func()
        want    expected
        wantErr bool
    }{
        {"validation: {rule from TDD}", ...},
        {"happy path: {scenario from TDD}", ...},
        {"invariant: {invariant from ddd.md}", ...},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) { ... })
    }
}
```

### 4. Verify

- `go vet ./internal/{layer}/{package}/...`
- `go build ./internal/{layer}/{package}/...`
- Confirm no forbidden imports in domain layer: `grep -rn 'github\.com' internal/domain/{package}/`

## Domain Model Reference

See `docs/ddd.md` for the canonical domain model including entities, value objects, and ports per bounded context.

## Common Mistakes

- Scaffolding a package that already exists — check first with `ls internal/{layer}/`
- Creating interface implementations in domain layer — interfaces are ports, implementations go in adapters
- Leaving `// TODO` placeholders in test cases — read the TDD and pre-fill from acceptance criteria
- Adding external imports to domain layer packages
