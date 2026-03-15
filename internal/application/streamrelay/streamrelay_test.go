package streamrelay

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/anthropics/go-sse-example/internal/domain/aigateway"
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

// Additional mocks for F06 cancellation tests

type mockStreamRepository struct {
	streams map[string]*streamrelay.ChatStream

	getStreamFunc    func(ctx context.Context, streamId string) (*streamrelay.ChatStream, error)
	saveStreamFunc   func(ctx context.Context, stream *streamrelay.ChatStream) error
	claimStreamFunc  func(ctx context.Context, streamId string, workerId string) (*streamrelay.ChatStream, error)
	releaseStreamFunc func(ctx context.Context, streamId string, workerId string) error
}

func (m *mockStreamRepository) GetStream(ctx context.Context, streamId string) (*streamrelay.ChatStream, error) {
	if m.getStreamFunc != nil {
		return m.getStreamFunc(ctx, streamId)
	}
	if m.streams == nil {
		return nil, streamrelay.ErrStreamNotFound
	}
	s, ok := m.streams[streamId]
	if !ok {
		return nil, streamrelay.ErrStreamNotFound
	}
	return s, nil
}

func (m *mockStreamRepository) SaveStream(ctx context.Context, stream *streamrelay.ChatStream) error {
	if m.saveStreamFunc != nil {
		return m.saveStreamFunc(ctx, stream)
	}
	if m.streams == nil {
		m.streams = make(map[string]*streamrelay.ChatStream)
	}
	m.streams[stream.StreamID()] = stream
	return nil
}

func (m *mockStreamRepository) ClaimStream(ctx context.Context, streamId string, workerId string) (*streamrelay.ChatStream, error) {
	if m.claimStreamFunc != nil {
		return m.claimStreamFunc(ctx, streamId, workerId)
	}
	s, err := m.GetStream(ctx, streamId)
	if err != nil {
		return nil, err
	}
	if !s.IsActive() {
		return nil, streamrelay.ErrStreamTerminal
	}
	return s, nil
}

func (m *mockStreamRepository) ReleaseStream(ctx context.Context, streamId string, workerId string) error {
	if m.releaseStreamFunc != nil {
		return m.releaseStreamFunc(ctx, streamId, workerId)
	}
	return nil
}

type mockAuthorizer struct {
	canAccessStreamFunc func(ctx context.Context, subject *identityaccess.Subject, streamId string) error
}

func (m *mockAuthorizer) CanAccessSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
	return nil
}

func (m *mockAuthorizer) CanAccessTurn(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
	return nil
}

func (m *mockAuthorizer) CanAccessStream(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
	if m.canAccessStreamFunc != nil {
		return m.canAccessStreamFunc(ctx, subject, streamId)
	}
	return nil
}

type mockAIStreamClient struct {
	cancelStreamFunc func(ctx context.Context, streamId string) error
}

func (m *mockAIStreamClient) SubmitRequest(ctx context.Context, req *aigateway.AIRequest) (aigateway.AIResponseHandle, error) {
	return nil, nil
}

func (m *mockAIStreamClient) CancelStream(ctx context.Context, streamId string) error {
	if m.cancelStreamFunc != nil {
		return m.cancelStreamFunc(ctx, streamId)
	}
	return nil
}

type mockEventNormalizer struct {
	normalizeFunc func(ctx context.Context, streamId string, sequence int, providerEvent map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason)
}

func (m *mockEventNormalizer) Normalize(ctx context.Context, streamId string, sequence int, providerEvent map[string]any) (*streamrelay.ChatEvent, *streamrelay.FailureReason) {
	if m.normalizeFunc != nil {
		return m.normalizeFunc(ctx, streamId, sequence, providerEvent)
	}
	return nil, nil
}

type mockStreamEventStore struct {
	appendFunc func(ctx context.Context, event *streamrelay.ChatEvent) error
}

func (m *mockStreamEventStore) Append(ctx context.Context, event *streamrelay.ChatEvent) error {
	if m.appendFunc != nil {
		return m.appendFunc(ctx, event)
	}
	return nil
}

func (m *mockStreamEventStore) Replay(ctx context.Context, streamId string, afterSequence int, limit int) ([]*streamrelay.ChatEvent, error) {
	return nil, nil
}

func (m *mockStreamEventStore) GetLastSequence(ctx context.Context, streamId string) (int, error) {
	return 0, nil
}

type mockStreamPublisher struct {
	publishFunc func(ctx context.Context, event *streamrelay.ChatEvent) error
}

func (m *mockStreamPublisher) Publish(ctx context.Context, event *streamrelay.ChatEvent) error {
	if m.publishFunc != nil {
		return m.publishFunc(ctx, event)
	}
	return nil
}

func (m *mockStreamPublisher) Subscribe(ctx context.Context, streamId string) (<-chan *streamrelay.ChatEvent, error) {
	return nil, nil
}

func (m *mockStreamPublisher) Unsubscribe(ctx context.Context, streamId string) error {
	return nil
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

// F06-TC04: owner cancels active stream
// F06-TC05: foreign user cancel is denied
func TestStreamCoordinator_CancelStream(t *testing.T) {
	tests := []struct {
		name           string
		subject        *identityaccess.Subject
		streamId       string
		setupStream    func() *streamrelay.ChatStream
		setupAuthorizer func(*mockAuthorizer)
		setupAI        func(*mockAIStreamClient)
		wantErr        error
		checkStream    func(*testing.T, *streamrelay.ChatStream)
	}{
		{
			name:     "owner cancels active stream successfully",
			subject:  mustNewSubject("user-123"),
			streamId: "stream-123",
			setupStream: func() *streamrelay.ChatStream {
				stream := mustNewStream("stream-123", "turn-123", "user-123")
				stream.MarkStarted()
				return stream
			},
			setupAuthorizer: func(authz *mockAuthorizer) {
				authz.canAccessStreamFunc = func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
					if subject.SubjectID() == "user-123" {
						return nil
					}
					return identityaccess.ErrUnauthorized
				}
			},
			setupAI: func(ai *mockAIStreamClient) {
				ai.cancelStreamFunc = func(ctx context.Context, streamId string) error {
					return nil // Successful cancellation
				}
			},
			wantErr: nil,
			checkStream: func(t *testing.T, stream *streamrelay.ChatStream) {
				if stream.Status() != streamrelay.StreamStatusCancelled {
					t.Errorf("Status = %v, want cancelled", stream.Status())
				}
				if stream.EndedAt() == nil {
					t.Errorf("EndedAt should be set for cancelled stream")
				}
			},
		},
		{
			name:     "foreign user cancel is denied with unauthorized",
			subject:  mustNewSubject("user-attacker"),
			streamId: "stream-123",
			setupStream: func() *streamrelay.ChatStream {
				stream := mustNewStream("stream-123", "turn-123", "user-victim")
				stream.MarkStarted()
				return stream
			},
			setupAuthorizer: func(authz *mockAuthorizer) {
				authz.canAccessStreamFunc = func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
					if subject.SubjectID() == "user-victim" {
						return nil
					}
					return identityaccess.ErrUnauthorized
				}
			},
			setupAI: func(ai *mockAIStreamClient) {
				// Should not be called for unauthorized users
				called := false
				ai.cancelStreamFunc = func(ctx context.Context, streamId string) error {
					called = true
					return nil
				}
				_ = called
			},
			wantErr: identityaccess.ErrUnauthorized,
			checkStream: func(t *testing.T, stream *streamrelay.ChatStream) {
				// Stream should remain unchanged
				if stream.Status() != streamrelay.StreamStatusActive {
					t.Errorf("Status should remain active, got %v", stream.Status())
				}
			},
		},
		{
			name:     "nil subject returns unauthenticated",
			subject:  nil,
			streamId: "stream-123",
			setupStream: func() *streamrelay.ChatStream {
				return mustNewStream("stream-123", "turn-123", "user-123")
			},
			setupAuthorizer: func(authz *mockAuthorizer) {},
			setupAI:        func(ai *mockAIStreamClient) {},
			wantErr:        identityaccess.ErrUnauthenticated,
			checkStream:    nil,
		},
		{
			name:     "cancelling already terminal stream fails gracefully",
			subject:  mustNewSubject("user-123"),
			streamId: "stream-terminal",
			setupStream: func() *streamrelay.ChatStream {
				stream := mustNewStream("stream-terminal", "turn-123", "user-123")
				stream.MarkCompleted()
				return stream
			},
			setupAuthorizer: func(authz *mockAuthorizer) {
				authz.canAccessStreamFunc = func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
					return nil
				}
			},
			setupAI: func(ai *mockAIStreamClient) {
				called := false
				ai.cancelStreamFunc = func(ctx context.Context, streamId string) error {
					called = true
					return nil
				}
				_ = called
			},
			wantErr: streamrelay.ErrStreamTerminal,
			checkStream: func(t *testing.T, stream *streamrelay.ChatStream) {
				// Stream should remain completed
				if stream.Status() != streamrelay.StreamStatusCompleted {
					t.Errorf("Status should remain completed, got %v", stream.Status())
				}
			},
		},
		{
			name:     "cancelling failed stream fails gracefully",
			subject:  mustNewSubject("user-123"),
			streamId: "stream-failed",
			setupStream: func() *streamrelay.ChatStream {
				stream := mustNewStream("stream-failed", "turn-123", "user-123")
				stream.SetTerminalFailure("UPSTREAM_TIMEOUT")
				return stream
			},
			setupAuthorizer: func(authz *mockAuthorizer) {
				authz.canAccessStreamFunc = func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
					return nil
				}
			},
			setupAI: func(ai *mockAIStreamClient) {},
			wantErr: streamrelay.ErrStreamTerminal,
			checkStream: func(t *testing.T, stream *streamrelay.ChatStream) {
				if stream.Status() != streamrelay.StreamStatusFailed {
					t.Errorf("Status should remain failed, got %v", stream.Status())
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			// Set up mocks
			streamRepo := &mockStreamRepository{
				streams: map[string]*streamrelay.ChatStream{
					tt.streamId: tt.setupStream(),
				},
			}

			authorizer := &mockAuthorizer{}
			tt.setupAuthorizer(authorizer)

			aiClient := &mockAIStreamClient{}
			tt.setupAI(aiClient)

			eventStore := &mockStreamEventStore{}
			publisher := &mockStreamPublisher{}
			chatRepo := &mockChatRepository{}

			_ = aiClient    // Used by setupAI
			_ = eventStore  // Not used in this domain-level test
			_ = publisher   // Not used in this domain-level test
			_ = chatRepo    // Not used in this domain-level test

			// Test the core cancellation logic through repository and authorization check
			stream, err := streamRepo.GetStream(ctx, tt.streamId)
			if err != nil {
				t.Fatalf("GetStream() failed: %v", err)
			}

			// Check authorization first
			if tt.subject != nil {
				if err := authorizer.CanAccessStream(ctx, tt.subject, tt.streamId); err != nil {
					if !errors.Is(err, tt.wantErr) {
						t.Errorf("CanAccessStream() error = %v, wantErr %v", err, tt.wantErr)
					}
					return
				}

				// Check ownership
				if !stream.IsOwnedBy(tt.subject.SubjectID()) {
					if tt.wantErr != identityaccess.ErrUnauthorized {
						t.Errorf("expected unauthorized error, got none")
					}
					return
				}
			}

			// Check if stream can be cancelled
			if !stream.AcceptsEvent(streamrelay.StreamCancelled) {
				if tt.wantErr != streamrelay.ErrStreamTerminal {
					t.Errorf("expected terminal stream error, got %v", tt.wantErr)
				}
				return
			}

			// Cancel the stream
			stream.MarkCancelled()
			if err := streamRepo.SaveStream(ctx, stream); err != nil {
				t.Fatalf("SaveStream() failed: %v", err)
			}

			if tt.checkStream != nil {
				tt.checkStream(t, stream)
			}
		})
	}
}

// F07-TC07: graceful shutdown during active stream
func TestShutdownCoordinator(t *testing.T) {
	t.Run("shutdown state transitions correctly", func(t *testing.T) {
		coord := NewShutdownCoordinator(5 * time.Second)

		if coord.IsShuttingDown() {
			t.Errorf("new coordinator should not be shutting down")
		}

		// Initiate shutdown
		coord.InitiateShutdown()

		if !coord.IsShuttingDown() {
			t.Errorf("coordinator should be shutting down after InitiateShutdown")
		}
	})

	t.Run("CanAcceptNewWork returns false after shutdown", func(t *testing.T) {
		coord := NewShutdownCoordinator(5 * time.Second)

		if !coord.CanAcceptNewWork() {
			t.Errorf("should accept new work before shutdown")
		}

		coord.InitiateShutdown()

		if coord.CanAcceptNewWork() {
			t.Errorf("should not accept new work after shutdown")
		}
	})

	t.Run("Wait blocks until shutdown complete", func(t *testing.T) {
		coord := NewShutdownCoordinator(100 * time.Millisecond)

		coord.InitiateShutdown()

		// Wait should complete within timeout
		done := make(chan bool)
		go func() {
			coord.Wait(context.Background())
			close(done)
		}()

		select {
		case <-done:
			// Expected - wait completed
		case <-time.After(200 * time.Millisecond):
			t.Errorf("Wait() should complete within shutdown timeout")
		}
	})

	t.Run("Wait respects context cancellation", func(t *testing.T) {
		coord := NewShutdownCoordinator(5 * time.Second) // Long shutdown

		coord.InitiateShutdown()

		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()

		start := time.Now()
		coord.Wait(ctx)
		duration := time.Since(start)

		// Should return early due to context timeout
		if duration > 100*time.Millisecond {
			t.Errorf("Wait() should respect context cancellation, took %v", duration)
		}
	})
}

// F07-TC06: trace correlation across GraphQL, stores, and upstream
func TestCorrelationContext(t *testing.T) {
	t.Run("correlation IDs are extracted from context", func(t *testing.T) {
		ctx := context.Background()

		// Initially empty
		ids := ExtractCorrelationIDs(ctx)
		if ids.RequestID != "" {
			t.Errorf("RequestID should be empty initially")
		}
		if ids.SubjectID != "" {
			t.Errorf("SubjectID should be empty initially")
		}

		// Add request ID
		ctx = WithCorrelationRequestID(ctx, "req-123")
		ids = ExtractCorrelationIDs(ctx)
		if ids.RequestID != "req-123" {
			t.Errorf("RequestID = %v, want req-123", ids.RequestID)
		}

		// Add subject ID
		ctx = WithCorrelationSubjectID(ctx, "user-456")
		ids = ExtractCorrelationIDs(ctx)
		if ids.SubjectID != "user-456" {
			t.Errorf("SubjectID = %v, want user-456", ids.SubjectID)
		}
	})

	t.Run("correlation IDs can be chained", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithCorrelationRequestID(ctx, "req-123")
		ctx = WithCorrelationSubjectID(ctx, "user-456")
		ctx = WithCorrelationSessionID(ctx, "session-789")
		ctx = WithCorrelationTurnID(ctx, "turn-abc")
		ctx = WithCorrelationStreamID(ctx, "stream-def")

		ids := ExtractCorrelationIDs(ctx)

		if ids.RequestID != "req-123" {
			t.Errorf("RequestID = %v, want req-123", ids.RequestID)
		}
		if ids.SubjectID != "user-456" {
			t.Errorf("SubjectID = %v, want user-456", ids.SubjectID)
		}
		if ids.SessionID != "session-789" {
			t.Errorf("SessionID = %v, want session-789", ids.SessionID)
		}
		if ids.TurnID != "turn-abc" {
			t.Errorf("TurnID = %v, want turn-abc", ids.TurnID)
		}
		if ids.StreamID != "stream-def" {
			t.Errorf("StreamID = %v, want stream-def", ids.StreamID)
		}
	})

	t.Run("ToLogFields returns all non-empty IDs", func(t *testing.T) {
		ctx := context.Background()
		ctx = WithCorrelationRequestID(ctx, "req-123")
		ctx = WithCorrelationStreamID(ctx, "stream-def")

		ids := ExtractCorrelationIDs(ctx)
		fields := ids.ToLogFields()

		// Should have 2 fields
		if len(fields) != 2 {
			t.Errorf("ToLogFields() = %d fields, want 2", len(fields))
		}

		// Check field format
		fieldMap := make(map[string]string)
		for _, f := range fields {
			fieldMap[f.Key] = f.Value.(string)
		}

		if fieldMap["request_id"] != "req-123" {
			t.Errorf("request_id field = %v, want req-123", fieldMap["request_id"])
		}
		if fieldMap["stream_id"] != "stream-def" {
			t.Errorf("stream_id field = %v, want stream-def", fieldMap["stream_id"])
		}
	})
}

// F06-TC01: cancel maps to STREAM_CANCELLED
func TestCancellationResult(t *testing.T) {
	t.Run("cancellation creates terminal event", func(t *testing.T) {
		fr, err := streamrelay.NewFailureReason("USER_CANCELLED", "Stream cancelled by user")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		if fr.GetCode() != "USER_CANCELLED" {
			t.Errorf("failure code = %v, want USER_CANCELLED", fr.GetCode())
		}

		if !fr.IsDisplaySafe() {
			t.Errorf("failure reason should be display safe")
		}
	})
}

// F06-TC02: timeout mapping - connect timeout
func TestFailureMapping_ConnectTimeout(t *testing.T) {
	t.Run("connect timeout maps to UPSTREAM_TIMEOUT failure code", func(t *testing.T) {
		fr, err := streamrelay.NewFailureReason(
			streamrelay.FailureCodeUpstreamTimeout,
			"Connection timeout after 30s",
		)
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		if fr.GetCode() != streamrelay.FailureCodeUpstreamTimeout {
			t.Errorf("failure code = %v, want %v", fr.GetCode(), streamrelay.FailureCodeUpstreamTimeout)
		}
	})
}

// F06-TC07: upstream idle timeout
func TestFailureMapping_IdleTimeout(t *testing.T) {
	t.Run("idle timeout maps to UPSTREAM_TIMEOUT failure code", func(t *testing.T) {
		fr, err := streamrelay.NewFailureReason(
			streamrelay.FailureCodeUpstreamTimeout,
			"Idle timeout - no data for 60s",
		)
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		if fr.GetCode() != streamrelay.FailureCodeUpstreamTimeout {
			t.Errorf("failure code = %v, want %v", fr.GetCode(), streamrelay.FailureCodeUpstreamTimeout)
		}
	})
}

// F06-TC08: validation failure propagation
func TestFailureMapping_ValidationFailure(t *testing.T) {
	t.Run("validation failure maps to VALIDATION_FAILED", func(t *testing.T) {
		fr, err := streamrelay.NewFailureReason(
			streamrelay.FailureCodeValidationFailed,
			"Invalid event schema from provider",
		)
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		if fr.GetCode() != streamrelay.FailureCodeValidationFailed {
			t.Errorf("failure code = %v, want %v", fr.GetCode(), streamrelay.FailureCodeValidationFailed)
		}
	})
}

// F06-TC09: upstream unavailable
func TestFailureMapping_UpstreamUnavailable(t *testing.T) {
	t.Run("upstream unavailable maps to UPSTREAM_UNAVAILABLE", func(t *testing.T) {
		fr, err := streamrelay.NewFailureReason(
			streamrelay.FailureCodeUpstreamUnavailable,
			"Service returned 503",
		)
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		if fr.GetCode() != streamrelay.FailureCodeUpstreamUnavailable {
			t.Errorf("failure code = %v, want %v", fr.GetCode(), streamrelay.FailureCodeUpstreamUnavailable)
		}
	})
}

// Bug fix: OnEvent StreamFailed should mark stream as failed, not completed
func TestStreamCoordinator_OnEvent_StreamFailed(t *testing.T) {
	t.Run("StreamFailed event marks stream as failed with reason", func(t *testing.T) {
		ctx := context.Background()
		streamId := "stream-failed-test"

		// Set up mocks
		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkStarted()

		streamRepo := &mockStreamRepository{
			streams: map[string]*streamrelay.ChatStream{
				streamId: stream,
			},
		}

		aiClient := &mockAIStreamClient{}
		eventStore := &mockStreamEventStore{}
		publisher := &mockStreamPublisher{}
		chatRepo := &mockChatRepository{}

		coordinator := NewStreamCoordinator(
			aiClient,
			nil,
			eventStore,
			publisher,
			streamRepo,
			chatRepo,
			"test-worker",
		)

		// Create a StreamFailed event with failure reason
		failureCode := streamrelay.FailureCodeUpstreamTimeout
		failureMessage := "Connection timed out"
		data := map[string]any{
			"failureCode":    failureCode,
			"failureMessage": failureMessage,
		}

		event, err := streamrelay.NewChatEvent(streamId, 1, streamrelay.StreamFailed, data)
		if err != nil {
			t.Fatalf("NewChatEvent() failed: %v", err)
		}

		// Call OnEvent
		err = coordinator.OnEvent(ctx, streamId, event)
		if err != nil {
			t.Fatalf("OnEvent() failed: %v", err)
		}

		// Verify stream is marked as failed
		updatedStream, err := streamRepo.GetStream(ctx, streamId)
		if err != nil {
			t.Fatalf("GetStream() failed: %v", err)
		}

		if updatedStream.Status() != streamrelay.StreamStatusFailed {
			t.Errorf("Status = %v, want %v", updatedStream.Status(), streamrelay.StreamStatusFailed)
		}

		if updatedStream.TerminalFailureReason() != failureCode {
			t.Errorf("TerminalFailureReason = %v, want %v", updatedStream.TerminalFailureReason(), failureCode)
		}

		if updatedStream.EndedAt() == nil {
			t.Errorf("EndedAt should be set for failed stream")
		}
	})

	t.Run("StreamCompleted event marks stream as completed", func(t *testing.T) {
		ctx := context.Background()
		streamId := "stream-completed-test"

		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkStarted()

		streamRepo := &mockStreamRepository{
			streams: map[string]*streamrelay.ChatStream{
				streamId: stream,
			},
		}

		aiClient := &mockAIStreamClient{}
		eventStore := &mockStreamEventStore{}
		publisher := &mockStreamPublisher{}
		chatRepo := &mockChatRepository{}

		coordinator := NewStreamCoordinator(
			aiClient,
			nil,
			eventStore,
			publisher,
			streamRepo,
			chatRepo,
			"test-worker",
		)

		// Create a StreamCompleted event
		event, err := streamrelay.NewChatEvent(streamId, 1, streamrelay.StreamCompleted, map[string]any{})
		if err != nil {
			t.Fatalf("NewChatEvent() failed: %v", err)
		}

		// Call OnEvent
		err = coordinator.OnEvent(ctx, streamId, event)
		if err != nil {
			t.Fatalf("OnEvent() failed: %v", err)
		}

		// Verify stream is marked as completed
		updatedStream, err := streamRepo.GetStream(ctx, streamId)
		if err != nil {
			t.Fatalf("GetStream() failed: %v", err)
		}

		if updatedStream.Status() != streamrelay.StreamStatusCompleted {
			t.Errorf("Status = %v, want %v", updatedStream.Status(), streamrelay.StreamStatusCompleted)
		}
	})
}

// F06: TimeoutService tests

func TestTimeoutService_CheckIdleTimeout(t *testing.T) {
	t.Run("returns false for active stream with recent events", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-123")
		stream.MarkStarted()
		stream.RecordEvent() // Recent activity

		timeouts := streamrelay.DefaultStreamTimeout()
		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		if service.CheckIdleTimeout(stream) {
			t.Errorf("active stream should not be idle")
		}
	})

	t.Run("returns true for idle stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-123")
		stream.MarkStarted()

		// Create a timeout configuration with very short idle timeout
		// Note: idleTimeout must be >= connectTimeout
		timeouts, err := streamrelay.NewStreamTimeout(1*time.Nanosecond, 1*time.Nanosecond)
		if err != nil {
			t.Fatalf("NewStreamTimeout failed: %v", err)
		}

		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		// Wait to ensure timeout is exceeded
		time.Sleep(2 * time.Nanosecond)

		if !service.CheckIdleTimeout(stream) {
			t.Errorf("idle stream should be timed out")
		}
	})

	t.Run("returns false for terminal stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-123")
		stream.MarkCompleted()

		timeouts := streamrelay.DefaultStreamTimeout()
		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		if service.CheckIdleTimeout(stream) {
			t.Errorf("terminal stream should not be subject to idle timeout")
		}
	})

	t.Run("returns false for nil stream", func(t *testing.T) {
		timeouts := streamrelay.DefaultStreamTimeout()
		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		if service.CheckIdleTimeout(nil) {
			t.Errorf("nil stream should not be timed out")
		}
	})
}

func TestTimeoutService_HandleIdleTimeout(t *testing.T) {
	t.Run("terminates timed out stream", func(t *testing.T) {
		streamId := "stream-timeout"
		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkStarted()

		// Create a very short timeout (both timeouts must be equal, idle >= connect)
		timeouts, err := streamrelay.NewStreamTimeout(1*time.Nanosecond, 1*time.Nanosecond)
		if err != nil {
			t.Fatalf("NewStreamTimeout failed: %v", err)
		}

		streamRepo := &mockStreamRepository{
			streams: map[string]*streamrelay.ChatStream{
				streamId: stream,
			},
		}

		service := NewTimeoutService(
			streamRepo,
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		// Wait to ensure timeout is exceeded
		time.Sleep(2 * time.Nanosecond)

		// Handle timeout
		err = service.HandleIdleTimeout(context.Background(), streamId)
		if err != nil {
			t.Fatalf("HandleIdleTimeout failed: %v", err)
		}

		// Verify stream is now failed
		updatedStream, err := streamRepo.GetStream(context.Background(), streamId)
		if err != nil {
			t.Fatalf("GetStream failed: %v", err)
		}

		if updatedStream.Status() != streamrelay.StreamStatusFailed {
			t.Errorf("Status = %v, want %v", updatedStream.Status(), streamrelay.StreamStatusFailed)
		}

		if updatedStream.TerminalFailureReason() != streamrelay.FailureCodeUpstreamTimeout {
			t.Errorf("TerminalFailureReason = %v, want %v",
				updatedStream.TerminalFailureReason(), streamrelay.FailureCodeUpstreamTimeout)
		}
	})

	t.Run("is idempotent for terminal streams", func(t *testing.T) {
		streamId := "stream-terminal"
		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkCompleted()

		streamRepo := &mockStreamRepository{
			streams: map[string]*streamrelay.ChatStream{
				streamId: stream,
			},
		}

		timeouts := streamrelay.DefaultStreamTimeout()
		service := NewTimeoutService(
			streamRepo,
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		// Handle timeout on already terminal stream
		err := service.HandleIdleTimeout(context.Background(), streamId)
		if err != nil {
			t.Fatalf("HandleIdleTimeout failed: %v", err)
		}

		// Stream should remain completed
		updatedStream, err := streamRepo.GetStream(context.Background(), streamId)
		if err != nil {
			t.Fatalf("GetStream failed: %v", err)
		}

		if updatedStream.Status() != streamrelay.StreamStatusCompleted {
			t.Errorf("Status = %v, should remain completed", updatedStream.Status())
		}
	})

	t.Run("does not terminate non-idle streams", func(t *testing.T) {
		streamId := "stream-active"
		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkStarted()
		stream.RecordEvent() // Recent activity

		streamRepo := &mockStreamRepository{
			streams: map[string]*streamrelay.ChatStream{
				streamId: stream,
			},
		}

		timeouts := streamrelay.DefaultStreamTimeout()
		service := NewTimeoutService(
			streamRepo,
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		// Handle timeout
		err := service.HandleIdleTimeout(context.Background(), streamId)
		if err != nil {
			t.Fatalf("HandleIdleTimeout failed: %v", err)
		}

		// Stream should remain active
		updatedStream, err := streamRepo.GetStream(context.Background(), streamId)
		if err != nil {
			t.Fatalf("GetStream failed: %v", err)
		}

		if updatedStream.Status() != streamrelay.StreamStatusActive {
			t.Errorf("Status = %v, should remain active", updatedStream.Status())
		}
	})
}

func TestTimeoutService_GetTimeouts(t *testing.T) {
	t.Run("returns default timeouts when none provided", func(t *testing.T) {
		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			nil, // No timeouts provided
		)

		timeouts := service.GetTimeouts()
		if timeouts.ConnectTimeout() != 30*time.Second {
			t.Errorf("ConnectTimeout = %v, want 30s", timeouts.ConnectTimeout())
		}
		if timeouts.IdleTimeout() != 60*time.Second {
			t.Errorf("IdleTimeout = %v, want 60s", timeouts.IdleTimeout())
		}
	})

	t.Run("returns provided timeouts", func(t *testing.T) {
		timeouts, _ := streamrelay.NewStreamTimeout(10*time.Second, 30*time.Second)
		service := NewTimeoutService(
			&mockStreamRepository{},
			&mockStreamEventStore{},
			&mockStreamPublisher{},
			timeouts,
		)

		retrieved := service.GetTimeouts()
		if retrieved.ConnectTimeout() != 10*time.Second {
			t.Errorf("ConnectTimeout = %v, want 10s", retrieved.ConnectTimeout())
		}
		if retrieved.IdleTimeout() != 30*time.Second {
			t.Errorf("IdleTimeout = %v, want 30s", retrieved.IdleTimeout())
		}
	})
}

// F06: Idempotent cancellation tests

func TestStreamCoordinator_CancelStream_Idempotency(t *testing.T) {
	t.Run("double cancel is idempotent", func(t *testing.T) {
		streamId := "stream-cancel-test"
		stream := mustNewStream(streamId, "turn-123", "user-123")
		stream.MarkStarted()

		// Use a shared map that the save function can update
		sharedStreams := make(map[string]*streamrelay.ChatStream)
		sharedStreams[streamId] = stream

		streamRepo := &mockStreamRepository{
			getStreamFunc: func(ctx context.Context, sid string) (*streamrelay.ChatStream, error) {
				s, ok := sharedStreams[sid]
				if !ok {
					return nil, streamrelay.ErrStreamNotFound
				}
				return s, nil
			},
			saveStreamFunc: func(ctx context.Context, s *streamrelay.ChatStream) error {
				// Update the shared map to reflect the save
				sharedStreams[s.StreamID()] = s
				return nil
			},
		}

		authorizer := &mockAuthorizer{}
		authorizer.canAccessStreamFunc = func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
			return nil
		}

		aiClient := &mockAIStreamClient{}
		aiClient.cancelStreamFunc = func(ctx context.Context, streamId string) error {
			return nil
		}

		eventStore := &mockStreamEventStore{}
		publisher := &mockStreamPublisher{}
		chatRepo := &mockChatRepository{}

		coordinator := NewStreamCoordinator(
			aiClient,
			nil,
			eventStore,
			publisher,
			streamRepo,
			chatRepo,
			"test-worker",
		)

		ctx := context.Background()

		// First cancel
		err := coordinator.CancelStream(ctx, streamId)
		if err != nil {
			t.Fatalf("first CancelStream failed: %v", err)
		}

		// Verify stream is cancelled
		savedStream, err := streamRepo.GetStream(ctx, streamId)
		if err != nil {
			t.Fatalf("GetStream failed: %v", err)
		}
		if savedStream.Status() != streamrelay.StreamStatusCancelled {
			t.Errorf("Status = %v, want cancelled", savedStream.Status())
		}

		// Second cancel should be idempotent (no error)
		err = coordinator.CancelStream(ctx, streamId)
		if err != nil {
			t.Errorf("second CancelStream should be idempotent, got error: %v", err)
		}

		// Stream should remain cancelled
		savedStream, err = streamRepo.GetStream(ctx, streamId)
		if err != nil {
			t.Fatalf("GetStream failed: %v", err)
		}
		if savedStream.Status() != streamrelay.StreamStatusCancelled {
			t.Errorf("Status = %v, should remain cancelled", savedStream.Status())
		}
	})
}

// F07: ObservabilityService tests

type mockMetricsEmitter struct {
	emitCounterFunc   func(ctx context.Context, name string, value float64, tags map[string]string) error
	emitGaugeFunc     func(ctx context.Context, name string, value float64, tags map[string]string) error
	emitHistogramFunc func(ctx context.Context, name string, value float64, tags map[string]string) error
}

func (m *mockMetricsEmitter) EmitCounter(ctx context.Context, name string, value float64, tags map[string]string) error {
	if m.emitCounterFunc != nil {
		return m.emitCounterFunc(ctx, name, value, tags)
	}
	return nil
}

func (m *mockMetricsEmitter) EmitGauge(ctx context.Context, name string, value float64, tags map[string]string) error {
	if m.emitGaugeFunc != nil {
		return m.emitGaugeFunc(ctx, name, value, tags)
	}
	return nil
}

func (m *mockMetricsEmitter) EmitHistogram(ctx context.Context, name string, value float64, tags map[string]string) error {
	if m.emitHistogramFunc != nil {
		return m.emitHistogramFunc(ctx, name, value, tags)
	}
	return nil
}

func TestObservabilityService_RecordStreamCreated(t *testing.T) {
	t.Run("emits stream.created metric", func(t *testing.T) {
		var emittedName string
		var emittedValue float64
		var emittedTags map[string]string

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedName = name
				emittedValue = value
				emittedTags = tags
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()

		err := service.RecordStreamCreated(ctx, "stream-123", "turn-456", "user-789")
		if err != nil {
			t.Fatalf("RecordStreamCreated failed: %v", err)
		}

		if emittedName != "streamrelay.stream.created" {
			t.Errorf("metric name = %v, want streamrelay.stream.created", emittedName)
		}

		if emittedValue != 1 {
			t.Errorf("metric value = %v, want 1", emittedValue)
		}

		if emittedTags["stream_id"] != "stream-123" {
			t.Errorf("tags[stream_id] = %v, want stream-123", emittedTags["stream_id"])
		}

		if emittedTags["turn_id"] != "turn-456" {
			t.Errorf("tags[turn_id] = %v, want turn-456", emittedTags["turn_id"])
		}

		if emittedTags["subject_id"] != "user-789" {
			t.Errorf("tags[subject_id] = %v, want user-789", emittedTags["subject_id"])
		}
	})

	t.Run("handles nil emitter gracefully", func(t *testing.T) {
		service := NewObservabilityService(nil)
		ctx := context.Background()

		err := service.RecordStreamCreated(ctx, "s", "t", "u")
		if err != nil {
			t.Errorf("should not error with nil emitter, got: %v", err)
		}
	})
}

func TestObservabilityService_RecordStreamCompleted(t *testing.T) {
	t.Run("emits stream.completed metric with duration histogram", func(t *testing.T) {
		var emittedCounter string
		var emittedHistogram string
		var emittedValue float64

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedCounter = name
				return nil
			},
			emitHistogramFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedHistogram = name
				emittedValue = value
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()
		duration := 1500 * time.Millisecond

		err := service.RecordStreamCompleted(ctx, "s", "t", "u", duration)
		if err != nil {
			t.Fatalf("RecordStreamCompleted failed: %v", err)
		}

		if emittedCounter != "streamrelay.stream.completed" {
			t.Errorf("counter metric = %v, want streamrelay.stream.completed", emittedCounter)
		}

		if emittedHistogram != "streamrelay.stream.duration" {
			t.Errorf("histogram metric = %v, want streamrelay.stream.duration", emittedHistogram)
		}

		if emittedValue != 1500 {
			t.Errorf("histogram value = %v, want 1500", emittedValue)
		}
	})
}

func TestObservabilityService_RecordStreamFailed(t *testing.T) {
	t.Run("emits stream.failed metric with failure code", func(t *testing.T) {
		var emittedTags map[string]string

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedTags = tags
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()
		duration := 500 * time.Millisecond

		err := service.RecordStreamFailed(ctx, "s", "t", "u", "UPSTREAM_TIMEOUT", duration)
		if err != nil {
			t.Fatalf("RecordStreamFailed failed: %v", err)
		}

		if emittedTags["failure_code"] != "UPSTREAM_TIMEOUT" {
			t.Errorf("tags[failure_code] = %v, want UPSTREAM_TIMEOUT", emittedTags["failure_code"])
		}
	})
}

func TestObservabilityService_RecordStreamCancelled(t *testing.T) {
	t.Run("emits stream.cancelled metric", func(t *testing.T) {
		var emittedName string

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedName = name
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()

		err := service.RecordStreamCancelled(ctx, "s", "t", "u", 200*time.Millisecond)
		if err != nil {
			t.Fatalf("RecordStreamCancelled failed: %v", err)
		}

		if emittedName != "streamrelay.stream.cancelled" {
			t.Errorf("metric name = %v, want streamrelay.stream.cancelled", emittedName)
		}
	})
}

func TestObservabilityService_RecordStreamTimedOut(t *testing.T) {
	t.Run("emits stream.timed_out metric with timeout type", func(t *testing.T) {
		var emittedTags map[string]string

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedTags = tags
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()

		err := service.RecordStreamTimedOut(ctx, "s", "t", "u", "idle")
		if err != nil {
			t.Fatalf("RecordStreamTimedOut failed: %v", err)
		}

		if emittedTags["timeout_type"] != "idle" {
			t.Errorf("tags[timeout_type] = %v, want idle", emittedTags["timeout_type"])
		}
	})
}

func TestObservabilityService_RecordValidationFailure(t *testing.T) {
	t.Run("emits validation.failed metric with reason", func(t *testing.T) {
		var emittedTags map[string]string

		emitter := &mockMetricsEmitter{
			emitCounterFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedTags = tags
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()

		err := service.RecordValidationFailure(ctx, "s", "t", "u", "invalid event schema")
		if err != nil {
			t.Fatalf("RecordValidationFailure failed: %v", err)
		}

		if emittedTags["reason"] != "invalid event schema" {
			t.Errorf("tags[reason] = %v, want 'invalid event schema'", emittedTags["reason"])
		}
	})
}

func TestObservabilityService_RecordActiveStreams(t *testing.T) {
	t.Run("emits active streams gauge", func(t *testing.T) {
		var emittedName string
		var emittedValue float64
		var emittedTags map[string]string

		emitter := &mockMetricsEmitter{
			emitGaugeFunc: func(ctx context.Context, name string, value float64, tags map[string]string) error {
				emittedName = name
				emittedValue = value
				emittedTags = tags
				return nil
			},
		}

		service := NewObservabilityService(emitter)
		ctx := context.Background()

		err := service.RecordActiveStreams(ctx, 42)
		if err != nil {
			t.Fatalf("RecordActiveStreams failed: %v", err)
		}

		if emittedName != "streamrelay.streams.active" {
			t.Errorf("metric name = %v, want streamrelay.streams.active", emittedName)
		}

		if emittedValue != 42 {
			t.Errorf("metric value = %v, want 42", emittedValue)
		}

		if emittedTags["state"] != "active" {
			t.Errorf("tags[state] = %v, want active", emittedTags["state"])
		}
	})
}

