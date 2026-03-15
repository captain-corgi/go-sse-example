---
name: implement-feature
description:
  Use when implementing a single feature (F01-F07) end-to-end with TDD. For
  multi-feature parallel execution, use /implement-team.
---

# Implement Feature (TDD)

## Skill Dependencies

- `/scaffold-layer`: invoke before implementing a new bounded context package
- `/review-architecture`: invoke after completing each vertical slice

## Arguments

- $FEATURE_ID: Feature ID (F01-F07) matching docs/backlogs/ stories

## Context Sources

Always read these before starting implementation:

1. `docs/tdds/{NN-name}.md` — Technical design with vertical slice order
2. `docs/tests/{NN-name}.md` — Test plan with acceptance criteria
3. `docs/ddd.md` — Domain model for entity/VO/invariant references
4. `docs/prd.md` — Product requirements for acceptance criteria cross-check
5. `CLAUDE.md` — Project conventions and architecture rules

### Deriving doc paths from feature ID

The `{NN-name}` prefix is NOT the feature ID. To find the correct filenames:

1. Extract the numeric suffix from the feature ID (F01 → "01", F07 → "07")
2. Read `docs/backlogs/index.md` and match the numeric prefix to the feature row
3. Use the filename from the "File" column (e.g., `01-identity-access` for F01)

Example: F03 → prefix "03" → `docs/tdds/03-turn-submission-idempotency.md`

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

## Conventions

Follow all conventions from CLAUDE.md without exception.

## Exit Criteria

- All thin vertical slices for the feature are implemented
- All tests pass with `-race` flag
- `go vet ./...` reports no issues
- Acceptance criteria from TDD are satisfied
- No architecture dependency violations

## Common Mistakes

- Writing implementation code before tests (violates TDD RED-first discipline)
- Skipping the REFACTOR phase — even if tests pass, duplication accumulates
- Not running `go test -race` — race conditions in streaming code are silent failures
- Implementing adapter code (repository impls, resolvers) in the domain layer
- Modifying `testdata/` fixtures — existing fixtures are deterministic test contracts
