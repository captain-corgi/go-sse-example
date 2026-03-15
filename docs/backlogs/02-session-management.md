# F02 Backlog: Session Management

## Feature Goal

Provide durable chat session lifecycle operations so authenticated users can create sessions, list their sessions, and read one session with recent turn state.

## Expected Outcome

- users can create a new `ChatSession`
- users can list only their own sessions
- users can fetch one session and see recent turn and terminal stream status

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F02-US01` | `P0` | `3` | `F01-US01`, `F01-US02` | Create a chat session for the authenticated subject |
| `F02-US02` | `P0` | `3` | `F02-US01` | List sessions with stable pagination defaults |
| `F02-US03` | `P0` | `3` | `F02-US01` | Fetch one session with recent turns and terminal outcomes |
| `F02-US04` | `P1` | `2` | `F02-US01`, `F02-US03` | Session status and ownership-safe read models |

## User Stories

### `F02-US01` Create Session

As an authenticated user, I need to create a `ChatSession` so that I can start a new conversation container before sending messages.

Acceptance criteria:

- `Mutation.createChatSession` creates a session owned by the calling subject
- new sessions have stable identifiers and timestamps
- session creation does not require any upstream AI dependency

### `F02-US02` List Sessions

As an authenticated user, I need to list my sessions so that I can navigate my conversation history.

Acceptance criteria:

- `Query.chatSessions` returns only sessions owned by the caller
- pagination defaults are stable and documented
- list items include enough summary data for the FE session picker

### `F02-US03` Fetch Session Detail

As an authenticated user, I need to fetch one session so that I can render recent turns and their terminal outcomes.

Acceptance criteria:

- `Query.chatSession(id)` returns the requested session only if the caller owns it
- the detail view includes recent `ChatTurn` state plus terminal stream outcome where available
- non-owned sessions fail authorization rather than appearing as successful empty results

### `F02-US04` Session Status And Read Model Safety

As the frontend and QA team, I need stable session read models so that session lists and detail views remain consistent while streaming features are built later.

Acceptance criteria:

- session read models remain stable even before token-level streaming exists
- session status does not depend on raw upstream event storage
- archived or closed session states are represented in a way that blocks future turn creation

## Non-Goals And Deferred Items

- automatic title generation
- search and filtering beyond simple pagination
- cross-user shared sessions
- session archival UX beyond backend status support

## Delivery Risks

- session detail can become over-coupled to unfinished streaming models if turn and stream summaries are not clearly separated
- pagination behavior can drift if defaults are not fixed in the contract early

## Assumptions

- recent turn history is sufficient for v1 session detail
- Postgres is the durable source of truth for sessions and turn summary state

## Rollout Notes

- enable session list and detail only after `F01` ownership checks are in place
- keep read models intentionally small to reduce churn before the full stream UI lands
