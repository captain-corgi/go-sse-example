//go:build ignore_redis
// +build ignore_redis

package streamrelay

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/redis/go-redis/v9"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// RedisStreamPublisher implements StreamPublisher using Redis Pub/Sub.
type RedisStreamPublisher struct {
	client     *redis.Client
	mu         sync.RWMutex
	localSubs  map[string]map[string]chan *domainstreamrelay.ChatEvent
	// localSubs maps streamId -> subscriptionId -> event channel
	nextSubID uint64
}

// NewRedisStreamPublisher creates a new RedisStreamPublisher.
func NewRedisStreamPublisher(client *redis.Client) *RedisStreamPublisher {
	p := &RedisStreamPublisher{
		client:    client,
		localSubs: make(map[string]map[string]chan *domainstreamrelay.ChatEvent),
	}

	// Start background listener for Redis pub/sub
	go p.listen(ctx)

	return p
}

// pubSubChannel returns the Redis pub/sub channel for a stream.
func (p *RedisStreamPublisher) pubSubChannel(streamId string) string {
	return "stream_events:" + streamId
}

// Publish publishes an event to all subscribers of the stream.
func (p *RedisStreamPublisher) Publish(ctx context.Context, event *domainstreamrelay.ChatEvent) error {
	if event == nil {
		return fmt.Errorf("nil event")
	}

	// Serialize event
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Publish to Redis pub/sub
	channel := p.pubSubChannel(event.StreamID())
	if err := p.client.Publish(ctx, channel, string(data)).Err(); err != nil {
		return fmt.Errorf("failed to publish: %w", err)
	}

	// Also deliver to local subscribers (for in-process fan-out)
	p.deliverToLocal(ctx, event.StreamID(), event)

	return nil
}

// Subscribe subscribes to events for a stream.
// Returns a channel that receives new events.
func (p *RedisStreamPublisher) Subscribe(ctx context.Context, streamId string) (<-chan *domainstreamrelay.ChatEvent, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Create subscription channel
	ch := make(chan *domainstreamrelay.ChatEvent, 100)

	// Generate unique subscription ID
	subID := fmt.Sprintf("%d", p.nextSubID)
	p.nextSubID++

	// Initialize stream subscriptions map if needed
	if p.localSubs[streamId] == nil {
		p.localSubs[streamId] = make(map[string]chan *domainstreamrelay.ChatEvent)
	}

	// Store subscription
	p.localSubs[streamId][subID] = ch

	return ch, nil
}

// Unsubscribe removes a subscription.
// Note: This closes all channels for the stream.
func (p *RedisStreamPublisher) Unsubscribe(ctx context.Context, streamId string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	subs, exists := p.localSubs[streamId]
	if !exists {
		return nil
	}

	// Close all subscriber channels for this stream
	for _, ch := range subs {
		close(ch)
	}

	delete(p.localSubs, streamId)
	return nil
}

// deliverToLocal delivers an event to local in-process subscribers.
func (p *RedisStreamPublisher) deliverToLocal(ctx context.Context, streamId string, event *domainstreamrelay.ChatEvent) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	subs, exists := p.localSubs[streamId]
	if !exists {
		return
	}

	// Deliver to all local subscribers (non-blocking)
	for _, ch := range subs {
		select {
		case ch <- event:
			// Delivered
		default:
			// Channel full, skip
		}
	}
}

// listen subscribes to Redis pub/sub and forwards events to local subscribers.
func (p *RedisStreamPublisher) listen(ctx context.Context) {
	// Subscribe to all stream events channels
	// Using a pattern would be more efficient but requires separate handling
	pubsub := p.client.Subscribe(ctx, "stream_events:*")
	defer pubsub.Close()

	ch := pubsub.Channel()

	for {
		select {
		case msg := <-ch:
			// Parse the event
			var event domainstreamrelay.ChatEvent
			if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
				continue // Skip unparseable messages
			}

			// Deliver to local subscribers
			p.deliverToLocal(ctx, event.StreamID(), &event)

		case <-ctx.Done():
			return
		}
	}
}

// GetSubscriberCount returns the number of local subscribers for a stream.
func (p *RedisStreamPublisher) GetSubscriberCount(streamId string) int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	subs, exists := p.localSubs[streamId]
	if !exists {
		return 0
	}
	return len(subs)
}

// Verify RedisStreamPublisher implements StreamPublisher
var _ domainstreamrelay.StreamPublisher = (*RedisStreamPublisher)(nil)
