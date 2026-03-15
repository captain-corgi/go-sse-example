# F01 Technical Design: Identity Access

## Purpose And Scope

This feature establishes request authentication, subject resolution, owner-based authorization, and the `Query.me` bootstrap path. It applies to every GraphQL query, mutation, and subscription, even though `me` is the only user-visible operation introduced directly by this feature.

## Traceability

- Backlog stories: `F01-US01`, `F01-US02`, `F01-US03`, `F01-US04`
- DDD contexts: `IdentityAccess`
- ADRs: none direct; follows the JWT stub boundary defined in existing docs

## Touched Interfaces

- GraphQL operations:
  - `Query.me`
  - authorization pre-checks for all other GraphQL operations
- Domain types:
  - `Subject`
  - `Role`
  - `SubjectRef`
  - `FailureReason` for auth failures
- Ports:
  - `TokenVerifier`
  - `Authorizer`

## Layer Responsibilities

- `domain`
  - define `Subject`, role semantics, and owner-based policy rules
  - define stable auth failure codes
- `application`
  - resolve request subject from credentials
  - run resource-level authorization checks before use case execution
  - provide a small query service for `me`
- `adapters`
  - extract credentials from GraphQL HTTP and SSE subscription requests
  - implement the stub `TokenVerifier`
  - map auth failures into GraphQL-safe errors
- `platform`
  - configure auth headers, token stub inputs, and shared request metadata
  - ensure traces and logs carry `requestId` and `subjectId` when available

## Request Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant GQL as GraphQL Adapter
    participant TV as TokenVerifier
    participant AZ as Authorizer
    participant APP as Me Query Service

    FE->>GQL: Query.me + credentials
    GQL->>TV: Verify token
    TV-->>GQL: Subject claims or auth error
    GQL->>AZ: Authorize self access
    AZ-->>GQL: allow
    GQL->>APP: Load subject view
    APP-->>GQL: MeView
    GQL-->>FE: me payload
```

## Interface Structure

```mermaid
classDiagram
    class Subject {
      +subjectId
      +roles
      +displayName
    }
    class TokenVerifier {
      <<interface>>
      +Verify(ctx, credential) Subject|error
    }
    class Authorizer {
      <<interface>>
      +CanAccessSession(ctx, subject, sessionId) error
      +CanAccessTurn(ctx, subject, turnId) error
      +CanAccessStream(ctx, subject, streamId) error
    }
    class MeQueryService {
      +GetMe(ctx, subject) MeView
    }
    TokenVerifier --> Subject
    Authorizer --> Subject
    MeQueryService --> Subject
```

## Storage And State Impact

- No feature-owned Postgres or Redis data is introduced here.
- Subject identity is request-scoped and should not become mutable global state.
- Authorization checks depend on repository-backed ownership lookups owned by later features.

## Failure Modes And Security Notes

- missing credentials -> unauthenticated failure
- invalid or expired stub token -> unauthenticated failure
- ownership mismatch -> authorization failure
- tokens and raw credential material must never appear in logs or GraphQL errors
- subscription auth must use the same policy path as query and mutation auth

## Observability Notes

- tag requests with `requestId`
- tag authenticated flows with `subjectId`
- emit auth failure counters split by unauthenticated vs unauthorized
- log denial reason codes without credential contents

## Implementation Constraints

- keep the verifier replaceable; do not couple domain code to the stub implementation
- define interfaces where consumed so GraphQL transport can share auth behavior across HTTP and SSE
- avoid package-level auth state
