# F02 Test Plan: Session Management

## Objective And Traceability

- Feature: `F02`
- Stories: `F02-US01`, `F02-US02`, `F02-US03`, `F02-US04`
- PRD acceptance criteria: `AC1`, `AC6`, `AC8`
- Technical design: [../tdds/02-session-management.md](../tdds/02-session-management.md)

## Fixtures, Environments, And Data Setup

- data fixtures:
  - `subject_a_sessions`
  - `subject_b_sessions`
  - `session_with_recent_turns`
  - `archived_session`
- environments:
  - `unit` for session invariant logic
  - `contract` for create/list/detail GraphQL payloads
  - `integration` with Postgres and authenticated callers

## Coverage By Level

- Unit:
  - session ownership and status invariants
  - pagination parameter validation
- Contract:
  - `createChatSession`, `chatSessions`, and `chatSession` payload shapes
- Integration:
  - create/list/detail against Postgres
  - cross-user access blocking
  - session detail includes turn and terminal summary data
- Load:
  - paginated session list performance under realistic account histories

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F02-TC01` | Unit | Automated | create session invariant check | new session is valid with owner and timestamps |
| `F02-TC02` | Contract | Automated | `createChatSession` response contract | returned session fields match schema expectations |
| `F02-TC03` | Integration | Automated | create session as authenticated subject | session row is persisted and owned by caller |
| `F02-TC04` | Integration | Automated | list returns only caller sessions | foreign sessions are excluded |
| `F02-TC05` | Integration | Automated | fetch detail returns recent turns and terminal summary | session detail includes expected turn summaries |
| `F02-TC06` | Integration | Automated | foreign session fetch is denied | no foreign session data is exposed |
| `F02-TC07` | Integration | Automated | archived session remains readable | detail succeeds while later turn creation stays blocked elsewhere |
| `F02-TC08` | Load | Automated | list latency under realistic pagination | p95 list latency remains within expected bounds |

## Negative Cases

- malformed session ID
- pagination cursor mismatch or invalid limit
- detail lookup for non-existent session

## Observability Checks

- create and detail logs include `sessionId`
- authorization failures are distinguishable from not-found conditions in telemetry
- pagination metrics expose request size and latency without payload leakage

## Exit Criteria

- authenticated create/list/detail paths pass end to end
- cross-user isolation is verified in integration coverage
- session detail remains coherent without requiring live replay state
