// Package streamrelay implements the StreamRelay bounded context.
//
// Responsibilities:
// - create and manage ChatStream
// - coordinate cancellation and timeout behavior
// - own the realtime lifecycle of a turn response
package streamrelay

import (
	"time"
)

// ChatStream represents the realtime lifecycle of a turn response.
// It is the aggregate root for the StreamRelay context.
type ChatStream struct {
	streamId              string
	turnId                string
	subjectId             string
	status                StreamStatus
	lastSequence          int
	startedAt             time.Time
	endedAt               *time.Time
	terminalFailureReason string
	lastEventAt           *time.Time // F06: Track last event time for idle timeout detection
}

// NewChatStream creates a new ChatStream with validation.
// The streamId, turnId, and subjectId must be non-empty.
func NewChatStream(streamId string, turnId string, subjectId string) (*ChatStream, error) {
	if streamId == "" {
		return nil, ErrInvalidStreamID
	}
	if turnId == "" {
		return nil, ErrInvalidTurnID
	}
	if subjectId == "" {
		return nil, ErrInvalidSubjectID
	}

	return &ChatStream{
		streamId:  streamId,
		turnId:    turnId,
		subjectId: subjectId,
		status:    StreamStatusPending,
		lastSequence: 0,
		startedAt: time.Now(),
	}, nil
}

// StreamID returns the unique identifier for this stream.
func (s *ChatStream) StreamID() string {
	return s.streamId
}

// TurnID returns the turn ID this stream belongs to.
func (s *ChatStream) TurnID() string {
	return s.turnId
}

// SubjectID returns the owner of this stream.
func (s *ChatStream) SubjectID() string {
	return s.subjectId
}

// Status returns the current stream status.
func (s *ChatStream) Status() StreamStatus {
	return s.status
}

// LastSequence returns the last sequence number assigned.
func (s *ChatStream) LastSequence() int {
	return s.lastSequence
}

// StartedAt returns when the stream was created.
func (s *ChatStream) StartedAt() time.Time {
	return s.startedAt
}

// EndedAt returns when the stream ended, if set.
func (s *ChatStream) EndedAt() *time.Time {
	return s.endedAt
}

// TerminalFailureReason returns the failure code if the stream failed.
func (s *ChatStream) TerminalFailureReason() string {
	return s.terminalFailureReason
}

// SetStatus updates the stream status.
// If the status is terminal, sets endedAt (only once, on first terminal transition).
func (s *ChatStream) SetStatus(status StreamStatus) {
	s.status = status
	// Only set endedAt if this is a transition to terminal state
	// and endedAt hasn't been set yet (idempotent terminal handling)
	if status.IsTerminal() && s.endedAt == nil {
		now := time.Now()
		s.endedAt = &now
	}
}

// IncrementSequence increments the last sequence number and returns the new value.
// Returns error if the stream is already terminal.
func (s *ChatStream) IncrementSequence() (int, error) {
	if s.status.IsTerminal() {
		return 0, ErrStreamTerminal
	}
	s.lastSequence++
	return s.lastSequence, nil
}

// SetTerminalFailure records a terminal failure code and marks the stream as failed.
func (s *ChatStream) SetTerminalFailure(reason string) {
	s.terminalFailureReason = reason
	s.SetStatus(StreamStatusFailed)
}

// IsOwnedBy returns true if the stream belongs to the given subject.
func (s *ChatStream) IsOwnedBy(subjectId string) bool {
	return s.subjectId == subjectId
}

// IsActive returns true if the stream is in an active (non-terminal) state.
func (s *ChatStream) IsActive() bool {
	return !s.status.IsTerminal()
}

// MarkStarted marks the stream as actively streaming.
func (s *ChatStream) MarkStarted() {
	s.status = StreamStatusActive
}

// MarkCompleted marks the stream as successfully completed.
func (s *ChatStream) MarkCompleted() {
	s.SetStatus(StreamStatusCompleted)
}

// MarkCancelled marks the stream as cancelled.
func (s *ChatStream) MarkCancelled() {
	s.SetStatus(StreamStatusCancelled)
}

// AcceptsEvent returns true if the stream can accept an event of the given type.
// Streams in terminal state cannot accept any events.
// Terminal event types can only be accepted if the stream is not already terminal.
func (s *ChatStream) AcceptsEvent(eventType ChatEventType) bool {
	// Terminal streams cannot accept any events
	if s.status.IsTerminal() {
		return false
	}

	// Non-terminal events are always accepted for active streams
	if !eventType.IsTerminal() {
		return true
	}

	// Terminal events are accepted if stream is not already terminal
	return true
}

// CanReplayAfter returns true if a replay request with the given afterSequence is valid.
// The afterSequence must be non-negative and cannot exceed the last sequence.
func (s *ChatStream) CanReplayAfter(afterSequence int) bool {
	if afterSequence < 0 {
		return false
	}
	// Allow replaying from any point up to and including the last sequence
	// afterSequence=0 means replay from start, afterSequence=lastSequence means only new events
	return afterSequence <= s.lastSequence
}

// HasTerminalEvent returns true if the stream has already received a terminal event.
func (s *ChatStream) HasTerminalEvent() bool {
	return s.status.IsTerminal()
}

// TransitionStatus attempts to transition the stream to a new status.
// Returns error if the transition is invalid.
func (s *ChatStream) TransitionStatus(newStatus StreamStatus) error {
	// If already terminal, cannot transition
	if s.status.IsTerminal() {
		return ErrStreamTerminal
	}

	// Validate transition rules
	switch s.status {
	case StreamStatusPending:
		// Pending can go to any state
		s.SetStatus(newStatus)
	case StreamStatusActive:
		// Active can only go to terminal states
		if !newStatus.IsTerminal() && newStatus != StreamStatusActive {
			return ErrInvalidStatusTransition
		}
		s.SetStatus(newStatus)
	default:
		return ErrInvalidStatusTransition
	}

	return nil
}

// F06: Timeout tracking methods

// LastEventAt returns the timestamp of the last event, if set.
func (s *ChatStream) LastEventAt() *time.Time {
	return s.lastEventAt
}

// RecordEvent updates the last event timestamp to the current time.
// This should be called whenever an event is processed for the stream.
func (s *ChatStream) RecordEvent() {
	now := time.Now()
	s.lastEventAt = &now
}

// IsIdleTimeout returns true if the stream has been idle longer than the given duration.
// A stream is idle if no events have been recorded since lastEventAt.
// Returns false if the stream is terminal or if lastEventAt is not set.
func (s *ChatStream) IsIdleTimeout(idleTimeout time.Duration) bool {
	// Terminal streams are not subject to idle timeout
	if s.status.IsTerminal() {
		return false
	}

	// No events recorded yet - check against startedAt
	if s.lastEventAt == nil {
		return time.Since(s.startedAt) > idleTimeout
	}

	return time.Since(*s.lastEventAt) > idleTimeout
}

// TimeUntilIdleTimeout returns the duration until the stream will idle timeout.
// Returns a negative duration if already timed out, zero if not applicable.
func (s *ChatStream) TimeUntilIdleTimeout(idleTimeout time.Duration) time.Duration {
	// Terminal streams are not subject to idle timeout
	if s.status.IsTerminal() {
		return 0
	}

	var lastActivity time.Time
	if s.lastEventAt != nil {
		lastActivity = *s.lastEventAt
	} else {
		lastActivity = s.startedAt
	}

	elapsed := time.Since(lastActivity)
	return idleTimeout - elapsed
}

// F06: Cancellation idempotency

// CanCancel returns true if the stream can be cancelled.
// A stream can be cancelled if it is not already in a terminal state.
func (s *ChatStream) CanCancel() bool {
	return !s.status.IsTerminal()
}

// TryCancel attempts to cancel the stream.
// Returns true if the stream was cancelled (first call), false if already terminal.
func (s *ChatStream) TryCancel() bool {
	if !s.CanCancel() {
		return false
	}
	s.MarkCancelled()
	return true
}
