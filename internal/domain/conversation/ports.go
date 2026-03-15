package conversation

import (
	"context"
	"time"
)

// ChatRepository is the port for session and turn persistence.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., Postgres repository).
type ChatRepository interface {
	// CreateSession saves a new chat session.
	CreateSession(ctx context.Context, session *ChatSession) error

	// GetSession retrieves a session by ID.
	GetSession(ctx context.Context, sessionId string) (*ChatSession, error)

	// ListSessions retrieves sessions for a subject with pagination.
	// The after parameter is a cursor for pagination (session ID or timestamp).
	// Returns sessions ordered by createdAt descending.
	ListSessions(ctx context.Context, subjectId string, after string, limit int) ([]*ChatSession, error)

	// UpdateSession modifies an existing session.
	UpdateSession(ctx context.Context, session *ChatSession) error

	// CreateTurn saves a new chat turn.
	CreateTurn(ctx context.Context, turn *ChatTurn) error

	// GetTurn retrieves a turn by ID.
	GetTurn(ctx context.Context, turnId string) (*ChatTurn, error)

	// ListTurns retrieves turns for a session.
	ListTurns(ctx context.Context, sessionId string, limit int) ([]*ChatTurn, error)

	// UpdateTurn modifies an existing turn.
	UpdateTurn(ctx context.Context, turn *ChatTurn) error

	// GetTurnByClientRequestID finds a turn by its client request ID within a session.
	// Used for idempotency checks.
	GetTurnByClientRequestID(ctx context.Context, subjectId string, sessionId string, clientRequestId string) (*ChatTurn, error)
}

// SessionSummary is a read model for session list items.
type SessionSummary struct {
	SessionID   string
	Title       string
	Status      SessionStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	TurnCount   int
	LastTurnAt  *time.Time
}

// TurnSummary is a read model for turn items in session detail.
type TurnSummary struct {
	TurnID          string
	UserMessage     string
	Status          TurnStatus
	CreatedAt       time.Time
	CompletedAt     *time.Time
	StreamID        string
	IsTerminal      bool
	TerminalOutcome string // empty if not terminal, or "completed", "failed", "cancelled"
}
