package aigateway

import (
	"bytes"
	"context"
	"testing"

	domaingateway "github.com/anthropics/go-sse-example/internal/domain/aigateway"
	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// F04-TC01: valid delta frame parses and normalizes
func TestNormalizer_Delta(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_001"

	providerEvent := map[string]any{
		"type": "delta",
		"delta": map[string]any{
			"content": "Hello, world!",
		},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent == nil {
		t.Fatal("expected chat event, got nil")
	}

	if chatEvent.EventType() != streamrelay.MessageDelta {
		t.Errorf("expected MESSAGE_DELTA, got %s", chatEvent.EventType())
	}

	content, ok := chatEvent.Data()["content"].(string)
	if !ok || content != "Hello, world!" {
		t.Errorf("expected content 'Hello, world!', got %v", chatEvent.Data()["content"])
	}
}

// F04-TC01a: delta with empty content
func TestNormalizer_DeltaEmptyContent(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_002"

	providerEvent := map[string]any{
		"type":  "delta",
		"delta": map[string]any{},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.MessageDelta {
		t.Errorf("expected MESSAGE_DELTA, got %s", chatEvent.EventType())
	}

	content, ok := chatEvent.Data()["content"].(string)
	if !ok || content != "" {
		t.Errorf("expected empty content, got %v", chatEvent.Data()["content"])
	}
}

// F04-TC02: malformed JSON frame is rejected
func TestNormalizer_MissingEventType(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_003"

	providerEvent := map[string]any{
		"delta": map[string]any{
			"content": "test",
		},
		// Missing "type" field
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if chatEvent != nil {
		t.Error("expected nil chat event for missing type")
	}

	if failure == nil {
		t.Fatal("expected validation failure for missing type")
	}

	if failure.GetCode() != streamrelay.FailureCodeValidationFailed {
		t.Errorf("expected VALIDATION_FAILED, got %s", failure.GetCode())
	}
}

// F04-TC03: unsupported provider event is rejected
func TestNormalizer_UnsupportedEventType(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_004"

	providerEvent := map[string]any{
		"type": "unsupported_event_type",
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if chatEvent != nil {
		t.Error("expected nil chat event for unsupported type")
	}

	if failure == nil {
		t.Fatal("expected validation failure for unsupported type")
	}

	if failure.GetCode() != streamrelay.FailureCodeValidationFailed {
		t.Errorf("expected VALIDATION_FAILED, got %s", failure.GetCode())
	}
}

// F04-TC01b: tool_call normalizes correctly
func TestNormalizer_ToolCall(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_005"

	providerEvent := map[string]any{
		"type": "tool_call",
		"tool_call": map[string]any{
			"name":      "search",
			"arguments": `{"query":"test"}`,
			"id":        "call_123",
		},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.ToolCall {
		t.Errorf("expected TOOL_CALL, got %s", chatEvent.EventType())
	}

	if name, ok := chatEvent.Data()["name"].(string); !ok || name != "search" {
		t.Errorf("expected name 'search', got %v", chatEvent.Data()["name"])
	}
}

// F04-TC01c: tool_call without name fails validation
func TestNormalizer_ToolCallMissingName(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_006"

	providerEvent := map[string]any{
		"type":      "tool_call",
		"tool_call": map[string]any{},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if chatEvent != nil {
		t.Error("expected nil chat event for missing tool name")
	}

	if failure == nil {
		t.Fatal("expected validation failure for missing tool name")
	}
}

// F04-TC01d: tool_result normalizes correctly
func TestNormalizer_ToolResult(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_007"

	providerEvent := map[string]any{
		"type": "tool_result",
		"tool_result": map[string]any{
			"name":    "search",
			"content": "result data",
			"id":      "call_123",
		},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.ToolResult {
		t.Errorf("expected TOOL_RESULT, got %s", chatEvent.EventType())
	}

	if name, ok := chatEvent.Data()["name"].(string); !ok || name != "search" {
		t.Errorf("expected name 'search', got %v", chatEvent.Data()["name"])
	}
}

// F04-TC01e: done event normalizes to STREAM_COMPLETED
func TestNormalizer_Done(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_008"

	providerEvent := map[string]any{
		"type":        "done",
		"stop_reason": "stop",
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.StreamCompleted {
		t.Errorf("expected STREAM_COMPLETED, got %s", chatEvent.EventType())
	}

	if !chatEvent.IsTerminal() {
		t.Error("expected terminal event")
	}
}

// F04-TC01f: error event normalizes to STREAM_FAILED
func TestNormalizer_Error(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_009"

	providerEvent := map[string]any{
		"type":  "error",
		"error": "rate limit exceeded",
		"code":  "rate_limit",
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.StreamFailed {
		t.Errorf("expected STREAM_FAILED, got %s", chatEvent.EventType())
	}

	if !chatEvent.IsTerminal() {
		t.Error("expected terminal event")
	}
}

// F04-TC01g: usage event normalizes correctly
func TestNormalizer_Usage(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_010"

	providerEvent := map[string]any{
		"type": "usage",
		"usage": map[string]any{
			"input_tokens":  float64(10),
			"output_tokens": float64(20),
		},
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.Usage {
		t.Errorf("expected USAGE, got %s", chatEvent.EventType())
	}

	if input, ok := chatEvent.Data()["inputTokens"].(int); !ok || input != 10 {
		t.Errorf("expected inputTokens 10, got %v", chatEvent.Data()["inputTokens"])
	}

	if output, ok := chatEvent.Data()["outputTokens"].(int); !ok || output != 20 {
		t.Errorf("expected outputTokens 20, got %v", chatEvent.Data()["outputTokens"])
	}
}

// F04-TC01h: warning event normalizes correctly
func TestNormalizer_Warning(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()
	streamId := "stream_test_011"

	providerEvent := map[string]any{
		"type":    "warning",
		"message": "deprecated feature used",
	}

	chatEvent, failure := normalizer.Normalize(ctx, streamId, 1, providerEvent)

	if failure != nil {
		t.Fatalf("expected no failure, got: %v", failure)
	}

	if chatEvent.EventType() != streamrelay.Warning {
		t.Errorf("expected WARNING, got %s", chatEvent.EventType())
	}

	if msg, ok := chatEvent.Data()["message"].(string); !ok || msg != "deprecated feature used" {
		t.Errorf("expected message 'deprecated feature used', got %v", chatEvent.Data()["message"])
	}
}

// F04-TC02a: invalid sequence number fails ChatEvent creation
func TestNormalizer_InvalidSequence(t *testing.T) {
	ctx := context.Background()
	normalizer := NewEventNormalizer()

	providerEvent := map[string]any{
		"type": "delta",
		"delta": map[string]any{
			"content": "test",
		},
	}

	// Sequence 0 should fail validation
	chatEvent, failure := normalizer.Normalize(ctx, "stream_test", 0, providerEvent)

	if chatEvent != nil {
		t.Error("expected nil chat event for invalid sequence")
	}

	if failure == nil {
		t.Fatal("expected validation failure for invalid sequence")
	}

	if failure.GetCode() != streamrelay.FailureCodeValidationFailed {
		t.Errorf("expected VALIDATION_FAILED, got %s", failure.GetCode())
	}
}

// F04-TC06: MockAIStreamClient end-to-end test
func TestMockAIStreamClient_EndToEnd(t *testing.T) {
	ctx := context.Background()
	client := NewMockAIStreamClient()

	req := &domaingateway.AIRequest{
		StreamID: "test_stream_001",
		Messages: []domaingateway.AIMessage{
			{Role: "user", Content: "Hello"},
		},
		Model: "test-model",
	}

	handle, err := client.SubmitRequest(ctx, req)
	if err != nil {
		t.Fatalf("failed to submit request: %v", err)
	}

	if handle.StreamID() != "test_stream_001" {
		t.Errorf("expected stream ID 'test_stream_001', got %s", handle.StreamID())
	}

	// Queue some events
	deltaEvent := []byte(`{"type":"delta","delta":{"content":"Hello"}}`)
	err = client.QueueEvent("test_stream_001", "delta", deltaEvent)
	if err != nil {
		t.Fatalf("failed to queue event: %v", err)
	}

	// Read the event
	event, err := handle.Next()
	if err != nil {
		t.Fatalf("failed to read event: %v", err)
	}

	if event.Type != "delta" {
		t.Errorf("expected type 'delta', got %s", event.Type)
	}

	if event.Sequence != 1 {
		t.Errorf("expected sequence 1, got %d", event.Sequence)
	}

	// Complete the stream
	client.CompleteStream("test_stream_001")

	// Next should return EOF
	_, err = handle.Next()
	if err == nil {
		t.Error("expected EOF after stream complete")
	}
}

// F04-TC06a: MockAIStreamClient cancellation
func TestMockAIStreamClient_Cancel(t *testing.T) {
	ctx := context.Background()
	client := NewMockAIStreamClient()

	req := &domaingateway.AIRequest{
		StreamID: "test_stream_002",
		Messages: []domaingateway.AIMessage{
			{Role: "user", Content: "Hello"},
		},
		Model: "test-model",
	}

	handle, err := client.SubmitRequest(ctx, req)
	if err != nil {
		t.Fatalf("failed to submit request: %v", err)
	}

	// Cancel the stream
	err = handle.Cancel()
	if err != nil {
		t.Fatalf("failed to cancel: %v", err)
	}

	// Next should return EOF
	_, err = handle.Next()
	if err == nil {
		t.Error("expected EOF after cancellation")
	}
}

// F04-TC06b: MockAIStreamClient failure
func TestMockAIStreamClient_Fail(t *testing.T) {
	ctx := context.Background()
	client := NewMockAIStreamClient()

	req := &domaingateway.AIRequest{
		StreamID: "test_stream_003",
		Messages: []domaingateway.AIMessage{
			{Role: "user", Content: "Hello"},
		},
		Model: "test-model",
	}

	handle, err := client.SubmitRequest(ctx, req)
	if err != nil {
		t.Fatalf("failed to submit request: %v", err)
	}

	// Fail the stream
	client.FailStream("test_stream_003", context.Canceled)

	// Next should return the error
	_, err = handle.Next()
	if err == nil {
		t.Error("expected error after stream failure")
	}
}

// Test SSEParser with valid SSE frame
func TestSSEParser_ValidFrame(t *testing.T) {
	input := "data: {\"type\":\"delta\",\"delta\":{\"content\":\"test\"}}\n\n"
	parser := NewSSEParser(bytes.NewBufferString(input))

	data, err := parser.ParseEvent()
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if string(data) != `{"type":"delta","delta":{"content":"test"}}` {
		t.Errorf("unexpected data: %s", string(data))
	}
}

// Test SSEParser with multi-line data using SSE continuation lines
// SSE spec: lines starting with a space are continuation of the previous field
func TestSSEParser_MultiLineData(t *testing.T) {
	// Use proper SSE continuation: second line starts with space
	input := "data: {\"type\":\"delta\",\n \"delta\":{\"content\":\"test\"}}\n\n"
	parser := NewSSEParser(bytes.NewBufferString(input))

	data, err := parser.ParseEvent()
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	expected := `{"type":"delta","delta":{"content":"test"}}`
	if string(data) != expected {
		t.Errorf("expected %s, got %s", expected, string(data))
	}
}

// Test SSEParser with multiple events
func TestSSEParser_MultipleEvents(t *testing.T) {
	input := "data: {\"type\":\"delta\"}\n\ndata: {\"type\":\"done\"}\n\n"
	parser := NewSSEParser(bytes.NewBufferString(input))

	data, err := parser.ParseEvent()
	if err != nil {
		t.Fatalf("failed to parse first event: %v", err)
	}
	if string(data) != `{"type":"delta"}` {
		t.Errorf("unexpected first data: %s", string(data))
	}

	data, err = parser.ParseEvent()
	if err != nil {
		t.Fatalf("failed to parse second event: %v", err)
	}
	if string(data) != `{"type":"done"}` {
		t.Errorf("unexpected second data: %s", string(data))
	}

	// Third call should return EOF
	_, err = parser.ParseEvent()
	if err == nil {
		t.Error("expected EOF after all events")
	}
}

// Test ProviderEventFromJSON with valid JSON
func TestProviderEventFromJSON_Valid(t *testing.T) {
	data := []byte(`{"type":"delta","delta":{"content":"test"}}`)

	event, err := ProviderEventFromJSON(data)
	if err != nil {
		t.Fatalf("failed to parse: %v", err)
	}

	if event["type"] != "delta" {
		t.Errorf("expected type 'delta', got %v", event["type"])
	}
}

// Test ProviderEventFromJSON with invalid JSON
func TestProviderEventFromJSON_Invalid(t *testing.T) {
	data := []byte(`{invalid json}`)

	_, err := ProviderEventFromJSON(data)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
