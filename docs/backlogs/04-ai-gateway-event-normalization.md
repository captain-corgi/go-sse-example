# F04 Backlog: AI Gateway & Event Normalization

## Feature Goal

Implement the adapter boundary to the upstream AI service, including REST request submission, SSE stream parsing, event validation, and normalized `ChatEvent` production.

## Expected Outcome

- the BFF can talk to the upstream AI service without leaking provider-specific frames to the frontend
- malformed or unsupported upstream events fail closed
- normalized events become the only stream currency for downstream replay and subscriptions

## Story Summary

| Story ID | Priority | Points | Dependencies | Summary |
| --- | --- | --- | --- | --- |
| `F04-US01` | `P0` | `5` | `F03-US01`, `F03-US03` | Submit upstream AI requests through a dedicated adapter |
| `F04-US02` | `P0` | `5` | `F04-US01` | Parse upstream SSE frames into adapter-level events |
| `F04-US03` | `P0` | `5` | `F04-US02` | Validate and normalize provider events into `ChatEvent` |
| `F04-US04` | `P1` | `3` | `F04-US02`, `F04-US03` | Map provider errors and malformed events to stable failure codes |

## User Stories

### `F04-US01` Upstream Request Adapter

As the BFF, I need a dedicated AI adapter so that message submission can be translated into provider-specific REST requests without leaking provider semantics into the domain.

Acceptance criteria:

- upstream request building lives behind `AIStreamClient`
- request headers and payload shape are contract-tested
- request correlation includes the local `streamId` and request identifiers where allowed

### `F04-US02` SSE Parser

As the stream relay, I need parsed provider events so that downstream logic can reason about event types and payloads without dealing with raw wire frames.

Acceptance criteria:

- SSE frame parsing is isolated from domain normalization
- malformed JSON or malformed frame structure is detected explicitly
- parser behavior is deterministic under repeated fixture playback

### `F04-US03` Event Validation And Normalization

As the frontend and domain model, I need a stable `ChatEvent` envelope so that the FE receives one contract regardless of provider quirks.

Acceptance criteria:

- validated upstream events map into the agreed `ChatEvent` shape
- provider-specific fields that do not belong in the FE contract are dropped or transformed before publish
- raw provider frames never cross the adapter boundary

### `F04-US04` Stable Failure Mapping

As QA and operations, I need malformed or unsupported provider behavior to map into stable failure codes so that incidents and tests are understandable.

Acceptance criteria:

- malformed or unsupported upstream events result in `VALIDATION_FAILED`
- upstream connectivity failures map to stable operational failure codes
- failure mapping does not expose raw provider payloads to the FE

## Non-Goals And Deferred Items

- multiple AI providers
- provider-specific optimization beyond the agreed contract
- storage of raw upstream SSE payloads

## Delivery Risks

- provider contract drift can break normalization unexpectedly if fixture coverage is weak
- direct exposure of provider semantics can create hard-to-reverse FE coupling

## Assumptions

- one upstream AI service is the only provider in v1
- contract fixtures can be maintained alongside implementation to catch drift

## Rollout Notes

- release this behind fixture-backed integration tests before FE streaming is enabled broadly
- treat adapter logs as metadata-only by default
