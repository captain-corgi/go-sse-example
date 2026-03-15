# F01 Backlog: Identity Access

## Feature Goal

Create the authentication and authorization foundation for all GraphQL operations by resolving a `Subject` from JWT-like credentials, enforcing owner-based access rules, and exposing a stable `me` query.

## Expected Outcome

- every request can resolve an authenticated subject or fail predictably
- session, turn, and stream resources can be checked against owner-based access rules
- the frontend can call `Query.me` to bootstrap user state

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F01-US01` | `P0` | `3` | None | Stub token verification and subject resolution |
| `F01-US02` | `P0` | `3` | `F01-US01` | Owner-based authorization for session, turn, and stream access |
| `F01-US03` | `P1` | `2` | `F01-US01` | Expose `Query.me` with stable subject fields |
| `F01-US04` | `P1` | `2` | `F01-US01`, `F01-US02` | Stable auth error handling and safe observability |

## User Stories

### `F01-US01` Stub Token Verification And Subject Resolution

As the BFF, I need to verify a JWT-like token through a replaceable boundary so that authenticated requests carry a trusted `Subject` into application services.

Acceptance criteria:

- requests without credentials fail with a stable unauthenticated error
- requests with valid stub credentials resolve `subjectId`, roles, and basic profile fields
- token verification remains behind a boundary that can later swap to a real IdP

### `F01-US02` Owner-Based Authorization

As the platform, I need owner-based authorization rules so that a user can access only their own `ChatSession`, `ChatTurn`, and `ChatStream` resources.

Acceptance criteria:

- access checks exist for session, turn, and stream resources
- cross-owner access fails with a stable authorization error
- `admin` and `service` roles remain reserved in the model even if v1 rules stay owner-first

### `F01-US03` `Query.me`

As the frontend, I need a `me` query so that the app can bootstrap signed-in state without special-case REST calls.

Acceptance criteria:

- authenticated requests receive a stable `MeView`
- unauthenticated requests fail consistently
- `me` uses the same subject context as the rest of the GraphQL API

### `F01-US04` Auth Error Model And Safe Logging

As operations and QA, I need predictable auth failures and safe logging so that auth issues are diagnosable without leaking secrets.

Acceptance criteria:

- auth failures use stable error codes and messages
- logs and traces include `requestId` and `subjectId` when available
- tokens and raw credential material never appear in logs or GraphQL errors

## Non-Goals And Deferred Items

- real IdP integration
- refresh token handling
- fine-grained permissions beyond owner-based rules
- service-to-service policy expansion beyond reserved role support

## Delivery Risks

- auth behavior can drift if GraphQL transport, subscription auth, and repository ownership checks use different rules
- a thin stub can become a hidden production dependency if the replacement boundary is not explicit from day one

## Assumptions

- the FE can provide a bearer-style token or equivalent credential on every GraphQL request and SSE subscription handshake
- owner-based access is sufficient for v1 product behavior

## Rollout Notes

- implement this feature before any session, turn, or stream feature reaches shared environments
- treat `Query.me` as the frontend bootstrap canary for the auth boundary
