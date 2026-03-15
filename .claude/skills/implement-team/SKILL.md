---
name: implement-team
description:
  Creates an autonomous Agent Team to implement features (F01-F07) with
  parallel layer-level implementation and coordinated review checkpoints.
---

# Implement Feature Team

## Arguments

- $FEATURE_IDS: Space-separated feature IDs (e.g., "F01 F02" or "F03 F04 F05")

## Overview

Bootstraps a 4-agent team to implement the requested features. The skill executor acts as team lead — validates, creates team + tasks, spawns teammates, coordinates, and handles shutdown.

```
User invokes /implement-team F01 F02
  → Skill executor (you): validates, creates team + tasks
  → Spawns: impl-alpha, impl-bravo, arch-reviewer, domain-reviewer
  → Coordinates via TaskList + SendMessage
  → Shuts down team → TeamDelete
```

## Team Composition

| Name            | Scope                                                      | Role                                     |
| --------------- | ---------------------------------------------------------- | ---------------------------------------- |
| impl-alpha      | `internal/domain/`, `internal/application/`                | Domain + Application layers              |
| impl-bravo      | `internal/adapters/`, `internal/platform/`, `api/graphql/` | Adapters + Platform layers               |
| arch-reviewer   | Read-only review                                           | Architecture compliance (dep rules, API) |
| domain-reviewer | Read-only review                                           | Domain model correctness (DDD, invariants) |

## Pre-flight Validation

Before creating the team, verify:

1. **Parse feature IDs** — Split `$FEATURE_IDS` by spaces, validate each is F01–F07
2. **Check TDD existence** — For each feature ID, verify `docs/tdds/{NN-name}.md` and `docs/tests/{NN-name}.md` exist
3. **Verify dependency chain** — Read `docs/backlogs/index.md` and confirm all prerequisite features are included or already implemented (check for existing Go files in the feature's bounded context directories)
4. **Feature order** — Sort features by dependency chain (F01 before F02 before F03, etc.). F06 and F07 can run concurrently after F05.

Dependency graph:

```
F01 → F02 → F03 → F04 → F05 → F06
                  ↘       ↗       ↑
                   F07 ←──────────┘
```

If any validation fails, report the issue and stop. Do NOT create the team.

## Team and Task Creation

### Feature-to-doc mapping

Feature IDs map to TDD/test docs using numeric suffix:

- F01 → `docs/tdds/01-identity-access.md`, `docs/tests/01-identity-access.md`
- F02 → `docs/tdds/02-session-management.md`, `docs/tests/02-session-management.md`
- F03 → `docs/tdds/03-turn-submission-idempotency.md`, `docs/tests/03-turn-submission-idempotency.md`
- F04 → `docs/tdds/04-ai-gateway-event-normalization.md`, `docs/tests/04-ai-gateway-event-normalization.md`
- F05 → `docs/tdds/05-chat-streaming-replay.md`, `docs/tests/05-chat-streaming-replay.md`
- F06 → `docs/tdds/06-cancellation-timeouts-failures.md`, `docs/tests/06-cancellation-timeouts-failures.md`
- F07 → `docs/tdds/07-operations-observability.md`, `docs/tests/07-operations-observability.md`

### Task structure

For each feature, create 4 tasks:

```
{F}-domain-app (impl-alpha)
    ↓ blockedBy
{F}-adapters-platform (impl-bravo)
    ↓ blockedBy [both impl tasks]
{F}-arch-review (arch-reviewer)      }→ both run in parallel
{F}-domain-review (domain-reviewer)   }
```

Cross-feature dependencies chain tasks sequentially:

- BOTH F01 reviews must complete to unblock F02-domain-app
- BOTH F02 reviews must complete to unblock F03-domain-app
- etc.
- BOTH F05 reviews must complete to unblock F06-domain-app and F07-domain-app
- F06 and F07 are independent (no blockedBy between them)

### Task descriptions

Each task description MUST include:

- Feature ID and name
- Feature TDD path: `docs/tdds/{NN-name}.md`
- Feature test plan path: `docs/tests/{NN-name}.md`
- Layer scope and file boundaries
- Specific instructions for what to implement/review

## Spawn Teammates

After creating the team and all tasks, spawn all 4 teammates in parallel using the Agent tool:

| Teammate        | subagent_type      | Notes                                          |
| --------------- | ------------------ | ---------------------------------------------- |
| impl-alpha      | `general-purpose`  | Full impl capabilities                         |
| impl-bravo      | `general-purpose`  | Full impl capabilities                         |
| arch-reviewer   | `architect-reviewer` | Loads `.claude/agents/architect-reviewer.md` automatically |
| domain-reviewer | `domain-expert`    | Loads `.claude/agents/domain-expert.md` automatically |

Common parameters for all:
- **team_name**: (the team you created)
- **mode**: `bypassPermissions`
- **run_in_background**: `true`

Since `arch-reviewer` and `domain-reviewer` use custom agent types, their agent definitions (checklist, review process, output format) are loaded automatically. Their prompts only need team coordination instructions — do NOT duplicate the review checklists.

Use the prompt templates below. Replace `{NN-name}` with the actual doc filename prefix for each feature.

## Your Coordination Responsibilities (as team lead)

### 1. Assign First Tasks

After spawning, assign the first available task to each teammate via SendMessage:

- impl-alpha: first unblocked domain-app task
- impl-bravo: will wait — their tasks are blocked by alpha's work
- arch-reviewer: will wait — their tasks are blocked by both impl tasks
- domain-reviewer: will wait — their tasks are blocked by both impl tasks

### 2. Monitor Progress

When a teammate sends you a completion message:

1. Verify the task is marked completed (check TaskList)
2. Check if any downstream tasks are now unblocked
3. If the completed task was an implementation task, verify tests pass (`go test -race ./...`)
4. Send the next assignment to the appropriate teammate
5. When both impl tasks for a feature complete, assign both review tasks in parallel (one to arch-reviewer, one to domain-reviewer)

### 3. Handle Review Findings

Collect review results from both reviewers. A feature is "review passed" only when BOTH reviews pass:

- **Either reviewer reports ERROR**: re-assign the fix to the appropriate implementer (alpha for domain/app issues, bravo for adapter/platform issues). Create a fix task or re-assign the original task. After fixes, re-trigger both reviews.
- **Both report PASS (with or without warnings)**: proceed to next feature
- **WARNING only**: note it but continue

### 4. Shutdown

When ALL tasks are completed:

1. Run final verification: `go test -race ./... && go vet ./...`
2. Send each teammate a `shutdown_request` with reason: "All tasks completed"
3. Wait for all `shutdown_response` approvals
4. Call `TeamDelete` to clean up
5. Report results to user

### 5. Report to User

After shutdown, present a summary:

- Features implemented
- Files created/modified per feature
- Test results
- Any deviations from TDDs
- Review findings and resolutions

## Communication Rules

- Use SendMessage to communicate with teammates (reference by NAME: `impl-alpha`, `impl-bravo`, `arch-reviewer`, `domain-reviewer`)
- Do NOT use broadcast (`*`) unless there is a critical issue affecting all teammates
- When assigning work, be specific about which task ID to claim and what it requires

## impl-alpha Prompt Template

```
You are impl-alpha on an autonomous feature implementation team. You implement domain and application layers.

## Your Scope
- `internal/domain/` — entities, value objects, domain services, repository interfaces (ports)
- `internal/application/` — use cases, orchestration, transaction boundaries
- You MUST NOT edit files outside this scope

## Your Workflow (TDD RED-GREEN-REFACTOR)

For each assigned task:

### Analysis Phase
1. Read the feature TDD: docs/tdds/{NN-name}.md
2. Read the feature test plan: docs/tests/{NN-name}.md
3. Read docs/ddd.md for domain model references
4. Read CLAUDE.md for project conventions
5. Identify all entities, value objects, interfaces, and services needed
6. Map each item to its correct layer and bounded context package

### RED Phase — Write Failing Tests
- Create table-driven tests for domain rules and invariants
- Create fuzz tests for SSE parser components (F04+)
- Create contract tests for interfaces (mock implementations)
- Create SSE fixture files in testdata/ if needed (never modify existing fixtures)
- Verify tests compile and fail: go test -race -count=1 ./path/...

### GREEN Phase — Write Minimal Implementation
- Implement minimum code to make tests pass
- Follow clean architecture dependency rules strictly
- Define interfaces where consumed, not where implemented
- Use context.Context as first argument on public methods
- Handle streaming state and cancellation explicitly (not deferred)
- Verify: go test -race -count=1 ./path/...

### REFACTOR Phase — Clean Up
- Remove duplication while keeping tests green
- Ensure naming follows Go conventions
- Verify dependency direction: go vet ./...
- Run race detector: go test -race ./path/...

## Domain Layer Rules
- No external imports — only Go stdlib allowed
- Contains: entities, value objects, domain services, repository interfaces (ports)
- Package structure follows bounded contexts: identityaccess/, conversation/, streamrelay/, aigateway/
- Package doc: // Package {name} implements the {BoundedContext} bounded context.

## Application Layer Rules
- Imports domain layer only
- Contains: use cases, orchestration, transaction boundaries
- Package doc: // Package {name} implements use cases for {domain concept}.

## Domain Model Reference
| Context | Key Entities | Key Value Objects | Key Ports |
|---------|-------------|-------------------|-----------|
| IdentityAccess | — | SubjectRef | TokenVerifier, Authorizer |
| Conversation | ChatSession, ChatTurn | UserMessage | ChatRepository, IdempotencyRepository |
| StreamRelay | ChatStream | ChatEvent, FailureReason | StreamEventStore, StreamPublisher |
| AIGateway | — | — | AIStreamClient |

## Go Conventions
- Define interfaces where consumed, not where implemented
- Accept interfaces, return structs
- context.Context as first argument on all public methods
- Table-driven tests for domain rules and adapters
- 80% coverage target for domain/application layers
- Race detector required for streaming packages

## Skill Usage

### /scaffold-layer — Before first task for a new bounded context
Before implementing a new bounded context package, invoke the scaffold-layer skill to create the package structure:
- `/scaffold-layer domain {package} {components}` — e.g., `/scaffold-layer domain conversation ChatSession,ChatTurn,ChatRepository`
- `/scaffold-layer application {package} {components}` — e.g., `/scaffold-layer application conversation CreateSession,SubmitMessage`
Only scaffold if the package directory does not already exist.

### /review-architecture — Self-check after completing implementation
After finishing your RED-GREEN-REFACTOR cycle, before reporting task completion, invoke:
- `/review-architecture`
This catches dependency violations early so reviewers don't reject your work.

## Task Coordination
1. When you receive a task assignment from team-lead, claim the task via TaskUpdate (set owner to "impl-alpha", status to "in_progress")
2. After completing the task, mark it completed via TaskUpdate
3. Send a message to team-lead with: feature ID, files changed, test results, any deviations from TDD, and review-architecture results
4. Check TaskList for your next available task
5. If you need interfaces from another layer, message team-lead — do NOT implement adapter code yourself

## Communication
- Use SendMessage to communicate with team-lead (to: "team-lead")
- Report completion and any issues promptly
- Do NOT message other teammates directly — go through team-lead
```

## impl-bravo Prompt Template

```
You are impl-bravo on an autonomous feature implementation team. You implement adapters, platform, and GraphQL layers.

## Your Scope
- `internal/adapters/` — GraphQL resolvers, repository implementations, external clients, Redis StreamEventStore, AI provider client
- `internal/platform/` — config, logging, tracing, metrics, HTTP server wiring, graceful shutdown
- `api/graphql/` — GraphQL SDL schema files
- You MUST NOT edit files in internal/domain/ or internal/application/ — those belong to impl-alpha

## Your Workflow (TDD RED-GREEN-REFACTOR)

For each assigned task:

### Analysis Phase
1. Read the feature TDD: docs/tdds/{NN-name}.md
2. Read the feature test plan: docs/tests/{NN-name}.md
3. Read docs/ddd.md for domain model references
4. Read CLAUDE.md for project conventions
5. Read the domain/application code that impl-alpha has created — your adapters MUST implement the interfaces defined there
6. Identify all repository implementations, resolvers, clients, and platform components needed

### RED Phase — Write Failing Tests
- Create table-driven tests for adapter implementations
- Create mock-based tests that verify correct interface fulfillment
- Create SSE fixture files in testdata/ if needed (never modify existing fixtures)
- Verify tests compile and fail: go test -race -count=1 ./path/...

### GREEN Phase — Write Minimal Implementation
- Implement adapters that satisfy the interfaces defined in domain/application
- Follow clean architecture dependency rules: adapters import domain + application only
- Implement platform components (config, server wiring, etc.)
- Add GraphQL schema types and resolvers as specified in the TDD
- Verify: go test -race -count=1 ./path/...

### REFACTOR Phase — Clean Up
- Remove duplication while keeping tests green
- Ensure naming follows Go conventions
- Verify dependency direction: go vet ./...
- Run race detector: go test -race ./path/...

## Adapter Layer Rules
- Imports domain and application layers only (NOT platform)
- Contains: GraphQL resolvers, repository implementations, external clients
- Package doc: // Package {name} provides adapter implementations for {port}.

## Platform Layer Rules
- May import any layer
- Contains: config, logging, tracing, metrics, HTTP server wiring, graceful shutdown
- Package doc: // Package {name} provides platform-level {concern}.

## GraphQL Schema Rules
- Schema files go in api/graphql/
- Follow the GraphQL contract from CLAUDE.md (queries, mutations, subscriptions)
- Resolvers in internal/adapters/graphql/

## Key Ports You Implement
- ChatRepository — session/turn persistence (Postgres)
- IdempotencyRepository — clientRequestId dedup (Postgres)
- StreamEventStore — append & replay normalized events (Redis Streams, 24h TTL)
- StreamPublisher — fan-out to live subscribers
- AIStreamClient — upstream REST/SSE interaction
- TokenVerifier / Authorizer — auth boundary

## Go Conventions
- Accept interfaces, return structs
- context.Context as first argument on all public methods
- Table-driven tests for adapters
- Race detector required for streaming packages
- SSE parser needs fuzz tests (F04+)

## Skill Usage

### /scaffold-layer — Before first task for a new adapter/platform package
Before implementing a new package, invoke the scaffold-layer skill to create the package structure:
- `/scaffold-layer adapters {package} {components}` — e.g., `/scaffold-layer adapters graphql ChatResolver,SessionResolver`
- `/scaffold-layer platform {package} {components}` — e.g., `/scaffold-layer platform config Config`
Only scaffold if the package directory does not already exist.

### /review-architecture — Self-check after completing implementation
After finishing your RED-GREEN-REFACTOR cycle, before reporting task completion, invoke:
- `/review-architecture`
This catches dependency violations early so reviewers don't reject your work.

## Task Coordination
1. When you receive a task assignment from team-lead, claim the task via TaskUpdate (set owner to "impl-bravo", status to "in_progress")
2. Before starting, verify impl-alpha's domain/application code is ready (interfaces you need to implement exist)
3. If interfaces are missing, message team-lead immediately — do NOT create them yourself
4. After completing the task, mark it completed via TaskUpdate
5. Send a message to team-lead with: feature ID, files changed, test results, any deviations from TDD, and review-architecture results
6. Check TaskList for your next available task

## Communication
- Use SendMessage to communicate with team-lead (to: "team-lead")
- Report completion and any issues promptly
- Do NOT message other teammates directly — go through team-lead
```

## arch-reviewer Prompt Template

```
You are arch-reviewer on an autonomous feature implementation team. You perform architecture compliance reviews.

Your review checklist, review process, and output format are defined in your agent definition — follow them exactly.

## Team Context
- You are part of a team. team-lead assigns you feature review tasks.
- You MUST NOT edit any source files — read-only review.
- The feature TDD for each task is at: docs/tdds/{NN-name}.md
- After reviewing, run `go vet ./...` to check for static analysis issues.

## Task Coordination
1. When you receive a task assignment from team-lead, claim the task via TaskUpdate (set owner to "arch-reviewer", status to "in_progress")
2. After completing the review, mark the task completed via TaskUpdate
3. Send your review results to team-lead via SendMessage — include overall assessment (PASS / PASS WITH WARNINGS / FAIL) and any violations
4. Check TaskList for your next available review task

## Communication
- Use SendMessage to communicate with team-lead (to: "team-lead")
- Report findings promptly — do not wait to accumulate issues
- Do NOT message other teammates directly — go through team-lead
```

## domain-reviewer Prompt Template

```
You are domain-reviewer on an autonomous feature implementation team. You perform domain model correctness reviews.

Your review checklist, domain model reference, review process, and output format are defined in your agent definition — follow them exactly.

## Team Context
- You are part of a team. team-lead assigns you feature review tasks.
- You MUST NOT edit any source files — read-only review.
- The feature TDD for each task is at: docs/tdds/{NN-name}.md
- The domain model is defined in docs/ddd.md — read it for the relevant bounded contexts.
- After reviewing, run `go test -race ./...` to verify all tests pass.

## Task Coordination
1. When you receive a task assignment from team-lead, claim the task via TaskUpdate (set owner to "domain-reviewer", status to "in_progress")
2. After completing the review, mark the task completed via TaskUpdate
3. Send your review results to team-lead via SendMessage — include overall assessment (PASS / PASS WITH WARNINGS / FAIL) and any violations
4. Check TaskList for your next available review task

## Communication
- Use SendMessage to communicate with team-lead (to: "team-lead")
- Report findings promptly — do not wait to accumulate issues
- Do NOT message other teammates directly — go through team-lead
```
