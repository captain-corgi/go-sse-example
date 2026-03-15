---
name: scaffold-layer
description:
  Scaffolds a new package within the clean architecture layers following
  dependency rules. Creates the package with correct structure, interface definitions,
  and test file stubs based on the DDD model.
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

For each component:

- **Entity** → struct with fields, constructor, validation methods
- **Value Object** → immutable struct, validation on construction
- **Interface/Port** → interface definition with documentation
- **Domain Service** → interface + stub implementation
- **Repository** → interface in domain, implementation stub in adapters

### 3. Generate test file

- Table-driven test skeleton with `func Test{Component}(t *testing.T)`
- Empty test cases as placeholders following the pattern:
  ```go
  tests := []struct {
      name    string
      setup   func()
      want    expected
      wantErr bool
  }{
      // TODO: add test cases from TDD
  }
  ```

### 4. Verify

- `go vet ./internal/{layer}/{package}/...`
- `go build ./internal/{layer}/{package}/...`
- Confirm no forbidden imports in domain layer (grep for non-stdlib imports)

## Domain Model Reference (from DDD)

| Context        | Key Entities          | Key Value Objects        | Key Ports                             |
| -------------- | --------------------- | ------------------------ | ------------------------------------- |
| IdentityAccess | —                     | SubjectRef               | TokenVerifier, Authorizer             |
| Conversation   | ChatSession, ChatTurn | UserMessage              | ChatRepository, IdempotencyRepository |
| StreamRelay    | ChatStream            | ChatEvent, FailureReason | StreamEventStore, StreamPublisher     |
| AIGateway      | —                     | —                        | AIStreamClient                        |
