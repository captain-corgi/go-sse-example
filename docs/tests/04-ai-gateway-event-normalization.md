# F04 Test Plan: AI Gateway & Event Normalization

## Objective And Traceability

- Feature: `F04`
- Stories: `F04-US01`, `F04-US02`, `F04-US03`, `F04-US04`
- PRD acceptance criteria: `AC5`, `AC7`, `AC9`, `AC10`
- Technical design: [../tdds/04-ai-gateway-event-normalization.md](../tdds/04-ai-gateway-event-normalization.md)

## Fixtures, Environments, And Data Setup

- upstream request fixtures:
  - `ai_submit_valid_request`
  - `ai_submit_missing_header`
- SSE fixtures:
  - `ai_stream_valid_delta`
  - `ai_stream_valid_tool_sequence`
  - `ai_stream_malformed_json`
  - `ai_stream_unsupported_event`
  - `ai_stream_duplicate_terminal`
  - `ai_stream_upstream_disconnect`
- environments:
  - `unit` for parser and normalizer
  - `contract` for upstream request and normalized-event schema checks
  - `integration` with mock AI service

## Coverage By Level

- Unit:
  - SSE parser behavior on valid and invalid frames
  - normalization rules for each supported provider event
  - failure mapping for malformed inputs
- Contract:
  - upstream REST request contract
  - normalized `ChatEvent` shape compatibility
- Integration:
  - mock AI service end-to-end adapter behavior
  - provider disconnect and malformed frame handling
- Load:
  - parser throughput and allocation profile under long streams

## Scenario Catalog

| Test ID | Level | Mode | Description | Pass Criteria |
| --- | --- | --- | --- | --- |
| `F04-TC01` | Unit | Automated | valid delta frame parses and normalizes | `MESSAGE_DELTA` event is produced correctly |
| `F04-TC02` | Unit | Automated | malformed JSON frame is rejected | parser or normalizer returns `VALIDATION_FAILED` path |
| `F04-TC03` | Unit | Automated | unsupported provider event is rejected | no raw provider event escapes normalization |
| `F04-TC04` | Contract | Automated | upstream REST request contract | required headers and body fields match agreed contract |
| `F04-TC05` | Contract | Automated | normalized event contract | `ChatEvent` categories and field shapes remain compatible |
| `F04-TC06` | Integration | Automated | valid SSE stream relays normalized events | mock AI stream produces expected normalized sequence |
| `F04-TC07` | Integration | Automated | duplicate provider terminal event is handled safely | only one terminal outcome is surfaced downstream |
| `F04-TC08` | Integration | Automated | upstream disconnect maps to failure | stable failure code is produced without raw payload exposure |
| `F04-TC09` | Load | Automated | parser benchmark on long streams | throughput and allocation profile stay within expected bounds |

## Negative Cases

- missing correlation data required for normalization
- provider sends unsupported event ordering
- provider request returns non-successful HTTP status before streaming begins

## Observability Checks

- parser, normalization, and upstream-connect failures emit separate metrics
- logs redact provider payload contents
- traces link upstream request spans to `streamId`

## Exit Criteria

- parser and normalizer are deterministic against stored fixtures
- malformed or unsupported input always fails closed
- contract tests protect both the upstream request shape and the normalized event shape
