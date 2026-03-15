# F03 Test Plan: Turn Submission & Idempotency

## Objective And Traceability

- Feature: `F03`
- Stories: `F03-US01`, `F03-US02`, `F03-US03`, `F03-US04`
- PRD acceptance criteria: `AC1`, `AC2`, `AC10`
- Technical design: [../tdds/03-turn-submission-idempotency.md](../tdds/03-turn-submission-idempotency.md)

## Fixtures, Environments, And Data Setup

- request fixtures:
  - `submit_valid_message`
  - `submit_duplicate_client_request_id`
  - `submit_closed_session`
  - `submit_transient_db_failure`
- data setup:
  - one open session owned by caller
  - one foreign session
  - pre-reserved idempotency mapping for retry scenarios
- environments:
  - `unit`, `contract`, `integration`, and focused `load`

## Coverage By Level

- Unit:
  - idempotency decision logic
  - turn invariants and session eligibility checks
- Contract:
  - `submitChatMessage` request and response shape
- Integration:
  - turn persistence
  - idempotent retry behavior
  - foreign-session rejection
  - transaction failure recovery
- Load:
  - concurrent duplicate and unique submit requests

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F03-TC01` | Unit | Automated | turn creation for valid session | valid input produces turn and stream seed metadata |
| `F03-TC02` | Unit | Automated | duplicate `clientRequestId` resolves existing mapping | original identifiers are returned without creating a new turn |
| `F03-TC03` | Contract | Automated | `submitChatMessage` response contract | payload contains `turnId`, `streamId`, and initial stream status |
| `F03-TC04` | Integration | Automated | first submit persists turn | Postgres contains one new turn for the session |
| `F03-TC05` | Integration | Automated | duplicate submit is idempotent | second call returns original identifiers and no new row |
| `F03-TC06` | Integration | Automated | submit to foreign session is denied | auth failure is returned and no turn is created |
| `F03-TC07` | Integration | Automated | transient transaction failure is safe | ambiguous duplicate state is not created after failure |
| `F03-TC08` | Load | Automated | concurrent duplicate submit storm | system preserves idempotent outcome under contention |

## Negative Cases

- empty or malformed `clientRequestId`
- target session is archived or otherwise closed to new turns
- turn creation partially fails after idempotency reservation

## Observability Checks

- metrics distinguish new submit vs idempotent replay
- logs include `turnId` and `streamId` only after successful commit
- no raw message contents are emitted by default

## Exit Criteria

- duplicate retry behavior is stable in unit and integration coverage
- mutation contract is fixed enough for FE implementation
- no ambiguous partial-write outcome remains in tested failure paths
