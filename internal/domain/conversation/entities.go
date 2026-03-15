// Package conversation implements the Conversation bounded context.
//
// Responsibilities:
// - manage chat sessions and user turns
// - enforce ownership and idempotent message submission rules
// - persist durable business state
// - expose query models for session history and turn status
package conversation

import (
	"time"
)

// ChatSession represents a durable conversation container owned by one subject.
// It is the aggregate root for the Conversation context.
type ChatSession struct {
	sessionId   string
	subjectId   string
	title       string
	status      SessionStatus
	createdAt   time.Time
	updatedAt   time.Time
}

// NewChatSession creates a new ChatSession with validation.
// The subjectId must be non-empty. Title may be empty (will be defaulted by adapters).
func NewChatSession(sessionId string, subjectId string, title string) (*ChatSession, error) {
	if sessionId == "" {
		return nil, ErrInvalidSessionID
	}
	if subjectId == "" {
		return nil, ErrInvalidSubjectID
	}

	now := time.Now()
	return &ChatSession{
		sessionId: sessionId,
		subjectId: subjectId,
		title:     title,
		status:    SessionStatusActive,
		createdAt: now,
		updatedAt: now,
	}, nil
}

// SessionID returns the unique identifier for this session.
func (s *ChatSession) SessionID() string {
	return s.sessionId
}

// SubjectID returns the owner of this session.
func (s *ChatSession) SubjectID() string {
	return s.subjectId
}

// Title returns the session title.
func (s *ChatSession) Title() string {
	return s.title
}

// Status returns the current session status.
func (s *ChatSession) Status() SessionStatus {
	return s.status
}

// CreatedAt returns when the session was created.
func (s *ChatSession) CreatedAt() time.Time {
	return s.createdAt
}

// UpdatedAt returns when the session was last updated.
func (s *ChatSession) UpdatedAt() time.Time {
	return s.updatedAt
}

// SetTitle updates the session title.
func (s *ChatSession) SetTitle(title string) {
	s.title = title
	s.updatedAt = time.Now()
}

// SetStatus updates the session status.
func (s *ChatSession) SetStatus(status SessionStatus) {
	s.status = status
	s.updatedAt = time.Now()
}

// IsOwnedBy returns true if the session belongs to the given subject.
func (s *ChatSession) IsOwnedBy(subjectId string) bool {
	return s.subjectId == subjectId
}

// CanAcceptTurns returns true if the session can accept new turns.
// Archived or deleted sessions cannot accept new turns.
func (s *ChatSession) CanAcceptTurns() bool {
	return s.status == SessionStatusActive
}

// ChatTurn represents a single user prompt and the resulting assistant lifecycle.
// It is an entity within the ChatSession aggregate.
type ChatTurn struct {
	turnId               string
	sessionId            string
	clientRequestId      string
	userMessage          string
	status               TurnStatus
	streamId             string
	createdAt            time.Time
	completedAt          *time.Time
	terminalFailureCode  string
}

// NewChatTurn creates a new ChatTurn with validation.
// The turnId, sessionId, and clientRequestId must be non-empty.
func NewChatTurn(turnId string, sessionId string, clientRequestId string, userMessage string) (*ChatTurn, error) {
	if turnId == "" {
		return nil, ErrInvalidTurnID
	}
	if sessionId == "" {
		return nil, ErrInvalidSessionID
	}
	if clientRequestId == "" {
		return nil, ErrInvalidClientRequestID
	}

	return &ChatTurn{
		turnId:          turnId,
		sessionId:       sessionId,
		clientRequestId: clientRequestId,
		userMessage:     userMessage,
		status:          TurnStatusPending,
		createdAt:       time.Now(),
	}, nil
}

// TurnID returns the unique identifier for this turn.
func (t *ChatTurn) TurnID() string {
	return t.turnId
}

// SessionID returns the session this turn belongs to.
func (t *ChatTurn) SessionID() string {
	return t.sessionId
}

// ClientRequestID returns the client's idempotency key for this turn.
func (t *ChatTurn) ClientRequestID() string {
	return t.clientRequestId
}

// UserMessage returns the user's message content.
func (t *ChatTurn) UserMessage() string {
	return t.userMessage
}

// Status returns the current turn status.
func (t *ChatTurn) Status() TurnStatus {
	return t.status
}

// StreamID returns the associated stream ID if set.
func (t *ChatTurn) StreamID() string {
	return t.streamId
}

// CreatedAt returns when the turn was created.
func (t *ChatTurn) CreatedAt() time.Time {
	return t.createdAt
}

// CompletedAt returns when the turn completed, if set.
func (t *ChatTurn) CompletedAt() *time.Time {
	return t.completedAt
}

// TerminalFailureCode returns the failure code if the turn failed.
func (t *ChatTurn) TerminalFailureCode() string {
	return t.terminalFailureCode
}

// SetStreamID associates a stream ID with this turn.
func (t *ChatTurn) SetStreamID(streamId string) error {
	if t.streamId != "" {
		return ErrStreamAlreadySet
	}
	t.streamId = streamId
	return nil
}

// SetStatus updates the turn status.
func (t *ChatTurn) SetStatus(status TurnStatus) {
	t.status = status
	if status.IsTerminal() {
		now := time.Now()
		t.completedAt = &now
	}
}

// SetTerminalFailure records a terminal failure code and marks the turn as failed.
func (t *ChatTurn) SetTerminalFailure(failureCode string) {
	t.terminalFailureCode = failureCode
	t.status = TurnStatusFailed
	now := time.Now()
	t.completedAt = &now
}

// IsOwnedBy returns true if the turn belongs to a session owned by the given subject.
// This is a convenience method for authorization checks.
func (t *ChatTurn) IsOwnedBy(subjectId string, sessionSubjectId string) bool {
	return sessionSubjectId == subjectId
}
