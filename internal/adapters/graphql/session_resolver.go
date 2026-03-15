// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"
	"time"

	appconversation "github.com/anthropics/go-sse-example/internal/application/conversation"
	adapterconversation "github.com/anthropics/go-sse-example/internal/adapters/conversation"
)

// CreateChatSessionInput represents the input for creating a chat session.
type CreateChatSessionInput struct {
	Title string
}

// CreateChatSessionPayload represents the response for creating a chat session.
type CreateChatSessionPayload struct {
	Session *ChatSessionDetail
	Cursor  string
}

// ChatSession represents a chat session in GraphQL responses.
type ChatSession struct {
	SessionID  string
	Title      string
	Status     string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	TurnCount  int
	LastTurnAt *time.Time
}

// ChatTurn represents a chat turn in GraphQL responses.
type ChatTurn struct {
	TurnID          string
	UserMessage     string
	Status          string
	CreatedAt       time.Time
	CompletedAt     *time.Time
	StreamID        string
	TerminalOutcome string
}

// ChatSessionDetail represents a detailed chat session with turns.
type ChatSessionDetail struct {
	SessionID string
	Title     string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
	TurnCount int
	Turns     []*ChatTurn
}

// SessionResolver handles session-related GraphQL operations.
type SessionResolver struct {
	createUC *appconversation.CreateSessionUseCase
	listUC   *appconversation.ListSessionsUseCase
	getUC    *appconversation.GetSessionUseCase
}

// NewSessionResolver creates a new SessionResolver.
func NewSessionResolver(
	createUC *appconversation.CreateSessionUseCase,
	listUC *appconversation.ListSessionsUseCase,
	getUC *appconversation.GetSessionUseCase,
) *SessionResolver {
	return &SessionResolver{
		createUC: createUC,
		listUC:   listUC,
		getUC:    getUC,
	}
}

// CreateChatSession creates a new chat session for the authenticated user.
func (r *SessionResolver) CreateChatSession(ctx context.Context, input CreateChatSessionInput) (*CreateChatSessionPayload, error) {
	subject, err := RequireSubject(ctx)
	if err != nil {
		return nil, err
	}

	appInput := appconversation.CreateSessionInput{
		Title: input.Title,
	}

	detail, err := r.createUC.CreateSession(ctx, subject, appInput)
	if err != nil {
		return nil, err
	}

	return &CreateChatSessionPayload{
		Session: mapSessionDetailView(*detail),
		Cursor:  detail.SessionID,
	}, nil
}

// ChatSessionsInput represents the input for listing chat sessions.
type ChatSessionsInput struct {
	After *string
	Limit *int
}

// ChatSessions returns a paginated list of chat sessions for the authenticated user.
func (r *SessionResolver) ChatSessions(ctx context.Context, after *string, limit *int) ([]*ChatSession, string, error) {
	subject, err := RequireSubject(ctx)
	if err != nil {
		return nil, "", err
	}

	afterStr := ""
	if after != nil {
		afterStr = *after
	}

	limitInt := 50
	if limit != nil {
		limitInt = *limit
	}

	input := appconversation.ListSessionsInput{
		After: afterStr,
		Limit: limitInt,
	}

	views, nextCursor, err := r.listUC.ListSessions(ctx, subject, input)
	if err != nil {
		return nil, "", err
	}

	sessions := make([]*ChatSession, len(views))
	for i, v := range views {
		sessions[i] = mapSessionListView(v)
	}

	return sessions, nextCursor, nil
}

// ChatSession returns a single chat session with its turns.
func (r *SessionResolver) ChatSession(ctx context.Context, sessionId string) (*ChatSessionDetail, error) {
	subject, err := RequireSubject(ctx)
	if err != nil {
		return nil, err
	}

	detail, err := r.getUC.GetSession(ctx, subject, sessionId)
	if err != nil {
		return nil, err
	}

	return mapSessionDetailView(*detail), nil
}

// mapSessionDetailView converts an application SessionDetailView to a GraphQL ChatSessionDetail.
func mapSessionDetailView(detail appconversation.SessionDetailView) *ChatSessionDetail {
	turns := make([]*ChatTurn, len(detail.Turns))
	for i, t := range detail.Turns {
		turns[i] = &ChatTurn{
			TurnID:          t.TurnID,
			UserMessage:     t.UserMessage,
			Status:          t.Status,
			CreatedAt:       t.CreatedAt,
			CompletedAt:     t.CompletedAt,
			StreamID:        t.StreamID,
			TerminalOutcome: t.TerminalOutcome,
		}
	}

	return &ChatSessionDetail{
		SessionID: detail.SessionID,
		Title:     detail.Title,
		Status:    detail.Status,
		CreatedAt: detail.CreatedAt,
		UpdatedAt: detail.UpdatedAt,
		TurnCount: detail.TurnCount,
		Turns:     turns,
	}
}

// mapSessionListView converts an application SessionListView to a GraphQL ChatSession.
func mapSessionListView(view appconversation.SessionListView) *ChatSession {
	return &ChatSession{
		SessionID:  view.SessionID,
		Title:      view.Title,
		Status:     view.Status,
		CreatedAt:  view.CreatedAt,
		UpdatedAt:  view.UpdatedAt,
		TurnCount:  view.TurnCount,
		LastTurnAt: view.LastTurnAt,
	}
}

// Helper to use the in-memory repository in tests
// This is imported from the conversation adapter package

// NewInMemoryChatRepository creates a new in-memory chat repository.
func NewInMemoryChatRepository() *adapterconversation.InMemoryChatRepository {
	return adapterconversation.NewInMemoryChatRepository()
}

// NextSessionID generates the next session ID for testing.
func NextSessionID() string {
	return adapterconversation.NextSessionID()
}
