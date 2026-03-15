package streamrelay

import (
	"testing"
	"time"
)

// F07: Domain events tests

func TestDomainEvent_NewDomainEvent(t *testing.T) {
	t.Run("creates event with required fields", func(t *testing.T) {
		event := NewDomainEvent(
			DomainEventStreamCreated,
			"stream-123",
			"turn-123",
			"user-456",
		)

		if event.EventType() != DomainEventStreamCreated {
			t.Errorf("EventType = %v, want %v", event.EventType(), DomainEventStreamCreated)
		}

		if event.StreamID() != "stream-123" {
			t.Errorf("StreamID = %v, want stream-123", event.StreamID())
		}

		if event.TurnID() != "turn-123" {
			t.Errorf("TurnID = %v, want turn-123", event.TurnID())
		}

		if event.SubjectID() != "user-456" {
			t.Errorf("SubjectID = %v, want user-456", event.SubjectID())
		}

		if event.Timestamp().IsZero() {
			t.Errorf("Timestamp should be set")
		}
	})
}

func TestDomainEvent_Metadata(t *testing.T) {
	t.Run("set and get metadata", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamCreated, "s", "t", "u")

		event.SetMetadata("key1", "value1")
		event.SetMetadata("key2", "value2")

		if event.GetMetadata("key1") != "value1" {
			t.Errorf("GetMetadata(key1) = %v, want value1", event.GetMetadata("key1"))
		}

		if event.GetMetadata("key2") != "value2" {
			t.Errorf("GetMetadata(key2) = %v, want value2", event.GetMetadata("key2"))
		}

		if event.GetMetadata("nonexistent") != "" {
			t.Errorf("GetMetadata(nonexistent) should return empty string")
		}
	})
}

func TestDomainEvent_FailureCode(t *testing.T) {
	t.Run("set and get failure code", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamFailed, "s", "t", "u")

		event.SetFailureCode("UPSTREAM_TIMEOUT")

		if event.FailureCode() != "UPSTREAM_TIMEOUT" {
			t.Errorf("FailureCode = %v, want UPSTREAM_TIMEOUT", event.FailureCode())
		}
	})
}

func TestDomainEvent_Duration(t *testing.T) {
	t.Run("set duration", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamCreated, "s", "t", "u")

		duration := 1500 * time.Millisecond
		event.SetDuration(duration)

		if event.DurationMillis() != 1500 {
			t.Errorf("DurationMillis = %v, want 1500", event.DurationMillis())
		}
	})
}

func TestDomainEvent_IsFailure(t *testing.T) {
	tests := []struct {
		eventType DomainEventType
		isFailure bool
	}{
		{DomainEventStreamCreated, false},
		{DomainEventStreamStarted, false},
		{DomainEventStreamCompleted, false},
		{DomainEventStreamCancelled, false},
		{DomainEventStreamFailed, true},
		{DomainEventStreamTimedOut, true},
		{DomainEventValidationFailed, true},
	}

	for _, tt := range tests {
		t.Run(tt.eventType.String(), func(t *testing.T) {
			event := NewDomainEvent(tt.eventType, "s", "t", "u")

			if event.IsFailure() != tt.isFailure {
				t.Errorf("IsFailure() = %v, want %v", event.IsFailure(), tt.isFailure)
			}
		})
	}
}

func TestDomainEvent_IsTerminal(t *testing.T) {
	tests := []struct {
		eventType DomainEventType
		isTerminal bool
	}{
		{DomainEventStreamCreated, false},
		{DomainEventStreamStarted, false},
		{DomainEventStreamCompleted, true},
		{DomainEventStreamCancelled, true},
		{DomainEventStreamFailed, true},
		{DomainEventStreamTimedOut, true},
		{DomainEventValidationFailed, false},
	}

	for _, tt := range tests {
		t.Run(tt.eventType.String(), func(t *testing.T) {
			event := NewDomainEvent(tt.eventType, "s", "t", "u")

			if event.IsTerminal() != tt.isTerminal {
				t.Errorf("IsTerminal() = %v, want %v", event.IsTerminal(), tt.isTerminal)
			}
		})
	}
}

func TestDomainEvent_MetricKey(t *testing.T) {
	t.Run("returns correct metric key", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamCreated, "s", "t", "u")

		key := event.MetricKey()
		if key != "streamrelay.stream.created" {
			t.Errorf("MetricKey = %v, want streamrelay.stream.created", key)
		}
	})
}

func TestDomainEvent_MetricTags(t *testing.T) {
	t.Run("includes basic fields", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamCreated, "stream-123", "turn-456", "user-789")

		tags := event.MetricTags()

		if tags["stream_id"] != "stream-123" {
			t.Errorf("tags[stream_id] = %v, want stream-123", tags["stream_id"])
		}

		if tags["turn_id"] != "turn-456" {
			t.Errorf("tags[turn_id] = %v, want turn-456", tags["turn_id"])
		}

		if tags["subject_id"] != "user-789" {
			t.Errorf("tags[subject_id] = %v, want user-789", tags["subject_id"])
		}
	})

	t.Run("includes failure code when set", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamFailed, "s", "t", "u")
		event.SetFailureCode("UPSTREAM_TIMEOUT")

		tags := event.MetricTags()

		if tags["failure_code"] != "UPSTREAM_TIMEOUT" {
			t.Errorf("tags[failure_code] = %v, want UPSTREAM_TIMEOUT", tags["failure_code"])
		}
	})

	t.Run("includes metadata", func(t *testing.T) {
		event := NewDomainEvent(DomainEventStreamCreated, "s", "t", "u")
		event.SetMetadata("custom_key", "custom_value")

		tags := event.MetricTags()

		if tags["custom_key"] != "custom_value" {
			t.Errorf("tags[custom_key] = %v, want custom_value", tags["custom_key"])
		}
	})
}

// F07: Stream metrics tests

func TestStreamMetrics_NewStreamMetrics(t *testing.T) {
	t.Run("creates metrics with initial state", func(t *testing.T) {
		metrics := NewStreamMetrics("stream-123", "turn-456", "user-789")

		if metrics.StreamID != "stream-123" {
			t.Errorf("StreamID = %v, want stream-123", metrics.StreamID)
		}

		if metrics.TurnID != "turn-456" {
			t.Errorf("TurnID = %v, want turn-456", metrics.TurnID)
		}

		if metrics.SubjectID != "user-789" {
			t.Errorf("SubjectID = %v, want user-789", metrics.SubjectID)
		}

		if metrics.StartTime.IsZero() {
			t.Errorf("StartTime should be set")
		}

		if metrics.EventCount != 0 {
			t.Errorf("EventCount = %v, want 0", metrics.EventCount)
		}

		if metrics.ByteCount != 0 {
			t.Errorf("ByteCount = %v, want 0", metrics.ByteCount)
		}

		if metrics.IsTerminal() {
			t.Errorf("new metrics should not be terminal")
		}
	})
}

func TestStreamMetrics_RecordEvent(t *testing.T) {
	t.Run("increments event count", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		metrics.RecordEvent()
		if metrics.EventCount != 1 {
			t.Errorf("EventCount = %v, want 1", metrics.EventCount)
		}

		metrics.RecordEvent()
		if metrics.EventCount != 2 {
			t.Errorf("EventCount = %v, want 2", metrics.EventCount)
		}
	})
}

func TestStreamMetrics_RecordBytes(t *testing.T) {
	t.Run("accumulates byte count", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		metrics.RecordBytes(100)
		if metrics.ByteCount != 100 {
			t.Errorf("ByteCount = %v, want 100", metrics.ByteCount)
		}

		metrics.RecordBytes(250)
		if metrics.ByteCount != 350 {
			t.Errorf("ByteCount = %v, want 350", metrics.ByteCount)
		}
	})
}

func TestStreamMetrics_Complete(t *testing.T) {
	t.Run("marks metrics as complete", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		// Simulate some time passing
		time.Sleep(10 * time.Millisecond)

		metrics.Complete("completed")

		if !metrics.IsTerminal() {
			t.Errorf("should be terminal after Complete")
		}

		if metrics.TerminalStatus != "completed" {
			t.Errorf("TerminalStatus = %v, want completed", metrics.TerminalStatus)
		}

		if metrics.EndTime == nil {
			t.Errorf("EndTime should be set")
		}

		if metrics.DurationMillis <= 0 {
			t.Errorf("DurationMillis should be positive, got %d", metrics.DurationMillis)
		}
	})
}

func TestStreamMetrics_SetFailure(t *testing.T) {
	t.Run("sets failure and completes", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		metrics.SetFailure("UPSTREAM_TIMEOUT")

		if !metrics.IsTerminal() {
			t.Errorf("should be terminal after SetFailure")
		}

		if metrics.TerminalStatus != "failed" {
			t.Errorf("TerminalStatus = %v, want failed", metrics.TerminalStatus)
		}

		if metrics.FailureReason != "UPSTREAM_TIMEOUT" {
			t.Errorf("FailureReason = %v, want UPSTREAM_TIMEOUT", metrics.FailureReason)
		}
	})
}

func TestStreamMetrics_Duration(t *testing.T) {
	t.Run("returns zero before completion", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		if metrics.Duration() != 0 {
			t.Errorf("Duration should be 0 before completion")
		}
	})

	t.Run("returns duration after completion", func(t *testing.T) {
		metrics := NewStreamMetrics("s", "t", "u")

		time.Sleep(10 * time.Millisecond)
		metrics.Complete("completed")

		if metrics.Duration() == 0 {
			t.Errorf("Duration should be positive after completion")
		}
	})
}

func TestDomainEventType_String(t *testing.T) {
	tests := []struct {
		eventType DomainEventType
		want      string
	}{
		{DomainEventStreamCreated, "stream.created"},
		{DomainEventStreamStarted, "stream.started"},
		{DomainEventStreamCompleted, "stream.completed"},
		{DomainEventStreamFailed, "stream.failed"},
		{DomainEventStreamCancelled, "stream.cancelled"},
		{DomainEventStreamTimedOut, "stream.timed_out"},
		{DomainEventValidationFailed, "validation.failed"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.eventType.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}
