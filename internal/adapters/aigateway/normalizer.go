package aigateway

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// EventNormalizer implements streamrelay.EventNormalizer.
// It validates provider events and normalizes them into domain ChatEvent.
type EventNormalizer struct {
	// Supported provider event types
	supportedTypes map[string]bool
}

// NewEventNormalizer creates a new EventNormalizer.
func NewEventNormalizer() *EventNormalizer {
	return &EventNormalizer{
		supportedTypes: map[string]bool{
			"delta":      true, // Message content delta
			"tool_call":  true, // Tool invocation
			"tool_result": true, // Tool execution result
			"done":       true, // Stream completed
			"error":      true, // Stream error
			"usage":      true, // Token usage
			"warning":    true, // Non-fatal warning
		},
	}
}

// Normalize validates a provider event and returns a normalized ChatEvent.
// Implements streamrelay.EventNormalizer.
//
// Normalization rules:
// - "delta" -> MESSAGE_DELTA with content field
// - "tool_call" -> TOOL_CALL with name and arguments
// - "tool_result" -> TOOL_RESULT with name and content
// - "done" -> STREAM_COMPLETED
// - "error" -> STREAM_FAILED with failure reason
// - "usage" -> USAGE with token counts
// - "warning" -> WARNING with message
// - unknown/malformed -> nil, *FailureReason with VALIDATION_FAILED
func (n *EventNormalizer) Normalize(ctx context.Context, streamId string, sequence int, providerEvent map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	// Extract event type
	eventType, ok := providerEvent["type"].(string)
	if !ok || eventType == "" {
		return nil, n.validationFailed("missing or invalid event type")
	}

	// Check if event type is supported
	if !n.supportedTypes[eventType] {
		return nil, n.validationFailed(fmt.Sprintf("unsupported event type: %s", eventType))
	}

	// Normalize based on type
	switch eventType {
	case "delta":
		return n.normalizeDelta(streamId, sequence, providerEvent)
	case "tool_call":
		return n.normalizeToolCall(streamId, sequence, providerEvent)
	case "tool_result":
		return n.normalizeToolResult(streamId, sequence, providerEvent)
	case "done":
		return n.normalizeDone(streamId, sequence, providerEvent)
	case "error":
		return n.normalizeError(streamId, sequence, providerEvent)
	case "usage":
		return n.normalizeUsage(streamId, sequence, providerEvent)
	case "warning":
		return n.normalizeWarning(streamId, sequence, providerEvent)
	default:
		return nil, n.validationFailed(fmt.Sprintf("unhandled event type: %s", eventType))
	}
}

// normalizeDelta normalizes a content delta event.
func (n *EventNormalizer) normalizeDelta(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract delta content
	if delta, ok := event["delta"].(map[string]any); ok {
		if content, ok := delta["content"].(string); ok {
			data["content"] = content
		}
	}

	// If no content found, use empty string
	if _, ok := data["content"]; !ok {
		data["content"] = ""
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.MessageDelta, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create delta event: %v", err))
	}

	return chatEvent, nil
}

// normalizeToolCall normalizes a tool call event.
func (n *EventNormalizer) normalizeToolCall(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract tool call details
	if call, ok := event["tool_call"].(map[string]any); ok {
		if name, ok := call["name"].(string); ok {
			data["name"] = name
		}
		if args, ok := call["arguments"].(string); ok {
			data["arguments"] = args
		}
		if id, ok := call["id"].(string); ok {
			data["id"] = id
		}
	}

	// Validate required fields
	if _, ok := data["name"]; !ok {
		return nil, n.validationFailed("tool_call missing required 'name' field")
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.ToolCall, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create tool_call event: %v", err))
	}

	return chatEvent, nil
}

// normalizeToolResult normalizes a tool result event.
func (n *EventNormalizer) normalizeToolResult(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract tool result details
	if result, ok := event["tool_result"].(map[string]any); ok {
		if name, ok := result["name"].(string); ok {
			data["name"] = name
		}
		if content, ok := result["content"].(string); ok {
			data["content"] = content
		}
		if id, ok := result["id"].(string); ok {
			data["id"] = id
		}
	}

	// Validate required fields
	if _, ok := data["name"]; !ok {
		return nil, n.validationFailed("tool_result missing required 'name' field")
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.ToolResult, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create tool_result event: %v", err))
	}

	return chatEvent, nil
}

// normalizeDone normalizes a stream completion event.
func (n *EventNormalizer) normalizeDone(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract optional completion metadata
	if stopReason, ok := event["stop_reason"].(string); ok {
		data["stopReason"] = stopReason
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.StreamCompleted, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create stream_completed event: %v", err))
	}

	return chatEvent, nil
}

// normalizeError normalizes a stream error event.
func (n *EventNormalizer) normalizeError(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract error details
	if errMsg, ok := event["error"].(string); ok {
		data["reason"] = errMsg
	} else {
		data["reason"] = "Upstream stream error"
	}

	if code, ok := event["code"].(string); ok {
		data["code"] = code
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.StreamFailed, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create stream_failed event: %v", err))
	}

	return chatEvent, nil
}

// normalizeUsage normalizes a token usage event.
func (n *EventNormalizer) normalizeUsage(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract usage details
	if usage, ok := event["usage"].(map[string]any); ok {
		if inputTokens, ok := usage["input_tokens"].(float64); ok {
			data["inputTokens"] = int(inputTokens)
		}
		if outputTokens, ok := usage["output_tokens"].(float64); ok {
			data["outputTokens"] = int(outputTokens)
		}
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.Usage, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create usage event: %v", err))
	}

	return chatEvent, nil
}

// normalizeWarning normalizes a warning event.
func (n *EventNormalizer) normalizeWarning(streamId string, sequence int, event map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	data := make(map[string]any)

	// Extract warning message
	if msg, ok := event["message"].(string); ok {
		data["message"] = msg
	} else {
		data["message"] = "Warning occurred during streaming"
	}

	chatEvent, err := streamrelay.NewChatEvent(streamId, sequence, streamrelay.Warning, data)
	if err != nil {
		return nil, n.validationFailed(fmt.Sprintf("failed to create warning event: %v", err))
	}

	return chatEvent, nil
}

// validationFailed creates a FailureReason for validation failures.
func (n *EventNormalizer) validationFailed(message string) *streamrelay.FailureReason {
	fr, err := streamrelay.NewFailureReason(streamrelay.FailureCodeValidationFailed, message)
	if err != nil {
		// Should not happen with our predefined code and message
		// Create a minimal fallback
		return &streamrelay.FailureReason{
			Code:    streamrelay.FailureCodeValidationFailed,
			Message: message,
		}
	}
	return fr
}

// ProviderEventFromJSON parses a provider event from JSON bytes.
// This helper is used by the SSE client to convert raw frames.
func ProviderEventFromJSON(data []byte) (map[string]any, error) {
	var event map[string]any
	if err := json.Unmarshal(data, &event); err != nil {
		return nil, fmt.Errorf("failed to parse provider event JSON: %w", err)
	}
	return event, nil
}
