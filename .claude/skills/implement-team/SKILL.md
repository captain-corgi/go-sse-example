---
name: implement-team
description:
  Use when implementing 2+ features (F01-F07) that warrant parallel layer execution
  with review checkpoints. For single features, prefer /implement-feature.
---

# Implement Feature Team

## When to Use vs /implement-feature

- **This skill** (`/implement-team`): 2+ features with parallel layer execution, coordinated review checkpoints, and team coordination overhead
- **`/implement-feature`**: Single feature, simpler flow, no team setup

Use this skill when the parallelism benefit outweighs the team coordination cost — typically 2+ features from the same milestone.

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
2. **Check TDD existence** — For each feature ID, verify `docs/tdds/{NN-name}.md` and `docs/tests/{NN-name}.md` exist (see Feature-to-Doc Mapping below)
3. **Verify dependency chain** — Read `docs/backlogs/index.md` and confirm all prerequisite features are included or already implemented (check for existing Go files in the feature's bounded context directories)
4. **Feature order** — Sort features by dependency chain. Key dependencies from `docs/backlogs/index.md`:
   - F01 → F02 → F03 → F04 → F05
   - F03 depends on [F01, F02]
   - F05 depends on [F03, F04]
   - F06 depends on [F01, F04, F05]
   - F07 depends on [F01, F03, F05]
   - F06 and F07 are independent of each other

If any validation fails, report the issue and stop. Do NOT create the team.

## Feature-to-Doc Mapping

Derive doc filenames from feature IDs:

1. Extract the numeric suffix (F01 → "01")
2. Read `docs/backlogs/index.md` and find the row matching the feature ID
3. Use the filename from the "File" column (e.g., `01-identity-access` for F01)
4. TDD: `docs/tdds/{NN-name}.md`, Test plan: `docs/tests/{NN-name}.md`

## Team and Task Creation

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

Cross-feature dependencies chain tasks sequentially based on the dependency graph above:

- BOTH reviews for feature X must complete before {next}-domain-app starts
- F06 and F07 are independent — their domain-app tasks can start in parallel once F05 reviews pass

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

### Agent Type Fallbacks

If custom agent types (`architect-reviewer`, `domain-expert`) are not available, fall back to `general-purpose` with `subagent_type: Explore` and include the review checklists from the agent definitions in the prompt.

Since `arch-reviewer` and `domain-reviewer` use custom agent types, their agent definitions (checklist, review process, output format) are loaded automatically. Their prompts only need team coordination instructions — do NOT duplicate the review checklists.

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

### 6. Failure Handling

- **Teammate crash / no response**: If a teammate does not respond within 5 minutes after an assignment, send a follow-up message. If still no response after 10 minutes, reassign the task to the other implementer (alpha ↔ bravo) with an expanded scope.
- **TaskUpdate failure**: If TaskUpdate returns an error, retry once. If it fails again, proceed with the work and note the issue in your completion report.
- **Review loop**: If a feature fails review more than 2 rounds, escalate to the user with the specific issues before continuing.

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

## Workflow

Follow /implement-feature's TDD RED-GREEN-REFACTOR process. Read CLAUDE.md and the feature TDD/test plan before starting each task.

## Analysis Phase
1. Read the feature TDD: docs/tdds/{NN-name}.md
2. Read the feature test plan: docs/tests/{NN-name}.md
3. Read docs/ddd.md for entity/VO/port definitions
4. Read CLAUDE.md for project conventions
5. Identify all entities, value objects, interfaces, and services needed
6. Map each item to its correct layer and bounded context package

## Conventions
Follow all Go conventions from CLAUDE.md without exception.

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

## Workflow

Follow /implement-feature's TDD RED-GREEN-REFACTOR process. Read CLAUDE.md and the feature TDD/test plan before starting each task.

## Analysis Phase
1. Read the feature TDD: docs/tdds/{NN-name}.md
2. Read the feature test plan: docs/tests/{NN-name}.md
3. Read docs/ddd.md for entity/VO/port definitions
4. Read CLAUDE.md for project conventions
5. Read the domain/application code that impl-alpha has created — your adapters MUST implement the interfaces defined there
6. Identify all repository implementations, resolvers, clients, and platform components needed

## Conventions
Follow all Go conventions from CLAUDE.md without exception.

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

## Common Mistakes

- Spawning teammates before creating all tasks — tasks must exist before agents check TaskList
- Assigning work via broadcast instead of direct SendMessage — teammates need specific task IDs
- Not waiting for both reviews before proceeding to the next feature — a feature is only "done" when BOTH arch-reviewer and domain-reviewer pass
- Re-assigning a review task instead of creating a fix task — reviews are read-only, fixes go to implementers
- Skipping the dependency validation step — implementing F05 before F03 will fail because domain types are missing
