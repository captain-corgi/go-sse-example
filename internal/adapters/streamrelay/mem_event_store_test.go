package streamrelay

import (
	"context"
	"testing"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// Test InMemoryStreamEventStore
func TestInMemoryStreamEventStore_Append(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	// Create a test event
	event, err := domainstreamrelay.NewChatEvent("strm_001", 1, domainstreamrelay.StreamStarted, map[string]any{})
	if err != nil {
		t.Fatalf("failed to create event: %v", err)
	}

	// Append event
	err = store.Append(ctx, event)
	if err != nil {
		t.Fatalf("failed to append: %v", err)
	}

	// Verify sequence
	lastSeq, err := store.GetLastSequence(ctx, "strm_001")
	if err != nil {
		t.Fatalf("failed to get last sequence: %v", err)
	}
	if lastSeq != 1 {
		t.Errorf("expected last sequence 1, got %d", lastSeq)
	}
}

// Test sequence ordering
func TestInMemoryStreamEventStore_SequenceOrdering(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	// Append events in order
	event1, _ := domainstreamrelay.NewChatEvent("strm_002", 1, domainstreamrelay.StreamStarted, nil)
	event2, _ := domainstreamrelay.NewChatEvent("strm_002", 2, domainstreamrelay.MessageDelta, nil)
	event3, _ := domainstreamrelay.NewChatEvent("strm_002", 3, domainstreamrelay.StreamCompleted, nil)

	err := store.Append(ctx, event1)
	if err != nil {
		t.Fatalf("failed to append event1: %v", err)
	}

	err = store.Append(ctx, event2)
	if err != nil {
		t.Fatalf("failed to append event2: %v", err)
	}

	err = store.Append(ctx, event3)
	if err != nil {
		t.Fatalf("failed to append event3: %v", err)
	}

	// Verify sequence
	lastSeq, _ := store.GetLastSequence(ctx, "strm_002")
	if lastSeq != 3 {
		t.Errorf("expected last sequence 3, got %d", lastSeq)
	}
}

// Test out-of-order sequence rejection
func TestInMemoryStreamEventStore_OutOfOrderSequence(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	event1, _ := domainstreamrelay.NewChatEvent("strm_003", 1, domainstreamrelay.StreamStarted, nil)
	event2, _ := domainstreamrelay.NewChatEvent("strm_003", 2, domainstreamrelay.MessageDelta, nil)
	eventBad, _ := domainstreamrelay.NewChatEvent("strm_003", 1, domainstreamrelay.MessageDelta, nil) // Duplicate sequence

	store.Append(ctx, event1)
	store.Append(ctx, event2)

	// Should reject out-of-order sequence
	err := store.Append(ctx, eventBad)
	if err == nil {
		t.Error("expected error for out-of-order sequence")
	}
}

// Test Replay
func TestInMemoryStreamEventStore_Replay(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	streamId := "strm_004"

	// Append events
	for i := 1; i <= 5; i++ {
		event, _ := domainstreamrelay.NewChatEvent(streamId, i, domainstreamrelay.MessageDelta, map[string]any{"index": i})
		store.Append(ctx, event)
	}

	// Replay after sequence 2
	events, err := store.Replay(ctx, streamId, 2, 10)
	if err != nil {
		t.Fatalf("failed to replay: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("expected 3 events after sequence 2, got %d", len(events))
	}

	// Verify first event is sequence 3
	if events[0].Sequence() != 3 {
		t.Errorf("expected first event sequence 3, got %d", events[0].Sequence())
	}
}

// Test Replay with limit
func TestInMemoryStreamEventStore_ReplayWithLimit(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	streamId := "strm_005"

	// Append events
	for i := 1; i <= 10; i++ {
		event, _ := domainstreamrelay.NewChatEvent(streamId, i, domainstreamrelay.MessageDelta, nil)
		store.Append(ctx, event)
	}

	// Replay with limit
	events, err := store.Replay(ctx, streamId, 0, 3)
	if err != nil {
		t.Fatalf("failed to replay: %v", err)
	}

	if len(events) != 3 {
		t.Errorf("expected 3 events with limit, got %d", len(events))
	}
}

// Test Replay on non-existent stream
func TestInMemoryStreamEventStore_ReplayNonExistent(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	events, err := store.Replay(ctx, "nonexistent", 0, 10)
	if err != nil {
		t.Fatalf("failed to replay: %v", err)
	}

	if len(events) != 0 {
		t.Errorf("expected 0 events for non-existent stream, got %d", len(events))
	}
}

// Test Clear
func TestInMemoryStreamEventStore_Clear(t *testing.T) {
	ctx := context.Background()
	store := NewInMemoryStreamEventStore()

	streamId := "strm_006"

	// Append event
	event, _ := domainstreamrelay.NewChatEvent(streamId, 1, domainstreamrelay.StreamStarted, nil)
	store.Append(ctx, event)

	// Clear stream
	store.Clear(streamId)

	// Verify stream is cleared
	events, _ := store.Replay(ctx, streamId, 0, 10)
	if len(events) != 0 {
		t.Errorf("expected 0 events after clear, got %d", len(events))
	}
}
