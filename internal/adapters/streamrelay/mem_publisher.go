package streamrelay

import (
	"context"
	"fmt"
	"sync"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// InMemoryStreamPublisher is an in-memory implementation of StreamPublisher.
// This is suitable for testing but not for production use.
type InMemoryStreamPublisher struct {
	mu          sync.RWMutex
	subscribers map[string][]*subscriber
}

// subscriber represents a single subscription to a stream.
type subscriber struct {
	ch chan *domainstreamrelay.ChatEvent
}

// NewInMemoryStreamPublisher creates a new InMemoryStreamPublisher.
func NewInMemoryStreamPublisher() *InMemoryStreamPublisher {
	return &InMemoryStreamPublisher{
		subscribers: make(map[string][]*subscriber),
	}
}

// Publish publishes an event to all subscribers of the stream.
func (p *InMemoryStreamPublisher) Publish(ctx context.Context, event *domainstreamrelay.ChatEvent) error {
	if event == nil {
		return fmt.Errorf("nil event")
	}

	p.mu.RLock()
	subs, exists := p.subscribers[event.StreamID()]
	if !exists {
		p.mu.RUnlock()
		return nil // No subscribers, not an error
	}
	p.mu.RUnlock()

	// Publish to all subscribers (non-blocking)
	for _, sub := range subs {
		select {
		case sub.ch <- event:
			// Event published
		default:
			// Channel full, skip this subscriber
		}
	}

	return nil
}

// Subscribe subscribes to events for a stream.
// Returns a channel that receives new events.
func (p *InMemoryStreamPublisher) Subscribe(ctx context.Context, streamId string) (<-chan *domainstreamrelay.ChatEvent, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	sub := &subscriber{
		ch: make(chan *domainstreamrelay.ChatEvent, 100), // Buffered channel
	}

	p.subscribers[streamId] = append(p.subscribers[streamId], sub)

	return sub.ch, nil
}

// Unsubscribe removes a subscription.
// Note: In this simple implementation, all channels are closed when Unsubscribe is called.
func (p *InMemoryStreamPublisher) Unsubscribe(ctx context.Context, streamId string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	subs, exists := p.subscribers[streamId]
	if !exists {
		return nil
	}

	// Close all subscriber channels for this stream
	for _, sub := range subs {
		close(sub.ch)
	}

	delete(p.subscribers, streamId)
	return nil
}

// UnsubscribeChannel removes a specific subscription channel.
func (p *InMemoryStreamPublisher) UnsubscribeChannel(ctx context.Context, streamId string, ch <-chan *domainstreamrelay.ChatEvent) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	subs, exists := p.subscribers[streamId]
	if !exists {
		return nil
	}

	// Find and remove the specific subscriber
	var newSubs []*subscriber
	for _, sub := range subs {
		if sub.ch != ch {
			newSubs = append(newSubs, sub)
		} else {
			close(sub.ch)
		}
	}

	if len(newSubs) == 0 {
		delete(p.subscribers, streamId)
	} else {
		p.subscribers[streamId] = newSubs
	}

	return nil
}

// GetSubscriberCount returns the number of active subscribers for a stream.
func (p *InMemoryStreamPublisher) GetSubscriberCount(streamId string) int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	subs, exists := p.subscribers[streamId]
	if !exists {
		return 0
	}
	return len(subs)
}

// Verify InMemoryStreamPublisher implements StreamPublisher
var _ domainstreamrelay.StreamPublisher = (*InMemoryStreamPublisher)(nil)
