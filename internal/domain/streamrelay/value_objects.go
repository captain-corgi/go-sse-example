package streamrelay

import "time"

// StreamStatus represents the lifecycle state of a ChatStream.
type StreamStatus string

const (
	// StreamStatusPending is the initial state when a stream is created.
	StreamStatusPending StreamStatus = "pending"
	// StreamStatusActive means the stream is actively receiving events.
	StreamStatusActive StreamStatus = "active"
	// StreamStatusCompleted means the stream completed successfully.
	StreamStatusCompleted StreamStatus = "completed"
	// StreamStatusFailed means the stream failed with a terminal error.
	StreamStatusFailed StreamStatus = "failed"
	// StreamStatusCancelled means the stream was cancelled by the user.
	StreamStatusCancelled StreamStatus = "cancelled"
)

// IsValid returns true if the status is a known valid status.
func (s StreamStatus) IsValid() bool {
	switch s {
	case StreamStatusPending, StreamStatusActive, StreamStatusCompleted, StreamStatusFailed, StreamStatusCancelled:
		return true
	default:
		return false
	}
}

// String returns the string representation of the status.
func (s StreamStatus) String() string {
	return string(s)
}

// IsTerminal returns true if this status is a terminal state (no further transitions).
func (s StreamStatus) IsTerminal() bool {
	return s == StreamStatusCompleted || s == StreamStatusFailed || s == StreamStatusCancelled
}

// IsActive returns true if the stream is actively streaming.
func (s StreamStatus) IsActive() bool {
	return s == StreamStatusActive
}

// ChatEventType represents the type of a normalized chat event.
type ChatEventType string

const (
	// StreamStarted is the first event in a stream.
	StreamStarted ChatEventType = "STREAM_STARTED"
	// MessageDelta indicates a partial message content update.
	MessageDelta ChatEventType = "MESSAGE_DELTA"
	// ToolCall indicates a tool call invocation.
	ToolCall ChatEventType = "TOOL_CALL"
	// ToolResult indicates a tool execution result.
	ToolResult ChatEventType = "TOOL_RESULT"
	// Warning indicates a non-fatal warning.
	Warning ChatEventType = "WARNING"
	// Usage indicates token usage information.
	Usage ChatEventType = "USAGE"
	// StreamCompleted indicates successful stream termination.
	StreamCompleted ChatEventType = "STREAM_COMPLETED"
	// StreamFailed indicates stream termination with failure.
	StreamFailed ChatEventType = "STREAM_FAILED"
	// StreamCancelled indicates stream was cancelled.
	StreamCancelled ChatEventType = "STREAM_CANCELLED"
)

// IsValid returns true if the event type is a known valid type.
func (e ChatEventType) IsValid() bool {
	switch e {
	case StreamStarted, MessageDelta, ToolCall, ToolResult, Warning, Usage,
		StreamCompleted, StreamFailed, StreamCancelled:
		return true
	default:
		return false
	}
}

// IsTerminal returns true if this event type is a terminal event.
func (e ChatEventType) IsTerminal() bool {
	return e == StreamCompleted || e == StreamFailed || e == StreamCancelled
}

// String returns the string representation of the event type.
func (e ChatEventType) String() string {
	return string(e)
}

// ChatEvent is an immutable normalized event envelope for stream relay.
// It represents a single event in the chat stream with strict ordering.
type ChatEvent struct {
	streamId  string
	sequence  int
	eventType ChatEventType
	timestamp time.Time
	data      map[string]any
}

// NewChatEvent creates a new ChatEvent with validation.
// The streamId and eventType must be valid, and sequence must be positive.
func NewChatEvent(streamId string, sequence int, eventType ChatEventType, data map[string]any) (*ChatEvent, error) {
	if streamId == "" {
		return nil, ErrInvalidStreamID
	}
	if sequence <= 0 {
		return nil, ErrInvalidSequence
	}
	if !eventType.IsValid() {
		return nil, ErrInvalidEventType
	}

	return &ChatEvent{
		streamId:  streamId,
		sequence:  sequence,
		eventType: eventType,
		timestamp: time.Now(),
		data:      data,
	}, nil
}

// StreamID returns the stream ID this event belongs to.
func (e *ChatEvent) StreamID() string {
	return e.streamId
}

// Sequence returns the sequence number of this event.
func (e *ChatEvent) Sequence() int {
	return e.sequence
}

// EventType returns the type of this event.
func (e *ChatEvent) EventType() ChatEventType {
	return e.eventType
}

// Timestamp returns when this event was created.
func (e *ChatEvent) Timestamp() time.Time {
	return e.timestamp
}

// Data returns the event data payload.
func (e *ChatEvent) Data() map[string]any {
	return e.data
}

// IsTerminal returns true if this is a terminal event.
func (e *ChatEvent) IsTerminal() bool {
	return e.eventType.IsTerminal()
}

// FailureReason represents a stable, display-safe failure code and message.
type FailureReason struct {
	Code    string
	Message string
}

// Predefined failure codes for stream failures.
const (
	FailureCodeValidationFailed  = "VALIDATION_FAILED"
	FailureCodeUpstreamTimeout   = "UPSTREAM_TIMEOUT"
	FailureCodeUpstreamUnavailable = "UPSTREAM_UNAVAILABLE"
	FailureCodeAuthorizationFailed = "AUTHORIZATION_FAILED"
	FailureCodeInternalError     = "INTERNAL_ERROR"
)

// NewFailureReason creates a new FailureReason with validation.
func NewFailureReason(code, message string) (*FailureReason, error) {
	if code == "" {
		return nil, ErrInvalidFailureCode
	}
	if message == "" {
		return nil, ErrInvalidFailureMessage
	}

	return &FailureReason{
		Code:    code,
		Message: message,
	}, nil
}

// Code returns the failure code.
func (f *FailureReason) GetCode() string {
	return f.Code
}

// Message returns the display-safe failure message.
func (f *FailureReason) GetMessage() string {
	return f.Message
}

// IsDisplaySafe returns true - all FailureReason messages must be display-safe.
func (f *FailureReason) IsDisplaySafe() bool {
	return true
}

// F06: StreamTimeout configuration

// StreamTimeout holds timeout configuration for stream operations.
type StreamTimeout struct {
	connectTimeout time.Duration // Max time to wait for upstream connection
	idleTimeout    time.Duration // Max time without events before timeout
}

// DefaultStreamTimeout returns the default timeout configuration.
// Connect timeout: 30 seconds, Idle timeout: 60 seconds.
func DefaultStreamTimeout() *StreamTimeout {
	return &StreamTimeout{
		connectTimeout: 30 * time.Second,
		idleTimeout:    60 * time.Second,
	}
}

// NewStreamTimeout creates a new StreamTimeout with validation.
// Timeouts must be positive and idleTimeout must be >= connectTimeout.
func NewStreamTimeout(connectTimeout, idleTimeout time.Duration) (*StreamTimeout, error) {
	if connectTimeout <= 0 {
		return nil, ErrInvalidTimeout
	}
	if idleTimeout <= 0 {
		return nil, ErrInvalidTimeout
	}
	if idleTimeout < connectTimeout {
		return nil, ErrInvalidTimeout
	}

	return &StreamTimeout{
		connectTimeout: connectTimeout,
		idleTimeout:    idleTimeout,
	}, nil
}

// ConnectTimeout returns the maximum time to wait for upstream connection.
func (t *StreamTimeout) ConnectTimeout() time.Duration {
	return t.connectTimeout
}

// IdleTimeout returns the maximum time without events before timeout.
func (t *StreamTimeout) IdleTimeout() time.Duration {
	return t.idleTimeout
}

// F06: Cancellation result

// CancellationResult represents the outcome of a cancellation request.
type CancellationResult struct {
	wasCancelled bool
	reason       string
}

// NewCancellationResult creates a new CancellationResult.
func NewCancellationResult(wasCancelled bool, reason string) *CancellationResult {
	return &CancellationResult{
		wasCancelled: wasCancelled,
		reason:       reason,
	}
}

// WasCancelled returns true if the stream was cancelled by this request.
func (r *CancellationResult) WasCancelled() bool {
	return r.wasCancelled
}

// Reason returns the reason for the cancellation or why it wasn't cancelled.
func (r *CancellationResult) Reason() string {
	return r.reason
}
