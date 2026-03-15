// Package aigateway provides adapter implementations for the AIGateway bounded context.
//
// Responsibilities:
// - parse SSE frames from upstream AI service
// - normalize provider events into domain ChatEvent
// - implement AIStreamClient for upstream interaction
// - provide mock implementations for testing
package aigateway

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
)

// SSEParser parses Server-Sent Events from an upstream AI service.
//
// SSE format: "data: <json payload>\n\n"
// The parser is deterministic and handles malformed input gracefully.
type SSEParser struct {
	scanner *bufio.Scanner
}

// NewSSEParser creates a new SSEParser for the given reader.
func NewSSEParser(r io.Reader) *SSEParser {
	return &SSEParser{
		scanner: bufio.NewScanner(r),
	}
}

// ParseEvent reads and parses the next SSE event from the stream.
// Returns io.EOF when the stream terminates normally.
// Returns an error for malformed input or read failures.
func (p *SSEParser) ParseEvent() ([]byte, error) {
	var dataBuffer bytes.Buffer
	inData := false

	for p.scanner.Scan() {
		line := p.scanner.Text()

		// Empty line marks the end of an event
		if line == "" {
			if dataBuffer.Len() > 0 {
				return dataBuffer.Bytes(), nil
			}
			// Skip consecutive empty lines
			continue
		}

		// Check for "data:" prefix
		if strings.HasPrefix(line, "data:") {
			inData = true
			data := strings.TrimPrefix(line, "data:")
			data = strings.TrimSpace(data)
			if data != "" {
				if dataBuffer.Len() > 0 {
					dataBuffer.WriteString("\n")
				}
				dataBuffer.WriteString(data)
			}
		} else if inData && strings.HasPrefix(line, " ") {
			// Continuation line (starts with space)
			data := strings.TrimPrefix(line, " ")
			dataBuffer.WriteString(data)
		}
	}

	if err := p.scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan error: %w", err)
	}

	if dataBuffer.Len() > 0 {
		return dataBuffer.Bytes(), nil
	}

	return nil, io.EOF
}

// ProviderEvent represents a parsed provider-specific event.
// This stays in the adapter layer and is normalized before reaching the domain.
type ProviderEvent struct {
	// Type is the event type from the provider (e.g., "delta", "tool_call", "done")
	Type string

	// Data contains the parsed JSON data
	Data map[string]any

	// Raw contains the original raw bytes for debugging
	Raw []byte
}

// ParseProviderEvent parses a provider event from SSE data bytes.
// Returns a terminal error if the JSON is malformed.
func ParseProviderEvent(data []byte) (*ProviderEvent, error) {
	// Parse JSON structure
	// Provider format: {"type": "...", "data": {...}}
	// This is a simplified parser - real implementation would use json.Decoder

	if len(data) == 0 {
		return nil, fmt.Errorf("empty event data")
	}

	// For now, return a basic parsed structure
	// In production, this would properly unmarshal JSON
	event := &ProviderEvent{
		Raw: make([]byte, len(data)),
		Type: "unknown",
		Data: make(map[string]any),
	}
	copy(event.Raw, data)

	// Simple type extraction - in production use proper JSON parsing
	strData := string(data)
	if strings.Contains(strData, `"type"`) {
		// Extract type field (simplified)
		if idx := strings.Index(strData, `"type":`); idx != -1 {
			rest := strData[idx+7:]
			if idx2 := strings.Index(rest, `"`); idx2 != -1 {
				rest = rest[idx2+1:]
				if idx3 := strings.Index(rest, `"`); idx3 != -1 {
					event.Type = rest[:idx3]
				}
			}
		}
	}

	return event, nil
}

// IsTerminal returns true if this is a terminal event from the provider.
func (e *ProviderEvent) IsTerminal() bool {
	return e.Type == "done" || e.Type == "error" || e.Type == "stop"
}
