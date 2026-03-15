// Package testdata provides SSE fixtures for testing the AI gateway adapter.
package testdata

// Valid delta event fixture
const ValidDelta = `data: {"type":"delta","delta":{"content":"Hello, world!"}}

`

// Valid tool call event fixture
const ValidToolCall = `data: {"type":"tool_call","tool_call":{"name":"search","arguments":"{\"query\":\"test\"}","id":"call_123"}}

`

// Valid tool result event fixture
const ValidToolResult = `data: {"type":"tool_result","tool_result":{"name":"search","content":"results","id":"call_123"}}

`

// Valid done event fixture
const ValidDone = `data: {"type":"done","stop_reason":"stop"}

`

// Valid error event fixture
const ValidError = `data: {"type":"error","error":"rate limit exceeded","code":"rate_limit"}

`

// Valid usage event fixture
const ValidUsage = `data: {"type":"usage","usage":{"input_tokens":10,"output_tokens":20}}

`

// Malformed JSON fixture
const MalformedJSON = `data: {invalid json}

`

// Unsupported event type fixture
const UnsupportedEvent = `data: {"type":"unknown_event"}

`

// Multi-event stream fixture
const MultiEventStream = `data: {"type":"delta","delta":{"content":"Hello"}}
data: {"type":"delta","delta":{"content":" world"}}
data: {"type":"done","stop_reason":"stop"}

`

// Stream with tool call sequence
const ToolCallStream = `data: {"type":"delta","delta":{"content":"Let me search"}}
data: {"type":"tool_call","tool_call":{"name":"search","arguments":"{}","id":"call_1"}}
data: {"type":"tool_result","tool_result":{"name":"search","content":"result","id":"call_1"}}
data: {"type":"delta","delta":{"content":"Here's what I found"}}
data: {"type":"done","stop_reason":"stop"}

`

// Duplicate terminal events fixture
const DuplicateTerminal = `data: {"type":"done","stop_reason":"stop"}
data: {"type":"done","stop_reason":"stop"}

`
