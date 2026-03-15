package streamrelay

import (
	"context"
	"testing"
	"time"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// Test InMemoryStreamPublisher
func TestInMemoryStreamPublisher_SubscribePublish(t *testing.T) {
	ctx := context.Background()
	pub := NewInMemoryStreamPublisher()

	streamId := "strm_test_001"

	// Subscribe to stream
	ch, err := pub.Subscribe(ctx, streamId)
	if err != nil {
		t.Fatalf("failed to subscribe: %v", err)
	}

	// Create test event
	event, _ := domainstreamrelay.NewChatEvent(streamId, 1, domainstreamrelay.MessageDelta, map[string]any{"content": "test"})

	// Publish event
	err = pub.Publish(ctx, event)
	if err != nil {
		t.Fatalf("failed to publish: %v", err)
	}

	// Receive event
	select {
	case received := <-ch:
		if received.StreamID() != streamId {
			t.Errorf("expected stream ID %s, got %s", streamId, received.StreamID())
		}
		if received.Sequence() != 1 {
			t.Errorf("expected sequence 1, got %d", received.Sequence())
		}
	case <-time.After(100 * time.Millisecond):
		t.Error("timeout waiting for event")
	}

	// Clean up
	pub.Unsubscribe(ctx, streamId)
}

// Test multiple subscribers
func TestInMemoryStreamPublisher_MultipleSubscribers(t *testing.T) {
	ctx := context.Background()
	pub := NewInMemoryStreamPublisher()

	streamId := "strm_test_002"

	// Subscribe multiple times
	ch1, _ := pub.Subscribe(ctx, streamId)
	ch2, _ := pub.Subscribe(ctx, streamId)
	ch3, _ := pub.Subscribe(ctx, streamId)

	// Check subscriber count
	count := pub.GetSubscriberCount(streamId)
	if count != 3 {
		t.Errorf("expected 3 subscribers, got %d", count)
	}

	// Publish event
	event, _ := domainstreamrelay.NewChatEvent(streamId, 1, domainstreamrelay.MessageDelta, nil)
	pub.Publish(ctx, event)

	// All subscribers should receive the event
	receivedCount := 0
	timeout := time.After(100 * time.Millisecond)

	for receivedCount < 3 {
		select {
		case <-ch1:
			receivedCount++
		case <-ch2:
			receivedCount++
		case <-ch3:
			receivedCount++
		case <-timeout:
			t.Errorf("timeout after receiving %d events", receivedCount)
			return
		}
	}

	// Clean up
	pub.Unsubscribe(ctx, streamId)
}

// Test Unsubscribe
func TestInMemoryStreamPublisher_Unsubscribe(t *testing.T) {
	ctx := context.Background()
	pub := NewInMemoryStreamPublisher()

	streamId := "strm_test_003"

	// Subscribe
	ch, _ := pub.Subscribe(ctx, streamId)

	// Unsubscribe
	err := pub.UnsubscribeChannel(ctx, streamId, ch)
	if err != nil {
		t.Fatalf("failed to unsubscribe: %v", err)
	}

	// Check subscriber count
	count := pub.GetSubscriberCount(streamId)
	if count != 0 {
		t.Errorf("expected 0 subscribers after unsubscribe, got %d", count)
	}

	// Verify channel is closed
	select {
	case _, ok := <-ch:
		if ok {
			t.Error("expected channel to be closed")
		}
	default:
		// Channel is drained but closed
	}
}

// Test Publish with no subscribers
func TestInMemoryStreamPublisher_PublishNoSubscribers(t *testing.T) {
	ctx := context.Background()
	pub := NewInMemoryStreamPublisher()

	streamId := "strm_test_004"

	// Publish without subscribers
	event, _ := domainstreamrelay.NewChatEvent(streamId, 1, domainstreamrelay.MessageDelta, nil)
	err := pub.Publish(ctx, event)

	if err != nil {
		t.Errorf("expected no error publishing to no subscribers, got %v", err)
	}
}

// Test Unsubscribe all
func TestInMemoryStreamPublisher_UnsubscribeAll(t *testing.T) {
	ctx := context.Background()
	pub := NewInMemoryStreamPublisher()

	streamId := "strm_test_005"

	// Subscribe multiple times
	_, _ = pub.Subscribe(ctx, streamId)
	_, _ = pub.Subscribe(ctx, streamId)
	_, _ = pub.Subscribe(ctx, streamId)

	// Unsubscribe all
	err := pub.Unsubscribe(ctx, streamId)
	if err != nil {
		t.Fatalf("failed to unsubscribe: %v", err)
	}

	// Check subscriber count
	count := pub.GetSubscriberCount(streamId)
	if count != 0 {
		t.Errorf("expected 0 subscribers after unsubscribe all, got %d", count)
	}
}
