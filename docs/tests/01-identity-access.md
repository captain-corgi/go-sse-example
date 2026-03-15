# F01 Test Plan: Identity Access

## Objective And Traceability

- Feature: `F01`
- Stories: `F01-US01`, `F01-US02`, `F01-US03`, `F01-US04`
- PRD acceptance criteria: `AC1`, `AC6`, `AC9`
- Technical design: [../tdds/01-identity-access.md](../tdds/01-identity-access.md)

## Fixtures, Environments, And Data Setup

- credential fixtures:
  - `auth_valid_user_token`
  - `auth_valid_admin_token`
  - `auth_invalid_signature_token`
  - `auth_missing_token`
- resource fixtures:
  - owned session/turn/stream identifiers
  - foreign session/turn/stream identifiers
- environments:
  - `unit` for verifier and policy logic
  - `contract` for GraphQL `me` response and auth error shape
  - `integration` for end-to-end query, mutation, and subscription auth

## Coverage By Level

- Unit:
  - token verification stub behavior
  - owner-based access decisions
  - auth failure code mapping
- Contract:
  - `Query.me` payload shape
  - unauthenticated and unauthorized GraphQL error shape
- Integration:
  - auth context available to queries, mutations, and subscriptions
  - cross-owner access blocked consistently
- Load:
  - low-cost auth verification benchmark under concurrent requests

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F01-TC01` | Unit | Automated | valid stub token resolves `Subject` | `subjectId` and roles are returned consistently |
| `F01-TC02` | Unit | Automated | missing token fails unauthenticated | stable unauthenticated error code is returned |
| `F01-TC03` | Unit | Automated | owner access policy allows owned resource | authorization returns allow for owned session, turn, and stream |
| `F01-TC04` | Unit | Automated | owner access policy denies foreign resource | authorization returns denied without leaking resource data |
| `F01-TC05` | Contract | Automated | `Query.me` response contract | response fields match the agreed `MeView` shape |
| `F01-TC06` | Integration | Automated | authenticated query path works | `me` and a protected operation succeed with the same auth context |
| `F01-TC07` | Integration | Automated | subscription auth uses same policy as HTTP | unauthorized stream subscription is rejected before replay begins |
| `F01-TC08` | Load | Automated | concurrent auth overhead stays bounded | auth layer does not dominate request latency under expected concurrency |

## Negative Cases

- malformed credential headers
- reserved `admin` or `service` roles present but not allowed to bypass owner rules implicitly
- auth failure during SSE handshake

## Observability Checks

- logs contain `requestId` and `subjectId` when auth succeeds
- logs do not contain raw tokens
- auth metrics distinguish unauthenticated vs unauthorized failures

## Exit Criteria

- all automated scenarios pass in `unit`, `contract`, and `integration`
- unauthorized access is blocked the same way across query, mutation, and subscription flows
- auth telemetry checks pass without secret leakage
