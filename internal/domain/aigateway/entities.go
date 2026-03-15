// Package aigateway implements the AIGateway bounded context.
//
// Responsibilities:
// - translate application requests into upstream REST requests
// - open and close upstream SSE streams
// - parse provider frames into adapter-level provider events
// - keep provider-specific schemas and event quirks out of the domain model
package aigateway

// AIRequest represents a request to the upstream AI service.
// It contains the translated application request ready for submission.
type AIRequest struct {
	// StreamID correlates this request with the ChatStream
	StreamID string

	// Messages is the conversation history to send
	Messages []AIMessage

	// Model specifies the AI model to use
	Model string

	// Temperature controls response randomness (optional)
	Temperature *float64

	// MaxTokens limits the response length (optional)
	MaxTokens *int
}

// AIMessage represents a single message in the conversation.
type AIMessage struct {
	Role    string // "user", "assistant", "system"
	Content string
}

// AIResponseHandle represents an active upstream SSE stream connection.
// It provides methods to read events and cancel the stream.
type AIResponseHandle interface {
	// StreamID returns the associated stream ID.
	StreamID() string

	// Next returns the next normalized event from the stream.
	// Returns io.EOF when the stream terminates normally.
	Next() (*AIStreamEvent, error)

	// Close closes the stream and releases resources.
	Close() error

	// Cancel sends a cancellation request to the upstream service.
	Cancel() error
}

// AIStreamEvent represents a single event from the upstream AI stream.
// This is an adapter-level type that may contain provider-specific data.
type AIStreamEvent struct {
	// Type is the event type (provider-specific, e.g., "delta", "tool_call", "done")
	Type string

	// Data is the raw event data (to be normalized by EventNormalizer)
	Data []byte

	// Sequence is the order this event was received
	Sequence int
}
