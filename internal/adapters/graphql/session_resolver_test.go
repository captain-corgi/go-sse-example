// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"
	"testing"
	"time"

	appconversation "github.com/anthropics/go-sse-example/internal/application/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

func TestSessionResolver_CreateChatSession(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	resolver := NewSessionResolver(createUC, nil, nil)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	result, err := resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "My Session"})
	if err != nil {
		t.Fatalf("CreateChatSession failed: %v", err)
	}

	if result.Session.SessionID == "" {
		t.Error("expected non-empty sessionId")
	}
	if result.Session.Title != "My Session" {
		t.Errorf("expected title 'My Session', got %s", result.Session.Title)
	}
	if result.Session.Status != "active" {
		t.Errorf("expected status 'active', got %s", result.Session.Status)
	}
}

func TestSessionResolver_CreateChatSession_Unauthenticated(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	resolver := NewSessionResolver(createUC, nil, nil)

	ctx := context.Background()

	_, err := resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "My Session"})
	if err != identityaccess.ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestSessionResolver_ChatSessions(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	listUC := appconversation.NewListSessionsUseCase(repo)
	resolver := NewSessionResolver(createUC, listUC, nil)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create some sessions
	_, _ = resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "Session 1"})
	_, _ = resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "Session 2"})

	// List sessions
	limit := 10
sessions, _, err := resolver.ChatSessions(ctx, nil, &limit)
	if err != nil {
		t.Fatalf("ChatSessions failed: %v", err)
	}

	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}
}

func TestSessionResolver_ChatSessions_Pagination(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	listUC := appconversation.NewListSessionsUseCase(repo)
	resolver := NewSessionResolver(createUC, listUC, nil)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create 3 sessions
	_, _ = resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "Session 1"})
	_, _ = resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "Session 2"})
	_, _ = resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "Session 3"})

	// Get first page with limit 2
	limit1 := 2
	sessions, cursor, err := resolver.ChatSessions(ctx, nil, &limit1)
	if err != nil {
		t.Fatalf("ChatSessions failed: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}
	if cursor == "" {
		t.Error("expected non-empty cursor")
	}

	// Get next page
	limit2 := 2
	sessions2, cursor2, err := resolver.ChatSessions(ctx, &cursor, &limit2)
	if err != nil {
		t.Fatalf("ChatSessions failed: %v", err)
	}
	if len(sessions2) != 1 {
		t.Errorf("expected 1 session on second page, got %d", len(sessions2))
	}
	if cursor2 != "" {
		t.Error("expected empty cursor on last page")
	}
}

func TestSessionResolver_ChatSessions_Unauthenticated(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	listUC := appconversation.NewListSessionsUseCase(repo)
	resolver := NewSessionResolver(createUC, listUC, nil)

	ctx := context.Background()

	limit := 10
	_, _, err := resolver.ChatSessions(ctx, nil, &limit)
	if err != identityaccess.ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestSessionResolver_ChatSession(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	getUC := appconversation.NewGetSessionUseCase(repo)
	resolver := NewSessionResolver(createUC, nil, getUC)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create a session
	created, _ := resolver.CreateChatSession(ctx, CreateChatSessionInput{Title: "My Session"})

	// Get the session
	detail, err := resolver.ChatSession(ctx, created.Session.SessionID)
	if err != nil {
		t.Fatalf("ChatSession failed: %v", err)
	}

	if detail.SessionID != created.Session.SessionID {
		t.Errorf("expected sessionId %s, got %s", created.Session.SessionID, detail.SessionID)
	}
	if detail.Title != "My Session" {
		t.Errorf("expected title 'My Session', got %s", detail.Title)
	}
}

func TestSessionResolver_ChatSession_NotFound(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	getUC := appconversation.NewGetSessionUseCase(repo)
	resolver := NewSessionResolver(createUC, nil, getUC)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	_, err := resolver.ChatSession(ctx, "nonexistent")
	if err != conversation.ErrSessionNotFound {
		t.Errorf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestSessionResolver_ChatSession_Unauthorized(t *testing.T) {
	repo := NewInMemoryChatRepository()
	createUC := appconversation.NewCreateSessionUseCase(repo, NextSessionID)
	getUC := appconversation.NewGetSessionUseCase(repo)
	resolver := NewSessionResolver(createUC, nil, getUC)

	// Create a session as user_1
	subject1, _ := identityaccess.NewSubject("user_1", "User 1", []identityaccess.Role{identityaccess.RoleUser})
	ctx1 := WithSubject(context.Background(), subject1)
	created, _ := resolver.CreateChatSession(ctx1, CreateChatSessionInput{Title: "User 1's Session"})

	// Try to access as user_2
	subject2, _ := identityaccess.NewSubject("user_2", "User 2", []identityaccess.Role{identityaccess.RoleUser})
	ctx2 := WithSubject(context.Background(), subject2)

	_, err := resolver.ChatSession(ctx2, created.Session.SessionID)
	if err != identityaccess.ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestMapSessionDetailView(t *testing.T) {
	detail := appconversation.SessionDetailView{
		SessionID: "sess_123",
		Title:     "Test Session",
		Status:    "active",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		TurnCount: 0,
		Turns:     []appconversation.TurnSummaryView{},
	}

	session := mapSessionDetailView(detail)
	if session.SessionID != "sess_123" {
		t.Errorf("expected sessionId sess_123, got %s", session.SessionID)
	}
	if session.Title != "Test Session" {
		t.Errorf("expected title 'Test Session', got %s", session.Title)
	}
}
