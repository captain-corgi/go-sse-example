---
name: implement-feature
description:
  Implements a feature following the project's TDD thin vertical slice approach.
  Reads the feature TDD and test plan, writes tests first (RED), then implementation (GREEN),
  then refactors. References docs/tdds/ and docs/tests/ for the specified feature ID.
---

# Implement Feature (TDD)

## Arguments

- $FEATURE_ID: Feature ID (F01-F07) matching docs/backlogs/ stories

## Context Sources

Always read these before starting implementation:

1. `docs/tdds/$FEATURE_ID.md` — Technical design with vertical slice order
2. `docs/tests/$FEATURE_ID.md` — Test plan with acceptance criteria
3. `docs/ddd.md` — Domain model for entity/VO/invariant references
4. `docs/prd.md` — Product requirements for acceptance criteria cross-check
5. `CLAUDE.md` — Project conventions and architecture rules

## Process

### 1. Analysis (before writing any code)

- Read the TDD and test plan for the feature
- Identify all thin vertical slices and their dependency order
- Map each slice to the domain layer it primarily affects
- List all interfaces/entities/value objects needed
- Check for dependencies on previously implemented features

### 2. For each thin vertical slice (in documented order):

#### RED phase — Write failing tests

- Create table-driven tests for domain rules and invariants
- Create fuzz tests for SSE parser components (F04+)
- Create contract tests for interfaces (mock implementations)
- Create SSE fixture files in `testdata/` if needed (never modify existing)
- Verify tests compile and fail: `go test -race -count=1 ./path/...`

#### GREEN phase — Write minimal implementation

- Implement the minimum code to make tests pass
- Follow clean architecture dependency rules strictly
- Define interfaces where consumed, not where implemented
- Use `context.Context` as first argument on public methods
- Handle streaming state and cancellation explicitly (not deferred)
- Verify: `go test -race -count=1 ./path/...`

#### REFACTOR phase — Clean up

- Remove duplication while keeping tests green
- Ensure naming follows Go conventions
- Verify dependency direction with `go vet ./...`
- Run race detector: `go test -race ./...`

### 3. Feature Completion

- Run full test suite: `go test -race ./...`
- Run static analysis: `go vet ./...`
- Cross-check all acceptance criteria from the TDD
- Verify test coverage targets (80% for domain/application)
- Summarize what was implemented and any deviations from the TDD

## Conventions (from CLAUDE.md)

- Table-driven tests for domain rules and adapters
- Fuzz tests for SSE parser
- Interfaces defined where consumed
- Accept interfaces, return structs
- 80% coverage target for domain/application layers
- Race detector required for streaming packages

## Exit Criteria

- All thin vertical slices for the feature are implemented
- All tests pass with `-race` flag
- `go vet ./...` reports no issues
- Acceptance criteria from TDD are satisfied
- No architecture dependency violations
