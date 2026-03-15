# F02 Technical Design: Session Management

## Purpose And Scope

This feature implements the durable session lifecycle: create a `ChatSession`, list the caller's sessions, and fetch one owned session with recent turn summaries and terminal stream outcome data.

## Traceability

- Backlog stories: `F02-US01`, `F02-US02`, `F02-US03`, `F02-US04`
- DDD contexts: `Conversation`, `IdentityAccess`
- ADRs: none direct; follows the existing durable-state choice of Postgres

## Touched Interfaces

- GraphQL operations:
  - `Mutation.createChatSession`
  - `Query.chatSessions`
  - `Query.chatSession`
- Domain types:
  - `ChatSession`
  - `ChatTurn`
  - `Subject`
- Ports:
  - `ChatRepository`
  - `Authorizer`

## Layer Responsibilities

- `domain`
  - define `ChatSession` invariants and allowable status transitions
  - define session-level ownership rules
- `application`
  - coordinate create/list/get use cases
  - attach ownership checks before repository calls
  - map durable state into read models for list and detail queries
- `adapters`
  - GraphQL resolvers for create/list/detail
  - Postgres repository implementation
- `platform`
  - request-scoped transactions for write paths
  - pagination defaults and safe query limits

## Session Lifecycle Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant GQL as GraphQL Resolver
    participant AZ as Authorizer
    participant APP as Session Service
    participant REPO as ChatRepository
    participant DB as Postgres

    FE->>GQL: createChatSession(input)
    GQL->>AZ: Validate caller
    AZ-->>GQL: allow
    GQL->>APP: Create session
    APP->>REPO: Insert ChatSession(subjectId, title)
    REPO->>DB: INSERT session row
    DB-->>REPO: session record
    REPO-->>APP: ChatSession
    APP-->>GQL: ChatSessionView
    GQL-->>FE: createChatSession payload
```

## Read/Write Shape

```mermaid
flowchart TD
    A[GraphQL create/list/detail] --> B[Application session use cases]
    B --> C[Authorizer]
    B --> D[ChatRepository]
    D --> E[(Postgres sessions)]
    D --> F[(Postgres turn summaries)]
    E --> G[Session list/detail read model]
    F --> G
    G --> H[GraphQL response]
```

## Storage And State Impact

- Postgres owns session rows and recent turn summary data used in detail views.
- Redis is not required for this feature.
- Session detail should consume terminal stream outcome summary only, not token-level event history.

## Failure Modes And Security Notes

- unauthorized create/list/detail -> auth failure from `F01`
- unknown session ID -> not found or authorization failure depending on policy shape
- archived or closed session -> creation of new turns blocked later in `F03`
- cross-user access must never leak session existence through richer error detail

## Observability Notes

- track session create/list/detail request counts and latencies
- include `sessionId` in logs for create and detail paths
- distinguish authorization failures from repository failures

## Implementation Constraints

- keep read models distinct from aggregate state so later streaming summaries do not distort session storage
- pagination defaults must match the PRD and stay consistent between resolver and repository
- avoid coupling session detail rendering to Redis replay state
