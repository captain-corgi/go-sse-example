package conversation

import (
	"testing"
	"time"
)

func TestChatSession_NewChatSession(t *testing.T) {
	tests := []struct {
		name      string
		sessionId string
		subjectId string
		title     string
		wantErr   error
	}{
		{
			name:      "valid session",
			sessionId: "session-123",
			subjectId: "user-123",
			title:     "Test Chat",
			wantErr:   nil,
		},
		{
			name:      "valid session with empty title",
			sessionId: "session-456",
			subjectId: "user-456",
			title:     "",
			wantErr:   nil,
		},
		{
			name:      "invalid: empty sessionId",
			sessionId: "",
			subjectId: "user-123",
			title:     "Test",
			wantErr:   ErrInvalidSessionID,
		},
		{
			name:      "invalid: empty subjectId",
			sessionId: "session-123",
			subjectId: "",
			title:     "Test",
			wantErr:   ErrInvalidSubjectID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewChatSession(tt.sessionId, tt.subjectId, tt.title)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewChatSession() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewChatSession() unexpected error: %v", err)
			}

			if got.SessionID() != tt.sessionId {
				t.Errorf("ChatSession.SessionID() = %v, want %v", got.SessionID(), tt.sessionId)
			}

			if got.SubjectID() != tt.subjectId {
				t.Errorf("ChatSession.SubjectID() = %v, want %v", got.SubjectID(), tt.subjectId)
			}

			if got.Status() != SessionStatusActive {
				t.Errorf("ChatSession.Status() = %v, want %v", got.Status(), SessionStatusActive)
			}

			if got.Title() != tt.title {
				t.Errorf("ChatSession.Title() = %v, want %v", got.Title(), tt.title)
			}

			if !got.CanAcceptTurns() {
				t.Errorf("ChatSession.CanAcceptTurns() = false, want true for new session")
			}
		})
	}
}

// F02-TC01: create session invariant check
func TestChatSession_Invariants(t *testing.T) {
	t.Run("new session is valid with owner and timestamps", func(t *testing.T) {
		session := mustNewSession("session-123", "user-456", "My Chat")

		if session.SessionID() != "session-123" {
			t.Errorf("expected SessionID to be session-123, got %v", session.SessionID())
		}

		if session.SubjectID() != "user-456" {
			t.Errorf("expected SubjectID to be user-456, got %v", session.SubjectID())
		}

		if session.Status() != SessionStatusActive {
			t.Errorf("expected Status to be active, got %v", session.Status())
		}

		if session.CreatedAt().IsZero() {
			t.Errorf("expected CreatedAt to be set, got zero time")
		}

		if session.UpdatedAt().IsZero() {
			t.Errorf("expected UpdatedAt to be set, got zero time")
		}
	})

	t.Run("session belongs to exactly one subject", func(t *testing.T) {
		session := mustNewSession("session-123", "user-456", "My Chat")

		if !session.IsOwnedBy("user-456") {
			t.Errorf("expected session to be owned by user-456")
		}

		if session.IsOwnedBy("other-user") {
			t.Errorf("expected session to not be owned by other-user")
		}
	})

	t.Run("archived session cannot accept turns", func(t *testing.T) {
		session := mustNewSession("session-123", "user-456", "My Chat")
		session.SetStatus(SessionStatusArchived)

		if session.CanAcceptTurns() {
			t.Errorf("expected archived session to not accept turns")
		}
	})

	t.Run("deleted session cannot accept turns", func(t *testing.T) {
		session := mustNewSession("session-123", "user-456", "My Chat")
		session.SetStatus(SessionStatusDeleted)

		if session.CanAcceptTurns() {
			t.Errorf("expected deleted session to not accept turns")
		}
	})

	t.Run("active session can accept turns", func(t *testing.T) {
		session := mustNewSession("session-123", "user-456", "My Chat")

		if !session.CanAcceptTurns() {
			t.Errorf("expected active session to accept turns")
		}
	})
}

func TestChatSession_SetTitle(t *testing.T) {
	session := mustNewSession("session-123", "user-456", "Old Title")
	oldUpdatedAt := session.UpdatedAt()

	time.Sleep(time.Millisecond) // Ensure time passes
	session.SetTitle("New Title")

	if session.Title() != "New Title" {
		t.Errorf("Title = %v, want New Title", session.Title())
	}

	if !session.UpdatedAt().After(oldUpdatedAt) {
		t.Errorf("UpdatedAt was not updated")
	}
}

func TestChatSession_SetStatus(t *testing.T) {
	session := mustNewSession("session-123", "user-456", "My Chat")
	oldUpdatedAt := session.UpdatedAt()

	time.Sleep(time.Millisecond) // Ensure time passes
	session.SetStatus(SessionStatusArchived)

	if session.Status() != SessionStatusArchived {
		t.Errorf("Status = %v, want archived", session.Status())
	}

	if !session.UpdatedAt().After(oldUpdatedAt) {
		t.Errorf("UpdatedAt was not updated")
	}
}

func TestChatTurn_NewChatTurn(t *testing.T) {
	tests := []struct {
		name            string
		turnId          string
		sessionId       string
		clientRequestId string
		userMessage     string
		wantErr         error
	}{
		{
			name:            "valid turn",
			turnId:          "turn-123",
			sessionId:       "session-123",
			clientRequestId: "req-123",
			userMessage:     "Hello, AI!",
			wantErr:         nil,
		},
		{
			name:            "valid turn with empty message",
			turnId:          "turn-456",
			sessionId:       "session-456",
			clientRequestId: "req-456",
			userMessage:     "",
			wantErr:         nil,
		},
		{
			name:            "invalid: empty turnId",
			turnId:          "",
			sessionId:       "session-123",
			clientRequestId: "req-123",
			userMessage:     "Hello",
			wantErr:         ErrInvalidTurnID,
		},
		{
			name:            "invalid: empty sessionId",
			turnId:          "turn-123",
			sessionId:       "",
			clientRequestId: "req-123",
			userMessage:     "Hello",
			wantErr:         ErrInvalidSessionID,
		},
		{
			name:            "invalid: empty clientRequestId",
			turnId:          "turn-123",
			sessionId:       "session-123",
			clientRequestId: "",
			userMessage:     "Hello",
			wantErr:         ErrInvalidClientRequestID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewChatTurn(tt.turnId, tt.sessionId, tt.clientRequestId, tt.userMessage)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewChatTurn() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewChatTurn() unexpected error: %v", err)
			}

			if got.TurnID() != tt.turnId {
				t.Errorf("ChatTurn.TurnID() = %v, want %v", got.TurnID(), tt.turnId)
			}

			if got.SessionID() != tt.sessionId {
				t.Errorf("ChatTurn.SessionID() = %v, want %v", got.SessionID(), tt.sessionId)
			}

			if got.ClientRequestID() != tt.clientRequestId {
				t.Errorf("ChatTurn.ClientRequestID() = %v, want %v", got.ClientRequestID(), tt.clientRequestId)
			}

			if got.Status() != TurnStatusPending {
				t.Errorf("ChatTurn.Status() = %v, want %v", got.Status(), TurnStatusPending)
			}

			if got.StreamID() != "" {
				t.Errorf("ChatTurn.StreamID() = %v, want empty", got.StreamID())
			}

			if got.CreatedAt().IsZero() {
				t.Errorf("ChatTurn.CreatedAt() was not set")
			}
		})
	}
}

func TestChatTurn_SetStreamID(t *testing.T) {
	tests := []struct {
		name      string
		turn      *ChatTurn
		streamId  string
		wantErr   error
		wantSetID string
	}{
		{
			name:      "set stream ID on new turn",
			turn:      mustNewTurn("turn-123", "session-123", "req-123", "Hello"),
			streamId:  "stream-123",
			wantErr:   nil,
			wantSetID: "stream-123",
		},
		{
			name:      "setting stream ID twice fails",
			turn:      mustTurnWithStream("turn-123", "session-123", "req-123", "Hello", "stream-123"),
			streamId:  "stream-456",
			wantErr:   ErrStreamAlreadySet,
			wantSetID: "stream-123", // Should remain the original
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.turn.SetStreamID(tt.streamId)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("SetStreamID() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Fatalf("SetStreamID() unexpected error: %v", err)
			}

			if tt.turn.StreamID() != tt.wantSetID {
				t.Errorf("ChatTurn.StreamID() = %v, want %v", tt.turn.StreamID(), tt.wantSetID)
			}
		})
	}
}

func TestChatTurn_SetStatus(t *testing.T) {
	t.Run("setting terminal status sets completedAt", func(t *testing.T) {
		turn := mustNewTurn("turn-123", "session-123", "req-123", "Hello")
		time.Sleep(time.Millisecond) // Ensure time passes
		turn.SetStatus(TurnStatusCompleted)

		if turn.Status() != TurnStatusCompleted {
			t.Errorf("Status = %v, want completed", turn.Status())
		}

		if turn.CompletedAt() == nil {
			t.Errorf("CompletedAt was not set for terminal status")
		}
	})

	t.Run("setting non-terminal status does not set completedAt", func(t *testing.T) {
		turn := mustNewTurn("turn-123", "session-123", "req-123", "Hello")
		turn.SetStatus(TurnStatusInProgress)

		if turn.Status() != TurnStatusInProgress {
			t.Errorf("Status = %v, want in_progress", turn.Status())
		}

		if turn.CompletedAt() != nil {
			t.Errorf("CompletedAt should not be set for non-terminal status")
		}
	})
}

func TestChatTurn_SetTerminalFailure(t *testing.T) {
	turn := mustNewTurn("turn-123", "session-123", "req-123", "Hello")
	turn.SetTerminalFailure("UPSTREAM_TIMEOUT")

	if turn.Status() != TurnStatusFailed {
		t.Errorf("Status = %v, want failed", turn.Status())
	}

	if turn.TerminalFailureCode() != "UPSTREAM_TIMEOUT" {
		t.Errorf("TerminalFailureCode = %v, want UPSTREAM_TIMEOUT", turn.TerminalFailureCode())
	}

	if turn.CompletedAt() == nil {
		t.Errorf("CompletedAt was not set for terminal failure")
	}
}

func TestSessionStatus_IsValid(t *testing.T) {
	tests := []struct {
		status SessionStatus
		want   bool
	}{
		{SessionStatusActive, true},
		{SessionStatusArchived, true},
		{SessionStatusDeleted, true},
		{SessionStatus("unknown"), false},
		{SessionStatus(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("SessionStatus.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTurnStatus_IsValid(t *testing.T) {
	tests := []struct {
		status TurnStatus
		want   bool
	}{
		{TurnStatusPending, true},
		{TurnStatusInProgress, true},
		{TurnStatusCompleted, true},
		{TurnStatusFailed, true},
		{TurnStatusCancelled, true},
		{TurnStatus("unknown"), false},
		{TurnStatus(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("TurnStatus.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestTurnStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status TurnStatus
		want   bool
	}{
		{TurnStatusPending, false},
		{TurnStatusInProgress, false},
		{TurnStatusCompleted, true},
		{TurnStatusFailed, true},
		{TurnStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.want {
				t.Errorf("TurnStatus.IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions

func mustNewSession(sessionId, subjectId, title string) *ChatSession {
	session, err := NewChatSession(sessionId, subjectId, title)
	if err != nil {
		panic(err)
	}
	return session
}

func mustNewTurn(turnId, sessionId, clientRequestId, userMessage string) *ChatTurn {
	turn, err := NewChatTurn(turnId, sessionId, clientRequestId, userMessage)
	if err != nil {
		panic(err)
	}
	return turn
}

func mustTurnWithStream(turnId, sessionId, clientRequestId, userMessage, streamId string) *ChatTurn {
	turn := mustNewTurn(turnId, sessionId, clientRequestId, userMessage)
	err := turn.SetStreamID(streamId)
	if err != nil {
		panic(err)
	}
	return turn
}
