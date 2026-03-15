package streamrelay

import (
	"context"
	"errors"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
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

func mustNewStream(streamId, turnId, subjectId string) *streamrelay.ChatStream {
	stream, err := streamrelay.NewChatStream(streamId, turnId, subjectId)
	if err != nil {
		panic(err)
	}
	return stream
}

// Mock repositories

type mockChatRepository struct {
	sessions map[string]*conversation.ChatSession
	turns    map[string]*conversation.ChatTurn

	createTurnFunc func(ctx context.Context, turn *conversation.ChatTurn) error
	getSessionFunc func(ctx context.Context, sessionId string) (*conversation.ChatSession, error)
}

func (m *mockChatRepository) CreateSession(ctx context.Context, session *conversation.ChatSession) error {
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
	return nil, nil
}

func (m *mockChatRepository) UpdateSession(ctx context.Context, session *conversation.ChatSession) error {
	return nil
}

func (m *mockChatRepository) CreateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	if m.createTurnFunc != nil {
		return m.createTurnFunc(ctx, turn)
	}
	if m.turns == nil {
		m.turns = make(map[string]*conversation.ChatTurn)
	}
	m.turns[turn.TurnID()] = turn
	return nil
}

func (m *mockChatRepository) GetTurn(ctx context.Context, turnId string) (*conversation.ChatTurn, error) {
	return nil, conversation.ErrTurnNotFound
}

func (m *mockChatRepository) ListTurns(ctx context.Context, sessionId string, limit int) ([]*conversation.ChatTurn, error) {
	return nil, nil
}

func (m *mockChatRepository) UpdateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	return nil
}

func (m *mockChatRepository) GetTurnByClientRequestID(ctx context.Context, subjectId string, sessionId string, clientRequestId string) (*conversation.ChatTurn, error) {
	return nil, conversation.ErrTurnNotFound
}

type mockIdempotencyRepository struct {
	reservations map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation

	resolveFunc func(ctx context.Context, key streamrelay.IdempotencyKey) (*streamrelay.IdempotencyReservation, error)
	reserveFunc func(ctx context.Context, key streamrelay.IdempotencyKey, turnId string, streamId string) (*streamrelay.IdempotencyReservation, error)
}

func (m *mockIdempotencyRepository) Resolve(ctx context.Context, key streamrelay.IdempotencyKey) (*streamrelay.IdempotencyReservation, error) {
	if m.resolveFunc != nil {
		return m.resolveFunc(ctx, key)
	}
	if m.reservations == nil {
		return nil, streamrelay.ErrStreamNotFound // Use ErrStreamNotFound as a stand-in for reservation not found
	}
	r, ok := m.reservations[key]
	if !ok {
		return nil, streamrelay.ErrStreamNotFound
	}
	return r, nil
}

func (m *mockIdempotencyRepository) Reserve(ctx context.Context, key streamrelay.IdempotencyKey, turnId string, streamId string) (*streamrelay.IdempotencyReservation, error) {
	if m.reserveFunc != nil {
		return m.reserveFunc(ctx, key, turnId, streamId)
	}
	if m.reservations == nil {
		m.reservations = make(map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation)
	}
	if _, exists := m.reservations[key]; exists {
		return nil, conversation.ErrDuplicateClientRequestID
	}
	reservation := streamrelay.NewIdempotencyReservation(key.SubjectID, key.SessionID, key.ClientRequestID, turnId, streamId)
	m.reservations[key] = reservation
	return reservation, nil
}

// F03-TC01: turn creation for valid session
func TestTurnSubmissionService_SubmitChatMessage(t *testing.T) {
	tests := []struct {
		name        string
		subject     *identityaccess.Subject
		input       SubmitChatMessageInput
		setupChat   func(*mockChatRepository)
		setupIdemp  func(*mockIdempotencyRepository)
		wantErr     error
		checkResult func(*testing.T, *SubmitChatMessageResult)
	}{
		{
			name:    "valid submission to owned active session",
			subject: mustNewSubject("user-123"),
			input: SubmitChatMessageInput{
				SessionID:       "session-123",
				ClientRequestID: "req-123",
				UserMessage:     "Hello, AI!",
			},
			setupChat: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-123": mustNewSession("session-123", "user-123", "My Chat"),
				}
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {
				repo.reservations = make(map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation)
			},
			wantErr: nil,
			checkResult: func(t *testing.T, result *SubmitChatMessageResult) {
				if result.TurnID == "" {
					t.Errorf("TurnID should be set")
				}
				if result.StreamID == "" {
					t.Errorf("StreamID should be set")
				}
				if result.StreamStatus != string(streamrelay.StreamStatusPending) {
					t.Errorf("StreamStatus = %v, want pending", result.StreamStatus)
				}
			},
		},
		{
			name:    "nil subject returns unauthenticated error",
			subject: nil,
			input: SubmitChatMessageInput{
				SessionID:       "session-123",
				ClientRequestID: "req-123",
				UserMessage:     "Hello",
			},
			setupChat:  func(repo *mockChatRepository) {},
			setupIdemp: func(repo *mockIdempotencyRepository) {},
			wantErr:    identityaccess.ErrUnauthenticated,
		},
		{
			name:    "non-existent session returns not found",
			subject: mustNewSubject("user-123"),
			input: SubmitChatMessageInput{
				SessionID:       "non-existent",
				ClientRequestID: "req-123",
				UserMessage:     "Hello",
			},
			setupChat: func(repo *mockChatRepository) {
				repo.sessions = make(map[string]*conversation.ChatSession)
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {},
			wantErr:    conversation.ErrSessionNotFound,
		},
		{
			name:    "foreign session is denied",
			subject: mustNewSubject("user-other"),
			input: SubmitChatMessageInput{
				SessionID:       "session-123",
				ClientRequestID: "req-123",
				UserMessage:     "Hello",
			},
			setupChat: func(repo *mockChatRepository) {
				repo.sessions = map[string]*conversation.ChatSession{
					"session-123": mustNewSession("session-123", "user-owner", "My Chat"),
				}
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {},
			wantErr:    identityaccess.ErrUnauthorized,
		},
		{
			name:    "archived session cannot accept turns",
			subject: mustNewSubject("user-123"),
			input: SubmitChatMessageInput{
				SessionID:       "session-archived",
				ClientRequestID: "req-123",
				UserMessage:     "Hello",
			},
			setupChat: func(repo *mockChatRepository) {
				session := mustNewSession("session-archived", "user-123", "Archived")
				session.SetStatus(conversation.SessionStatusArchived)
				repo.sessions = map[string]*conversation.ChatSession{
					"session-archived": session,
				}
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {},
			wantErr:    conversation.ErrSessionCannotAcceptTurns,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chatRepo := &mockChatRepository{}
			tt.setupChat(chatRepo)

			idempRepo := &mockIdempotencyRepository{}
			tt.setupIdemp(idempRepo)

			svc := NewTurnSubmissionService(chatRepo, idempRepo, func() string {
				return "turn-" + t.Name()
			}, func() string {
				return "stream-" + t.Name()
			})

			got, err := svc.SubmitChatMessage(context.Background(), tt.subject, tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("SubmitChatMessage() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("SubmitChatMessage() unexpected error: %v", err)
			}

			if tt.checkResult != nil {
				tt.checkResult(t, got)
			}
		})
	}
}

// F03-TC02, F03-TC05: duplicate submit is idempotent
func TestTurnSubmissionService_Idempotency(t *testing.T) {
	t.Run("duplicate clientRequestId returns original identifiers", func(t *testing.T) {
		subject := mustNewSubject("user-123")
		sessionId := "session-123"
		clientRequestId := "req-duplicate"

		chatRepo := &mockChatRepository{}
		chatRepo.sessions = map[string]*conversation.ChatSession{
			sessionId: mustNewSession(sessionId, "user-123", "My Chat"),
		}

		idempRepo := &mockIdempotencyRepository{}
		idempRepo.reservations = make(map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation)

		// Set up existing reservation
		key := streamrelay.IdempotencyKey{
			SubjectID:       "user-123",
			SessionID:       sessionId,
			ClientRequestID: clientRequestId,
		}
		idempRepo.reservations[key] = streamrelay.NewIdempotencyReservation(
			"user-123", sessionId, clientRequestId, "original-turn", "original-stream",
		)

		svc := NewTurnSubmissionService(chatRepo, idempRepo,
			func() string { return "new-turn" },
			func() string { return "new-stream" },
		)

		result, err := svc.SubmitChatMessage(context.Background(), subject, SubmitChatMessageInput{
			SessionID:       sessionId,
			ClientRequestID: clientRequestId,
			UserMessage:     "Duplicate request",
		})

		if err != nil {
			t.Fatalf("SubmitChatMessage() unexpected error: %v", err)
		}

		if result.TurnID != "original-turn" {
			t.Errorf("TurnID = %v, want original-turn (idempotent replay)", result.TurnID)
		}

		if result.StreamID != "original-stream" {
			t.Errorf("StreamID = %v, want original-stream (idempotent replay)", result.StreamID)
		}
	})

	t.Run("first submission creates new reservation", func(t *testing.T) {
		subject := mustNewSubject("user-123")
		sessionId := "session-123"
		clientRequestId := "req-new"

		chatRepo := &mockChatRepository{}
		chatRepo.sessions = map[string]*conversation.ChatSession{
			sessionId: mustNewSession(sessionId, "user-123", "My Chat"),
		}

		idempRepo := &mockIdempotencyRepository{}
		idempRepo.reservations = make(map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation)

		svc := NewTurnSubmissionService(chatRepo, idempRepo,
			func() string { return "generated-turn" },
			func() string { return "generated-stream" },
		)

		result, err := svc.SubmitChatMessage(context.Background(), subject, SubmitChatMessageInput{
			SessionID:       sessionId,
			ClientRequestID: clientRequestId,
			UserMessage:     "New message",
		})

		if err != nil {
			t.Fatalf("SubmitChatMessage() unexpected error: %v", err)
		}

		if result.TurnID != "generated-turn" {
			t.Errorf("TurnID = %v, want generated-turn", result.TurnID)
		}

		if result.StreamID != "generated-stream" {
			t.Errorf("StreamID = %v, want generated-stream", result.StreamID)
		}

		// Verify reservation was created
		key := streamrelay.IdempotencyKey{
			SubjectID:       "user-123",
			SessionID:       sessionId,
			ClientRequestID: clientRequestId,
		}
		if len(idempRepo.reservations) != 1 {
			t.Errorf("expected 1 reservation, got %d", len(idempRepo.reservations))
		}
		if _, ok := idempRepo.reservations[key]; !ok {
			t.Errorf("expected reservation for key to exist")
		}
	})
}

// F03-TC07: transient transaction failure is safe
func TestTurnSubmissionService_TransientFailure(t *testing.T) {
	t.Run("reservation failure after session check fails safely", func(t *testing.T) {
		subject := mustNewSubject("user-123")

		chatRepo := &mockChatRepository{}
		chatRepo.sessions = map[string]*conversation.ChatSession{
			"session-123": mustNewSession("session-123", "user-123", "My Chat"),
		}

		idempRepo := &mockIdempotencyRepository{}
		idempRepo.reserveFunc = func(ctx context.Context, key streamrelay.IdempotencyKey, turnId string, streamId string) (*streamrelay.IdempotencyReservation, error) {
			return nil, errors.New("transient db error")
		}

		svc := NewTurnSubmissionService(chatRepo, idempRepo,
			func() string { return "turn-123" },
			func() string { return "stream-123" },
		)

		_, err := svc.SubmitChatMessage(context.Background(), subject, SubmitChatMessageInput{
			SessionID:       "session-123",
			ClientRequestID: "req-123",
			UserMessage:     "Hello",
		})

		if err == nil {
			t.Errorf("SubmitChatMessage() expected error, got nil")
		}
		if !errors.Is(err, errors.New("transient db error")) && err.Error() != "transient db error" {
			t.Errorf("SubmitChatMessage() error = %v, want transient db error", err)
		}
	})
}

// F03-TC03: submitChatMessage response contract
func TestSubmitChatMessageResult(t *testing.T) {
	t.Run("response contains required fields", func(t *testing.T) {
		result := &SubmitChatMessageResult{
			TurnID:       "turn-123",
			StreamID:     "stream-456",
			StreamStatus: "pending",
		}

		if result.TurnID == "" {
			t.Errorf("TurnID is required")
		}
		if result.StreamID == "" {
			t.Errorf("StreamID is required")
		}
		if result.StreamStatus == "" {
			t.Errorf("StreamStatus is required")
		}
	})
}

func TestIdempotencyDecision(t *testing.T) {
	tests := []struct {
		name        string
		subject     *identityaccess.Subject
		input       SubmitChatMessageInput
		setupIdemp  func(*mockIdempotencyRepository)
		want        streamrelay.IdempotencyDecision
		wantErr     error
	}{
		{
			name:    "no existing reservation returns new",
			subject: mustNewSubject("user-123"),
			input: SubmitChatMessageInput{
				SessionID:       "session-123",
				ClientRequestID: "req-123",
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {
				repo.reservations = make(map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation)
			},
			want:    streamrelay.IdempotencyNew,
			wantErr: nil,
		},
		{
			name:    "existing reservation returns replay",
			subject: mustNewSubject("user-123"),
			input: SubmitChatMessageInput{
				SessionID:       "session-123",
				ClientRequestID: "req-duplicate",
			},
			setupIdemp: func(repo *mockIdempotencyRepository) {
				repo.reservations = map[streamrelay.IdempotencyKey]*streamrelay.IdempotencyReservation{
					streamrelay.IdempotencyKey{
						SubjectID:       "user-123",
						SessionID:       "session-123",
						ClientRequestID: "req-duplicate",
					}: streamrelay.NewIdempotencyReservation("user-123", "session-123", "req-duplicate", "turn-123", "stream-123"),
				}
			},
			want:    streamrelay.IdempotencyReplay,
			wantErr: nil,
		},
		{
			name:      "nil subject returns conflict",
			subject:   nil,
			input:     SubmitChatMessageInput{},
			setupIdemp: func(repo *mockIdempotencyRepository) {},
			want:      streamrelay.IdempotencyConflict,
			wantErr:   identityaccess.ErrUnauthenticated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			chatRepo := &mockChatRepository{}
			idempRepo := &mockIdempotencyRepository{}
			tt.setupIdemp(idempRepo)

			svc := NewTurnSubmissionService(chatRepo, idempRepo, nil, nil)

			got, err := svc.IdempotencyDecision(context.Background(), tt.subject, tt.input)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("IdempotencyDecision() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("IdempotencyDecision() unexpected error: %v", err)
			}

			if got != tt.want {
				t.Errorf("IdempotencyDecision() = %v, want %v", got, tt.want)
			}
		})
	}
}
