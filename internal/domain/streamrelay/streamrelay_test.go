package streamrelay

import (
	"testing"
)

func TestChatStream_NewChatStream(t *testing.T) {
	tests := []struct {
		name      string
		streamId  string
		turnId    string
		subjectId string
		wantErr   error
	}{
		{
			name:      "valid stream",
			streamId:  "stream-123",
			turnId:    "turn-123",
			subjectId: "user-123",
			wantErr:   nil,
		},
		{
			name:      "invalid: empty streamId",
			streamId:  "",
			turnId:    "turn-123",
			subjectId: "user-123",
			wantErr:   ErrInvalidStreamID,
		},
		{
			name:      "invalid: empty turnId",
			streamId:  "stream-123",
			turnId:    "",
			subjectId: "user-123",
			wantErr:   ErrInvalidTurnID,
		},
		{
			name:      "invalid: empty subjectId",
			streamId:  "stream-123",
			turnId:    "turn-123",
			subjectId: "",
			wantErr:   ErrInvalidSubjectID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewChatStream(tt.streamId, tt.turnId, tt.subjectId)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewChatStream() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewChatStream() unexpected error: %v", err)
			}

			if got.StreamID() != tt.streamId {
				t.Errorf("ChatStream.StreamID() = %v, want %v", got.StreamID(), tt.streamId)
			}

			if got.TurnID() != tt.turnId {
				t.Errorf("ChatStream.TurnID() = %v, want %v", got.TurnID(), tt.turnId)
			}

			if got.SubjectID() != tt.subjectId {
				t.Errorf("ChatStream.SubjectID() = %v, want %v", got.SubjectID(), tt.subjectId)
			}

			if got.Status() != StreamStatusPending {
				t.Errorf("ChatStream.Status() = %v, want %v", got.Status(), StreamStatusPending)
			}

			if got.LastSequence() != 0 {
				t.Errorf("ChatStream.LastSequence() = %v, want 0", got.LastSequence())
			}
		})
	}
}

// F03-TC01: turn creation for valid session
func TestChatStream_Invariants(t *testing.T) {
	t.Run("new stream is valid with initial state", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		if stream.StreamID() != "stream-123" {
			t.Errorf("expected StreamID to be stream-123")
		}

		if stream.TurnID() != "turn-123" {
			t.Errorf("expected TurnID to be turn-123")
		}

		if stream.SubjectID() != "user-456" {
			t.Errorf("expected SubjectID to be user-456")
		}

		if stream.Status() != StreamStatusPending {
			t.Errorf("expected Status to be pending")
		}

		if stream.LastSequence() != 0 {
			t.Errorf("expected LastSequence to be 0")
		}

		if !stream.IsActive() {
			t.Errorf("expected new stream to be active")
		}
	})

	t.Run("stream belongs to exactly one subject", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		if !stream.IsOwnedBy("user-456") {
			t.Errorf("expected stream to be owned by user-456")
		}

		if stream.IsOwnedBy("other-user") {
			t.Errorf("expected stream to not be owned by other-user")
		}
	})
}

func TestChatStream_StatusTransitions(t *testing.T) {
	t.Run("mark started transitions to active", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		if stream.Status() != StreamStatusActive {
			t.Errorf("Status = %v, want active", stream.Status())
		}

		if stream.EndedAt() != nil {
			t.Errorf("EndedAt should not be set for non-terminal status")
		}
	})

	t.Run("mark completed transitions to completed with endedAt", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		if stream.Status() != StreamStatusCompleted {
			t.Errorf("Status = %v, want completed", stream.Status())
		}

		if stream.EndedAt() == nil {
			t.Errorf("EndedAt should be set for terminal status")
		}

		if !stream.Status().IsTerminal() {
			t.Errorf("completed status should be terminal")
		}
	})

	t.Run("mark cancelled transitions to cancelled with endedAt", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCancelled()

		if stream.Status() != StreamStatusCancelled {
			t.Errorf("Status = %v, want cancelled", stream.Status())
		}

		if stream.EndedAt() == nil {
			t.Errorf("EndedAt should be set for terminal status")
		}

		if !stream.Status().IsTerminal() {
			t.Errorf("cancelled status should be terminal")
		}
	})

	t.Run("set terminal failure transitions to failed", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.SetTerminalFailure("UPSTREAM_TIMEOUT")

		if stream.Status() != StreamStatusFailed {
			t.Errorf("Status = %v, want failed", stream.Status())
		}

		if stream.TerminalFailureReason() != "UPSTREAM_TIMEOUT" {
			t.Errorf("TerminalFailureReason = %v, want UPSTREAM_TIMEOUT", stream.TerminalFailureReason())
		}

		if stream.EndedAt() == nil {
			t.Errorf("EndedAt should be set for terminal status")
		}
	})
}

func TestChatStream_IncrementSequence(t *testing.T) {
	t.Run("increment on active stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		seq1, err := stream.IncrementSequence()
		if err != nil {
			t.Fatalf("IncrementSequence() error = %v", err)
		}
		if seq1 != 1 {
			t.Errorf("IncrementSequence() = %v, want 1", seq1)
		}

		seq2, err := stream.IncrementSequence()
		if err != nil {
			t.Fatalf("IncrementSequence() error = %v", err)
		}
		if seq2 != 2 {
			t.Errorf("IncrementSequence() = %v, want 2", seq2)
		}

		if stream.LastSequence() != 2 {
			t.Errorf("LastSequence = %v, want 2", stream.LastSequence())
		}
	})

	t.Run("increment on terminal stream fails", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		_, err := stream.IncrementSequence()
		if err != ErrStreamTerminal {
			t.Errorf("IncrementSequence() error = %v, want %v", err, ErrStreamTerminal)
		}
	})
}

func TestStreamStatus_IsValid(t *testing.T) {
	tests := []struct {
		status StreamStatus
		want   bool
	}{
		{StreamStatusPending, true},
		{StreamStatusActive, true},
		{StreamStatusCompleted, true},
		{StreamStatusFailed, true},
		{StreamStatusCancelled, true},
		{StreamStatus("unknown"), false},
		{StreamStatus(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			if got := tt.status.IsValid(); got != tt.want {
				t.Errorf("StreamStatus.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStreamStatus_IsTerminal(t *testing.T) {
	tests := []struct {
		status StreamStatus
		want   bool
	}{
		{StreamStatusPending, false},
		{StreamStatusActive, false},
		{StreamStatusCompleted, true},
		{StreamStatusFailed, true},
		{StreamStatusCancelled, true},
	}

	for _, tt := range tests {
		t.Run(tt.status.String(), func(t *testing.T) {
			if got := tt.status.IsTerminal(); got != tt.want {
				t.Errorf("StreamStatus.IsTerminal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIdempotencyKey(t *testing.T) {
	t.Run("string representation", func(t *testing.T) {
		key := IdempotencyKey{
			SubjectID:       "user-123",
			SessionID:       "session-456",
			ClientRequestID: "req-789",
		}

		want := "user-123:session-456:req-789"
		if got := key.String(); got != want {
			t.Errorf("IdempotencyKey.String() = %v, want %v", got, want)
		}
	})
}

func TestIdempotencyDecision_String(t *testing.T) {
	tests := []struct {
		decision IdempotencyDecision
		want     string
	}{
		{IdempotencyNew, "new"},
		{IdempotencyReplay, "replay"},
		{IdempotencyConflict, "conflict"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.decision.String(); got != tt.want {
				t.Errorf("IdempotencyDecision.String() = %v, want %v", got, tt.want)
			}
		})
	}
}

// Helper functions

func mustNewStream(streamId, turnId, subjectId string) *ChatStream {
	stream, err := NewChatStream(streamId, turnId, subjectId)
	if err != nil {
		panic(err)
	}
	return stream
}

// F03-TC02: duplicate clientRequestId resolves existing mapping (tested in application layer)
// The IdempotencyRepository port is defined here; behavior is tested in adapters.
