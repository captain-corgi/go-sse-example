package streamrelay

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
