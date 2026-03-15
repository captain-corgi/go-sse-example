// Package conversation provides adapter implementations for the Conversation bounded context.
package conversation

import (
	"context"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
)

func TestInMemoryChatRepository_CreateSession(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	session, err := conversation.NewChatSession("session_1", "user_123", "Test Session")
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	err = repo.CreateSession(ctx, session)
	if err != nil {
		t.Fatalf("CreateSession failed: %v", err)
	}

	// Verify session can be retrieved
	retrieved, err := repo.GetSession(ctx, "session_1")
	if err != nil {
		t.Fatalf("GetSession failed: %v", err)
	}
	if retrieved.SessionID() != "session_1" {
		t.Errorf("expected sessionId session_1, got %s", retrieved.SessionID())
	}
	if retrieved.Title() != "Test Session" {
		t.Errorf("expected title 'Test Session', got %s", retrieved.Title())
	}
}

func TestInMemoryChatRepository_GetSession_NotFound(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	_, err := repo.GetSession(ctx, "nonexistent")
	if err != conversation.ErrSessionNotFound {
		t.Errorf("expected ErrSessionNotFound, got %v", err)
	}
}

func TestInMemoryChatRepository_ListSessions(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create test sessions for user_1
	session1, _ := conversation.NewChatSession("session_1", "user_1", "Session 1")
	session2, _ := conversation.NewChatSession("session_2", "user_1", "Session 2")
	session3, _ := conversation.NewChatSession("session_3", "user_1", "Session 3")

	// Create a session for another user
	sessionOther, _ := conversation.NewChatSession("session_4", "user_2", "Other Session")

	repo.CreateSession(ctx, session1)
	repo.CreateSession(ctx, session2)
	repo.CreateSession(ctx, session3)
	repo.CreateSession(ctx, sessionOther)

	// List sessions for user_1
	sessions, err := repo.ListSessions(ctx, "user_1", "", 10)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}

	if len(sessions) != 3 {
		t.Errorf("expected 3 sessions, got %d", len(sessions))
	}
}

func TestInMemoryChatRepository_ListSessions_Pagination(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create 5 sessions
	for i := 1; i <= 5; i++ {
		session, _ := conversation.NewChatSession(
			SessionIDPrefix+string(rune('0'+i)),
			"user_1",
			"Session",
		)
		repo.CreateSession(ctx, session)
	}

	// Get first page with limit 2
	sessions, err := repo.ListSessions(ctx, "user_1", "", 2)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions) != 2 {
		t.Errorf("expected 2 sessions, got %d", len(sessions))
	}

	// Get next page using last session ID as cursor
	nextAfter := sessions[len(sessions)-1].SessionID()
	sessions2, err := repo.ListSessions(ctx, "user_1", nextAfter, 2)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions2) != 2 {
		t.Errorf("expected 2 sessions on second page, got %d", len(sessions2))
	}
}

func TestInMemoryChatRepository_ListSessions_OwnerIsolation(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create sessions for user_1
	session1, _ := conversation.NewChatSession("session_1", "user_1", "User 1 Session")
	repo.CreateSession(ctx, session1)

	// List sessions for user_2 should return empty
	sessions, err := repo.ListSessions(ctx, "user_2", "", 10)
	if err != nil {
		t.Fatalf("ListSessions failed: %v", err)
	}
	if len(sessions) != 0 {
		t.Errorf("expected 0 sessions for user_2, got %d", len(sessions))
	}
}

func TestInMemoryChatRepository_CreateTurn(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create a session first
	session, _ := conversation.NewChatSession("session_1", "user_1", "Test")
	repo.CreateSession(ctx, session)

	// Create a turn
	turn, err := conversation.NewChatTurn("turn_1", "session_1", "client_req_1", "Hello")
	if err != nil {
		t.Fatalf("failed to create turn: %v", err)
	}

	err = repo.CreateTurn(ctx, turn)
	if err != nil {
		t.Fatalf("CreateTurn failed: %v", err)
	}

	// Verify turn can be retrieved
	retrieved, err := repo.GetTurn(ctx, "turn_1")
	if err != nil {
		t.Fatalf("GetTurn failed: %v", err)
	}
	if retrieved.TurnID() != "turn_1" {
		t.Errorf("expected turnId turn_1, got %s", retrieved.TurnID())
	}
	if retrieved.UserMessage() != "Hello" {
		t.Errorf("expected message 'Hello', got %s", retrieved.UserMessage())
	}
}

func TestInMemoryChatRepository_ListTurns(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create a session
	session, _ := conversation.NewChatSession("session_1", "user_1", "Test")
	repo.CreateSession(ctx, session)

	// Create multiple turns
	for i := 1; i <= 3; i++ {
		turn, _ := conversation.NewChatTurn(
			"turn_"+string(rune('0'+i)),
			"session_1",
			"client_req_"+string(rune('0'+i)),
			"Message",
		)
		repo.CreateTurn(ctx, turn)
	}

	// List turns
	turns, err := repo.ListTurns(ctx, "session_1", 10)
	if err != nil {
		t.Fatalf("ListTurns failed: %v", err)
	}
	if len(turns) != 3 {
		t.Errorf("expected 3 turns, got %d", len(turns))
	}
}

func TestInMemoryChatRepository_GetTurnByClientRequestID(t *testing.T) {
	repo := NewInMemoryChatRepository()
	ctx := context.Background()

	// Create a session
	session, _ := conversation.NewChatSession("session_1", "user_1", "Test")
	repo.CreateSession(ctx, session)

	// Create a turn
	turn, _ := conversation.NewChatTurn("turn_1", "session_1", "unique_req_id", "Hello")
	repo.CreateTurn(ctx, turn)

	// Find by client request ID
	retrieved, err := repo.GetTurnByClientRequestID(ctx, "user_1", "session_1", "unique_req_id")
	if err != nil {
		t.Fatalf("GetTurnByClientRequestID failed: %v", err)
	}
	if retrieved.TurnID() != "turn_1" {
		t.Errorf("expected turnId turn_1, got %s", retrieved.TurnID())
	}

	// Try non-existent request ID
	_, err = repo.GetTurnByClientRequestID(ctx, "user_1", "session_1", "nonexistent")
	if err != conversation.ErrTurnNotFound {
		t.Errorf("expected ErrTurnNotFound, got %v", err)
	}
}
