package conversation

import (
	"context"
	"errors"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// Test helpers

func mustNewSubject(subjectId string) *identityaccess.Subject {
	subject, err := identityaccess.NewSubject(subjectId, "Test User", []identityaccess.Role{identityaccess.RoleUser})
	if err != nil {
		panic(err)
	}
	return subject
}

func mustNewSession(sessionId, subjectId, title string) *conversation.ChatSession {
	session, err := conversation.NewChatSession(sessionId, subjectId, title)
	if err != nil {
		panic(err)
	}
	return session
}

func mustNewTurn(turnId, sessionId, clientRequestId, userMessage string) *conversation.ChatTurn {
	turn, err := conversation.NewChatTurn(turnId, sessionId, clientRequestId, userMessage)
	if err != nil {
		panic(err)
	}
	return turn
}

// Mock repository

type mockChatRepository struct {
	sessions map[string]*conversation.ChatSession
	turns    map[string][]*conversation.ChatTurn // keyed by sessionID

	createSessionFunc func(ctx context.Context, session *conversation.ChatSession) error
	getSessionFunc    func(ctx context.Context, sessionId string) (*conversation.ChatSession, error)
	listSessionsFunc  func(ctx context.Context, subjectId string, after string, limit int) ([]*conversation.ChatSession, error)
	listTurnsFunc     func(ctx context.Context, sessionId string, limit int) ([]*conversation.ChatTurn, error)
}

func (m *mockChatRepository) CreateSession(ctx context.Context, session *conversation.ChatSession) error {
	if m.createSessionFunc != nil {
		return m.createSessionFunc(ctx, session)
	}
	if m.sessions == nil {
		m.sessions = make(map[string]*conversation.ChatSession)
	}
	m.sessions[session.SessionID()] = session
	return nil
}

func (m *mockChatRepository) GetSession(ctx context.Context, sessionId string) (*conversation.ChatSession, error) {
	if m.getSessionFunc != nil {
		return m.getSessionFunc(ctx, sessionId)
	}
	if m.sessions == nil {
		return nil, conversation.ErrSessionNotFound
	}
	s, ok := m.sessions[sessionId]
	if !ok {
		return nil, conversation.ErrSessionNotFound
	}
	return s, nil
}

func (m *mockChatRepository) ListSessions(ctx context.Context, subjectId string, after string, limit int) ([]*conversation.ChatSession, error) {
	if m.listSessionsFunc != nil {
		return m.listSessionsFunc(ctx, subjectId, after, limit)
	}
	// Simple in-memory implementation for testing
	result := make([]*conversation.ChatSession, 0)
	for _, s := range m.sessions {
		if s.SubjectID() == subjectId {
			if after == "" || s.SessionID() > after {
				result = append(result, s)
				if len(result) >= limit {
					break
				}
			}
		}
	}
	return result, nil
}

func (m *mockChatRepository) UpdateSession(ctx context.Context, session *conversation.ChatSession) error {
	if m.sessions != nil {
		m.sessions[session.SessionID()] = session
	}
	return nil
}

func (m *mockChatRepository) CreateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	if m.turns == nil {
		m.turns = make(map[string][]*conversation.ChatTurn)
	}
	m.turns[turn.SessionID()] = append(m.turns[turn.SessionID()], turn)
	return nil
}

func (m *mockChatRepository) GetTurn(ctx context.Context, turnId string) (*conversation.ChatTurn, error) {
	return nil, conversation.ErrTurnNotFound
}

func (m *mockChatRepository) ListTurns(ctx context.Context, sessionId string, limit int) ([]*conversation.ChatTurn, error) {
	if m.listTurnsFunc != nil {
		return m.listTurnsFunc(ctx, sessionId, limit)
	}
	if m.turns == nil {
		return []*conversation.ChatTurn{}, nil
	}
	turns := m.turns[sessionId]
	if len(turns) > limit {
		turns = turns[:limit]
	}
	return turns, nil
}

func (m *mockChatRepository) UpdateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	return nil
}

func (m *mockChatRepository) GetTurnByClientRequestID(ctx context.Context, subjectId string, sessionId string, clientRequestId string) (*conversation.ChatTurn, error) {
	return nil, conversation.ErrTurnNotFound
}

// F02-TC01: create session invariant check
func TestCreateSessionUseCase_CreateSession(t *testing.T) {
	tests := []struct {
		name        string
		subject     *identityaccess.Subject
		input       CreateSessionInput
		setupRepo   func(*mockChatRepository)
		wantErr     error
		checkResult func(*testing.T, *SessionDetailView)
	}{
		{
			name:    "valid session creation",
			subject: mustNewSubject("user-123"),
			input:   CreateSessionInput{Title: "My Chat"},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = make(map[string]*conversation.ChatSession)
			},
			wantErr: nil,
			checkResult: func(t *testing.T, view *SessionDetailView) {
				if view.Title != "My Chat" {
					t.Errorf("Title = %v, want 'My Chat'", view.Title)
				}
				if view.Status != "active" {
					t.Errorf("Status = %v, want 'active'", view.Status)
				}
				if view.SessionID == "" {
					t.Errorf("SessionID should be set")
				}
			},
		},
		{
			name:    "session with empty title",
			subject: mustNewSubject("user-123"),
			input:   CreateSessionInput{Title: ""},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = make(map[string]*conversation.ChatSession)
			},
			wantErr: nil,
			checkResult: func(t *testing.T, view *SessionDetailView) {
				if view.Title != "" {
					t.Errorf("Title = %v, want empty", view.Title)
				}
			},
		},
		{
			name:      "nil subject returns unauthenticated error",
			subject:   nil,
			input:     CreateSessionInput{Title: "My Chat"},
			setupRepo: func(repo *mockChatRepository) {},
			wantErr:   identityaccess.ErrUnauthenticated,
		},
		{
			name:    "repository error propagates",
			subject: mustNewSubject("user-123"),
			input:   CreateSessionInput{Title: "My Chat"},
			setupRepo: func(repo *mockChatRepository) {
				repo.createSessionFunc = func(ctx context.Context, session *conversation.ChatSession) error {
					return errors.New("database error")
				}
			},
			wantErr: errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockChatRepository{}
			tt.setupRepo(repo)

			uc := NewCreateSessionUseCase(repo, func() string {
				return "generated-session-id"
			})

			got, err := uc.CreateSession(context.Background(), tt.subject, tt.input)

			if tt.wantErr != nil {
				if err == nil {
					t.Errorf("CreateSession() expected error, got nil")
				} else if !errors.Is(err, tt.wantErr) && err.Error() != tt.wantErr.Error() {
					t.Errorf("CreateSession() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("CreateSession() unexpected error: %v", err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

// F02-TC04: list returns only caller sessions
func TestListSessionsUseCase_ListSessions(t *testing.T) {
	subjectA := mustNewSubject("user-a")

	tests := []struct {
		name        string
		subject     *identityaccess.Subject
		input       ListSessionsInput
		setupRepo   func(*mockChatRepository)
		wantCount   int
		wantErr     error
		checkResult func(*testing.T, []SessionListView, string)
	}{
		{
			name:    "lists only owned sessions",
			subject: subjectA,
			input:   ListSessionsInput{Limit: 10},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-1": mustNewSession("session-1", "user-a", "Chat A1"),
					"session-2": mustNewSession("session-2", "user-a", "Chat A2"),
					"session-3": mustNewSession("session-3", "user-b", "Chat B1"), // Foreign
				}
			},
			wantCount: 2,
			wantErr:   nil,
			checkResult: func(t *testing.T, result []SessionListView, next string) {
				if len(result) != 2 {
					t.Errorf("got %d sessions, want 2", len(result))
				}
				// Verify all sessions belong to user-a
				for _, s := range result {
					if s.SessionID == "session-3" {
						t.Errorf("foreign session included in list")
					}
				}
			},
		},
		{
			name:    "nil subject returns unauthenticated error",
			subject: nil,
			input:   ListSessionsInput{Limit: 10},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = make(map[string]*conversation.ChatSession)
			},
			wantCount: 0,
			wantErr:   identityaccess.ErrUnauthenticated,
		},
		{
			name:    "default limit applied when limit is zero",
			subject: subjectA,
			input:   ListSessionsInput{Limit: 0},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-1": mustNewSession("session-1", "user-a", "Chat A1"),
				}
			},
			wantCount: 1,
		},
		{
			name:    "max limit enforced",
			subject: subjectA,
			input:   ListSessionsInput{Limit: 200},
			setupRepo: func(repo *mockChatRepository) {
				// Create many sessions
				repo.sessions = make(map[string]*conversation.ChatSession)
				for i := 1; i <= 150; i++ {
					repo.sessions[string(rune(i))] = mustNewSession(string(rune(i)), "user-a", "Chat")
				}
			},
			wantCount: MaxListLimit, // 100
		},
		{
			name:    "pagination with after cursor",
			subject: subjectA,
			input:   ListSessionsInput{After: "session-5", Limit: 10},
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-1": mustNewSession("session-1", "user-a", "Chat 1"),
					"session-5": mustNewSession("session-5", "user-a", "Chat 5"),
					"session-9": mustNewSession("session-9", "user-a", "Chat 9"),
				}
			},
			wantCount: 1, // Only session-9 comes after session-5
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockChatRepository{}
			tt.setupRepo(repo)

			uc := NewListSessionsUseCase(repo)

			got, next, err := uc.ListSessions(context.Background(), tt.subject, tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("ListSessions() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("ListSessions() unexpected error: %v", err)
			}

			if tt.wantCount > 0 && len(got) != tt.wantCount {
				t.Errorf("ListSessions() got %d sessions, want %d", len(got), tt.wantCount)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, got, next)
			}
		})
	}
}

// F02-TC05: fetch detail returns recent turns and terminal summary
// F02-TC06: foreign session fetch is denied
// F02-TC07: archived session remains readable
func TestGetSessionUseCase_GetSession(t *testing.T) {
	owner := mustNewSubject("user-owner")
	other := mustNewSubject("user-other")

	tests := []struct {
		name        string
		subject     *identityaccess.Subject
		sessionId   string
		setupRepo   func(*mockChatRepository)
		wantErr     error
		checkResult func(*testing.T, *SessionDetailView)
	}{
		{
			name:      "fetch owned session with turns",
			subject:   owner,
			sessionId: "session-123",
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-123": mustNewSession("session-123", "user-owner", "My Chat"),
				}
				repo.turns = map[string][]*conversation.ChatTurn{
					"session-123": {
						mustNewTurn("turn-1", "session-123", "req-1", "Hello"),
						mustNewTurn("turn-2", "session-123", "req-2", "World"),
					},
				}
			},
			wantErr: nil,
			checkResult: func(t *testing.T, view *SessionDetailView) {
				if view.SessionID != "session-123" {
					t.Errorf("SessionID = %v, want session-123", view.SessionID)
				}
				if len(view.Turns) != 2 {
					t.Errorf("got %d turns, want 2", len(view.Turns))
				}
			},
		},
		{
			name:      "foreign session is denied",
			subject:   other,
			sessionId: "session-123",
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-123": mustNewSession("session-123", "user-owner", "My Chat"),
				}
			},
			wantErr: identityaccess.ErrUnauthorized,
		},
		{
			name:      "nil subject returns unauthenticated error",
			subject:   nil,
			sessionId: "session-123",
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-123": mustNewSession("session-123", "user-owner", "My Chat"),
				}
			},
			wantErr: identityaccess.ErrUnauthenticated,
		},
		{
			name:      "non-existent session returns not found",
			subject:   owner,
			sessionId: "non-existent",
			setupRepo: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{}
			},
			wantErr: conversation.ErrSessionNotFound,
		},
		{
			name:      "archived session is readable",
			subject:   owner,
			sessionId: "session-archived",
			setupRepo: func(repo *mockChatRepository) {
				session := mustNewSession("session-archived", "user-owner", "Archived Chat")
				session.SetStatus(conversation.SessionStatusArchived)
				repo.sessions = map[string]*conversation.ChatSession{
					"session-archived": session,
				}
			},
			wantErr: nil,
			checkResult: func(t *testing.T, view *SessionDetailView) {
				if view.Status != "archived" {
					t.Errorf("Status = %v, want 'archived'", view.Status)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &mockChatRepository{}
			tt.setupRepo(repo)

			uc := NewGetSessionUseCase(repo)

			got, err := uc.GetSession(context.Background(), tt.subject, tt.sessionId)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("GetSession() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("GetSession() unexpected error: %v", err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

func TestGetTerminalOutcome(t *testing.T) {
	tests := []struct {
		name string
		turn *conversation.ChatTurn
		want string
	}{
		{
			name: "completed turn",
			turn: func() *conversation.ChatTurn {
				turn := mustNewTurn("turn-1", "session-1", "req-1", "Hello")
				turn.SetStatus(conversation.TurnStatusCompleted)
				return turn
			}(),
			want: "completed",
		},
		{
			name: "failed turn",
			turn: func() *conversation.ChatTurn {
				turn := mustNewTurn("turn-1", "session-1", "req-1", "Hello")
				turn.SetTerminalFailure("UPSTREAM_TIMEOUT")
				return turn
			}(),
			want: "failed",
		},
		{
			name: "cancelled turn",
			turn: func() *conversation.ChatTurn {
				turn := mustNewTurn("turn-1", "session-1", "req-1", "Hello")
				turn.SetStatus(conversation.TurnStatusCancelled)
				return turn
			}(),
			want: "cancelled",
		},
		{
			name: "pending turn (non-terminal)",
			turn: mustNewTurn("turn-1", "session-1", "req-1", "Hello"),
			want: "",
		},
		{
			name: "in progress turn (non-terminal)",
			turn: func() *conversation.ChatTurn {
				turn := mustNewTurn("turn-1", "session-1", "req-1", "Hello")
				turn.SetStatus(conversation.TurnStatusInProgress)
				return turn
			}(),
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getTerminalOutcome(tt.turn); got != tt.want {
				t.Errorf("getTerminalOutcome() = %v, want %v", got, tt.want)
			}
		})
	}
}
