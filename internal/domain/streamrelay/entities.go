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
// If the status is terminal, sets endedAt.
func (s *ChatStream) SetStatus(status StreamStatus) {
	s.status = status
	if status.IsTerminal() {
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
