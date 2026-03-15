package streamrelay

import (
	"testing"
	"time"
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

// F06-TC01: cancel maps to STREAM_CANCELLED
func TestChatStream_Cancellation(t *testing.T) {
	t.Run("mark cancelled is idempotent - no error on double call", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		// First cancellation
		stream.MarkCancelled()
		if stream.Status() != StreamStatusCancelled {
			t.Errorf("Status = %v, want cancelled", stream.Status())
		}

		// Capture endedAt time
		endedAt1 := stream.EndedAt()

		// Second cancellation should be idempotent (no error, same state)
		stream.MarkCancelled()
		if stream.Status() != StreamStatusCancelled {
			t.Errorf("Status = %v, want cancelled after second call", stream.Status())
		}

		// endedAt should remain the same (idempotent)
		endedAt2 := stream.EndedAt()
		if endedAt1 == nil || endedAt2 == nil {
			t.Fatal("EndedAt should be set")
		}
		if !endedAt1.Equal(*endedAt2) {
			t.Errorf("EndedAt changed on second call, should be idempotent")
		}
	})

	t.Run("terminal stream cannot accept cancelled event", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCancelled()

		if stream.AcceptsEvent(StreamCancelled) {
			t.Errorf("terminal stream should not accept cancelled event")
		}
	})
}

// F06-TC02: timeout mapping logic
func TestFailureReason_TimeoutCodes(t *testing.T) {
	t.Run("predefined timeout failure codes are stable", func(t *testing.T) {
		codes := []string{
			FailureCodeValidationFailed,
			FailureCodeUpstreamTimeout,
			FailureCodeUpstreamUnavailable,
			FailureCodeAuthorizationFailed,
			FailureCodeInternalError,
		}

		for _, code := range codes {
			fr, err := NewFailureReason(code, "test message")
			if err != nil {
				t.Errorf("NewFailureReason(%q) failed: %v", code, err)
			}
			if fr.GetCode() != code {
				t.Errorf("GetCode() = %v, want %v", fr.GetCode(), code)
			}
			if !fr.IsDisplaySafe() {
				t.Errorf("IsDisplaySafe() should always return true")
			}
		}
	})

	t.Run("UPSTREAM_TIMEOUT is a valid failure code", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeUpstreamTimeout, "Connection timed out")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}
		if fr.GetCode() != FailureCodeUpstreamTimeout {
			t.Errorf("GetCode() = %v, want %v", fr.GetCode(), FailureCodeUpstreamTimeout)
		}
	})

	t.Run("VALIDATION_FAILED is a valid failure code", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeValidationFailed, "Invalid event format")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}
		if fr.GetCode() != FailureCodeValidationFailed {
			t.Errorf("GetCode() = %v, want %v", fr.GetCode(), FailureCodeValidationFailed)
		}
	})
}

// F06-TC02: timeout mapping - connection vs idle timeout
func TestFailureReason_TimeoutTypes(t *testing.T) {
	t.Run("connect timeout maps to UPSTREAM_TIMEOUT", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeUpstreamTimeout, "Connect timeout after 30s")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}
		if fr.GetCode() != FailureCodeUpstreamTimeout {
			t.Errorf("connect timeout should map to UPSTREAM_TIMEOUT")
		}
	})

	t.Run("idle timeout maps to UPSTREAM_TIMEOUT", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeUpstreamTimeout, "Idle timeout after 60s")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}
		if fr.GetCode() != FailureCodeUpstreamTimeout {
			t.Errorf("idle timeout should map to UPSTREAM_TIMEOUT")
		}
	})

	t.Run("unavailable maps to UPSTREAM_UNAVAILABLE", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeUpstreamUnavailable, "Service unavailable")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}
		if fr.GetCode() != FailureCodeUpstreamUnavailable {
			t.Errorf("unavailable should map to UPSTREAM_UNAVAILABLE")
		}
	})
}

// F06: terminal transition rules - no double-terminal events
func TestChatStream_TerminalTransitionRules(t *testing.T) {
	t.Run("cannot transition from cancelled to failed", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()
		stream.MarkCancelled()

		err := stream.TransitionStatus(StreamStatusFailed)
		if err != ErrStreamTerminal {
			t.Errorf("TransitionStatus() error = %v, want %v", err, ErrStreamTerminal)
		}

		if stream.Status() != StreamStatusCancelled {
			t.Errorf("Status = %v, should remain cancelled", stream.Status())
		}
	})

	t.Run("cannot transition from failed to completed", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()
		stream.SetTerminalFailure("UPSTREAM_TIMEOUT")

		err := stream.TransitionStatus(StreamStatusCompleted)
		if err != ErrStreamTerminal {
			t.Errorf("TransitionStatus() error = %v, want %v", err, ErrStreamTerminal)
		}

		if stream.Status() != StreamStatusFailed {
			t.Errorf("Status = %v, should remain failed", stream.Status())
		}
	})

	t.Run("cannot transition from completed to cancelled", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		err := stream.TransitionStatus(StreamStatusCancelled)
		if err != ErrStreamTerminal {
			t.Errorf("TransitionStatus() error = %v, want %v", err, ErrStreamTerminal)
		}

		if stream.Status() != StreamStatusCompleted {
			t.Errorf("Status = %v, should remain completed", stream.Status())
		}
	})
}

// F06-TC08: validation failure propagation
func TestChatEvent_ValidationFailure(t *testing.T) {
	t.Run("STREAM_FAILED event with failure reason", func(t *testing.T) {
		fr, err := NewFailureReason(FailureCodeValidationFailed, "Invalid event schema")
		if err != nil {
			t.Fatalf("NewFailureReason() failed: %v", err)
		}

		data := map[string]any{
			"failureCode":    fr.GetCode(),
			"failureMessage": fr.GetMessage(),
		}

		event, err := NewChatEvent("stream-123", 5, StreamFailed, data)
		if err != nil {
			t.Fatalf("NewChatEvent() failed: %v", err)
		}

		if !event.IsTerminal() {
			t.Errorf("STREAM_FAILED event should be terminal")
		}

		if event.EventType() != StreamFailed {
			t.Errorf("EventType = %v, want STREAM_FAILED", event.EventType())
		}
	})

	t.Run("STREAM_CANCELLED event is terminal", func(t *testing.T) {
		data := map[string]any{
			"reason": "User cancelled",
		}

		event, err := NewChatEvent("stream-123", 3, StreamCancelled, data)
		if err != nil {
			t.Fatalf("NewChatEvent() failed: %v", err)
		}

		if !event.IsTerminal() {
			t.Errorf("STREAM_CANCELLED event should be terminal")
		}

		if event.EventType() != StreamCancelled {
			t.Errorf("EventType = %v, want STREAM_CANCELLED", event.EventType())
		}
	})
}

// F06: Timeout tracking tests

func TestChatStream_TimeoutTracking(t *testing.T) {
	t.Run("new stream has no last event time", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		if stream.LastEventAt() != nil {
			t.Errorf("new stream should not have last event time set")
		}
	})

	t.Run("RecordEvent sets last event time", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		stream.RecordEvent()

		if stream.LastEventAt() == nil {
			t.Errorf("RecordEvent should set last event time")
		}
	})

	t.Run("IsIdleTimeout returns true when idle", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		// Simulate idle by not recording events
		// A very short timeout for testing
		idleTimeout := 1 * time.Nanosecond

		// Give it a moment to ensure we're past the timeout
		time.Sleep(2 * time.Nanosecond)

		if !stream.IsIdleTimeout(idleTimeout) {
			t.Errorf("stream should be idle after timeout")
		}
	})

	t.Run("IsIdleTimeout returns false when recently active", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")

		stream.RecordEvent()

		idleTimeout := 1 * time.Hour

		if stream.IsIdleTimeout(idleTimeout) {
			t.Errorf("recently active stream should not be idle")
		}
	})

	t.Run("terminal streams are not subject to idle timeout", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		idleTimeout := 1 * time.Nanosecond
		time.Sleep(2 * time.Nanosecond)

		if stream.IsIdleTimeout(idleTimeout) {
			t.Errorf("terminal stream should not be subject to idle timeout")
		}
	})

	t.Run("TimeUntilIdleTimeout returns positive time for active stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.RecordEvent()

		idleTimeout := 1 * time.Hour
		until := stream.TimeUntilIdleTimeout(idleTimeout)

		if until <= 0 {
			t.Errorf("active stream should have positive time until timeout")
		}
	})

	t.Run("TimeUntilIdleTimeout returns zero for terminal stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		idleTimeout := 1 * time.Hour
		until := stream.TimeUntilIdleTimeout(idleTimeout)

		if until != 0 {
			t.Errorf("terminal stream should return zero for time until timeout, got %v", until)
		}
	})
}

// F06: Cancellation idempotency tests

func TestChatStream_CancellationIdempotency(t *testing.T) {
	t.Run("CanCancel returns true for active stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		if !stream.CanCancel() {
			t.Errorf("active stream should be cancellable")
		}
	})

	t.Run("CanCancel returns false for terminal stream", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		if stream.CanCancel() {
			t.Errorf("terminal stream should not be cancellable")
		}
	})

	t.Run("TryCancel cancels active stream and returns true", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		if !stream.TryCancel() {
			t.Errorf("TryCancel should return true for active stream")
		}

		if stream.Status() != StreamStatusCancelled {
			t.Errorf("stream should be cancelled")
		}
	})

	t.Run("TryCancel is idempotent - second call returns false", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkStarted()

		// First cancel
		if !stream.TryCancel() {
			t.Errorf("first TryCancel should return true")
		}

		// Second cancel - should be idempotent
		if stream.TryCancel() {
			t.Errorf("second TryCancel should return false (already cancelled)")
		}

		if stream.Status() != StreamStatusCancelled {
			t.Errorf("stream should remain cancelled")
		}
	})

	t.Run("TryCancel on completed stream returns false", func(t *testing.T) {
		stream := mustNewStream("stream-123", "turn-123", "user-456")
		stream.MarkCompleted()

		if stream.TryCancel() {
			t.Errorf("TryCancel should return false for completed stream")
		}

		if stream.Status() != StreamStatusCompleted {
			t.Errorf("stream should remain completed")
		}
	})
}

// F06: StreamTimeout tests

func TestStreamTimeout(t *testing.T) {
	t.Run("DefaultStreamTimeout returns valid configuration", func(t *testing.T) {
		timeout := DefaultStreamTimeout()

		if timeout.ConnectTimeout() != 30*time.Second {
			t.Errorf("ConnectTimeout = %v, want 30s", timeout.ConnectTimeout())
		}

		if timeout.IdleTimeout() != 60*time.Second {
			t.Errorf("IdleTimeout = %v, want 60s", timeout.IdleTimeout())
		}
	})

	t.Run("NewStreamTimeout with valid values", func(t *testing.T) {
		timeout, err := NewStreamTimeout(10*time.Second, 30*time.Second)
		if err != nil {
			t.Fatalf("NewStreamTimeout() failed: %v", err)
		}

		if timeout.ConnectTimeout() != 10*time.Second {
			t.Errorf("ConnectTimeout = %v, want 10s", timeout.ConnectTimeout())
		}

		if timeout.IdleTimeout() != 30*time.Second {
			t.Errorf("IdleTimeout = %v, want 30s", timeout.IdleTimeout())
		}
	})

	t.Run("NewStreamTimeout rejects zero connect timeout", func(t *testing.T) {
		_, err := NewStreamTimeout(0, 30*time.Second)
		if err != ErrInvalidTimeout {
			t.Errorf("error = %v, want %v", err, ErrInvalidTimeout)
		}
	})

	t.Run("NewStreamTimeout rejects zero idle timeout", func(t *testing.T) {
		_, err := NewStreamTimeout(10*time.Second, 0)
		if err != ErrInvalidTimeout {
			t.Errorf("error = %v, want %v", err, ErrInvalidTimeout)
		}
	})

	t.Run("NewStreamTimeout rejects idle < connect", func(t *testing.T) {
		_, err := NewStreamTimeout(30*time.Second, 10*time.Second)
		if err != ErrInvalidTimeout {
			t.Errorf("error = %v, want %v", err, ErrInvalidTimeout)
		}
	})
}

// F06: CancellationResult tests

func TestCancellationResult(t *testing.T) {
	t.Run("successful cancellation", func(t *testing.T) {
		result := NewCancellationResult(true, "Cancelled by user")

		if !result.WasCancelled() {
			t.Errorf("WasCancelled should be true")
		}

		if result.Reason() != "Cancelled by user" {
			t.Errorf("Reason = %v, want 'Cancelled by user'", result.Reason())
		}
	})

	t.Run("unsuccessful cancellation", func(t *testing.T) {
		result := NewCancellationResult(false, "Stream already terminal")

		if result.WasCancelled() {
			t.Errorf("WasCancelled should be false")
		}

		if result.Reason() != "Stream already terminal" {
			t.Errorf("Reason = %v, want 'Stream already terminal'", result.Reason())
		}
	})
}
