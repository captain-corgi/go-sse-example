// Package conversation implements use cases for the Conversation bounded context.
//
// Responsibilities:
// - coordinate create/list/get use cases
// - attach ownership checks before repository calls
// - map durable state into read models for list and detail queries
package conversation

import (
	"context"
	"errors"
	"time"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// Default pagination limits
const (
	DefaultListLimit = 50
	MaxListLimit     = 100
)

// SessionDetailView is the read model for session detail queries.
// It includes the session and its recent turn summaries.
type SessionDetailView struct {
	SessionID    string
	Title        string
	Status       string
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Turns        []TurnSummaryView
	TurnCount    int
}

// SessionListView is the read model for session list items.
type SessionListView struct {
	SessionID  string
	Title      string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	TurnCount  int
	LastTurnAt *time.Time
}

// TurnSummaryView is the read model for turn items in session detail.
type TurnSummaryView struct {
	TurnID          string
	UserMessage     string
	Status          string
	CreatedAt       time.Time
	CompletedAt     *time.Time
	StreamID        string
	TerminalOutcome string
}

// CreateSessionInput contains the input parameters for creating a session.
type CreateSessionInput struct {
	Title string
}

// CreateSessionUseCase handles the creation of new chat sessions.
type CreateSessionUseCase struct {
	repo  conversation.ChatRepository
	genID func() string
}

// NewCreateSessionUseCase creates a new CreateSessionUseCase.
func NewCreateSessionUseCase(
	repo conversation.ChatRepository,
	genID func() string,
) *CreateSessionUseCase {
	if genID == nil {
		genID = func() string { panic("genID is required") }
	}
	return &CreateSessionUseCase{
		repo:  repo,
		genID: genID,
	}
}

// CreateSession creates a new chat session for the authenticated subject.
// The subject must be authenticated (not nil).
func (uc *CreateSessionUseCase) CreateSession(ctx context.Context, subject *identityaccess.Subject, input CreateSessionInput) (*SessionDetailView, error) {
	if subject == nil {
		return nil, identityaccess.ErrUnauthenticated
	}

	// Generate session ID
	sessionId := uc.genID()

	// Create the session entity
	session, err := conversation.NewChatSession(sessionId, subject.SubjectID(), input.Title)
	if err != nil {
		return nil, err
	}

	// Persist the session
	if err := uc.repo.CreateSession(ctx, session); err != nil {
		return nil, err
	}

	// Map to read model
	return mapSessionToDetailView(session, nil), nil
}

// ListSessionsUseCase handles listing sessions for an authenticated subject.
type ListSessionsUseCase struct {
	repo conversation.ChatRepository
}

// NewListSessionsUseCase creates a new ListSessionsUseCase.
func NewListSessionsUseCase(
	repo conversation.ChatRepository,
) *ListSessionsUseCase {
	return &ListSessionsUseCase{
		repo: repo,
	}
}

// ListSessionsInput contains pagination parameters for listing sessions.
type ListSessionsInput struct {
	After string // Cursor for pagination (session ID)
	Limit int    // Maximum number of sessions to return
}

// ListSessions returns sessions owned by the authenticated subject.
func (uc *ListSessionsUseCase) ListSessions(ctx context.Context, subject *identityaccess.Subject, input ListSessionsInput) ([]SessionListView, string, error) {
	if subject == nil {
		return nil, "", identityaccess.ErrUnauthenticated
	}

	// Apply default and max limits
	limit := input.Limit
	if limit <= 0 {
		limit = DefaultListLimit
	}
	if limit > MaxListLimit {
		limit = MaxListLimit
	}

	// Fetch sessions from repository
	sessions, err := uc.repo.ListSessions(ctx, subject.SubjectID(), input.After, limit)
	if err != nil {
		return nil, "", err
	}

	// Map to read models
	result := make([]SessionListView, len(sessions))
	for i, s := range sessions {
		result[i] = SessionListView{
			SessionID:  s.SessionID(),
			Title:      s.Title(),
			Status:     s.Status().String(),
			CreatedAt:  s.CreatedAt(),
			UpdatedAt:  s.UpdatedAt(),
			TurnCount:  0, // Will be populated by repository or separate query
			LastTurnAt: nil,
		}
	}

	// Determine next cursor
	var nextCursor string
	if len(sessions) == limit {
		nextCursor = sessions[len(sessions)-1].SessionID()
	}

	return result, nextCursor, nil
}

// GetSessionUseCase handles fetching a single session by ID.
type GetSessionUseCase struct {
	repo conversation.ChatRepository
}

// NewGetSessionUseCase creates a new GetSessionUseCase.
func NewGetSessionUseCase(
	repo conversation.ChatRepository,
) *GetSessionUseCase {
	return &GetSessionUseCase{
		repo: repo,
	}
}

// GetSession returns a session with its recent turns if the subject owns it.
func (uc *GetSessionUseCase) GetSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) (*SessionDetailView, error) {
	if subject == nil {
		return nil, identityaccess.ErrUnauthenticated
	}

	// Fetch the session
	session, err := uc.repo.GetSession(ctx, sessionId)
	if err != nil {
		if errors.Is(err, conversation.ErrSessionNotFound) {
			return nil, conversation.ErrSessionNotFound
		}
		return nil, err
	}

	// Check authorization - session must be owned by the subject
	if !session.IsOwnedBy(subject.SubjectID()) {
		return nil, identityaccess.ErrUnauthorized
	}

	// Fetch recent turns for the session
	turns, err := uc.repo.ListTurns(ctx, sessionId, 10) // Get recent 10 turns
	if err != nil {
		return nil, err
	}

	// Map to read model
	return mapSessionToDetailView(session, turns), nil
}

// mapSessionToDetailView converts a domain session and turns to a read model.
func mapSessionToDetailView(session *conversation.ChatSession, turns []*conversation.ChatTurn) *SessionDetailView {
	view := &SessionDetailView{
		SessionID: session.SessionID(),
		Title:     session.Title(),
		Status:    session.Status().String(),
		CreatedAt: session.CreatedAt(),
		UpdatedAt: session.UpdatedAt(),
		Turns:     make([]TurnSummaryView, 0, len(turns)),
		TurnCount: len(turns), // In production, this would be a separate count query
	}

	for _, t := range turns {
		view.Turns = append(view.Turns, TurnSummaryView{
			TurnID:          t.TurnID(),
			UserMessage:     t.UserMessage(),
			Status:          t.Status().String(),
			CreatedAt:       t.CreatedAt(),
			CompletedAt:     t.CompletedAt(),
			StreamID:        t.StreamID(),
			TerminalOutcome: getTerminalOutcome(t),
		})
	}

	return view
}

// getTerminalOutcome returns the terminal outcome string for a turn.
func getTerminalOutcome(turn *conversation.ChatTurn) string {
	status := turn.Status()
	if !status.IsTerminal() {
		return ""
	}
	switch status {
	case conversation.TurnStatusCompleted:
		return "completed"
	case conversation.TurnStatusFailed:
		return "failed"
	case conversation.TurnStatusCancelled:
		return "cancelled"
	default:
		return ""
	}
}
