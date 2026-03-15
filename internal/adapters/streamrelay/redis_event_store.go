//go:build ignore_redis
// +build ignore_redis

package streamrelay

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// RedisStreamEventStore implements StreamEventStore using Redis Streams.
// One Redis Stream per streamId with 24h TTL after terminal event.
type RedisStreamEventStore struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisStreamEventStore creates a new RedisStreamEventStore.
func NewRedisStreamEventStore(client *redis.Client) *RedisStreamEventStore {
	return &RedisStreamEventStore{
		client: client,
		ttl:    24 * time.Hour, // 24h TTL per ADR-0002
	}
}

// streamKey returns the Redis key for a stream's event stream.
func (s *RedisStreamEventStore) streamKey(streamId string) string {
	return "stream:" + streamId
}

// Append appends a normalized event to the stream.
func (s *RedisStreamEventStore) Append(ctx context.Context, event *domainstreamrelay.ChatEvent) error {
	if event == nil {
		return fmt.Errorf("nil event")
	}

	// Serialize event to JSON
	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("failed to marshal event: %w", err)
	}

	// Build field values for XADD
	// Store the JSON as the event data
	fields := map[string]interface{}{
		"sequence":   strconv.Itoa(event.Sequence()),
		"eventType":  string(event.EventType()),
		"timestamp":  event.Timestamp().Format(time.RFC3339Nano),
		"isTerminal": strconv.FormatBool(event.IsTerminal()),
		"data":       string(data),
	}

	// XADD to the stream
	// We use the sequence as the entry ID for ordering
	key := s.streamKey(event.StreamID())
	entryID := fmt.Sprintf("%d", event.Sequence())

	_, err = s.client.XAdd(ctx, &redis.XAddArgs{
		Stream: key,
		ID:     entryID,
		Fields: fields,
	}).Result()

	if err != nil {
		return fmt.Errorf("failed to append event: %w", err)
	}

	// If this is a terminal event, set TTL
	if event.IsTerminal() {
		// Set TTL to 24 hours from now
		if err := s.client.Expire(ctx, key, s.ttl).Err(); err != nil {
			// Log but don't fail - TTL is best-effort for cleanup
			return fmt.Errorf("warning: failed to set TTL: %w", err)
		}
	}

	return nil
}

// Replay loads events from the stream after the given sequence.
func (s *RedisStreamEventStore) Replay(ctx context.Context, streamId string, afterSequence int, limit int) ([]*domainstreamrelay.ChatEvent, error) {
	key := s.streamKey(streamId)

	// Use XRANGE to get events after the given sequence
	// Start from afterSequence+1 to get events with sequence > afterSequence
	startID := fmt.Sprintf("%d", afterSequence+1)
	endID := "+" // Until the end

	// Limit the results
	if limit <= 0 {
		limit = 100 // Default limit
	}

	// Execute XRANGE
	results, err := s.client.XRange(ctx, key, startID, endID).Result()
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to replay events: %w", err)
	}

	// Parse results
	var events []*domainstreamrelay.ChatEvent
	for i, result := range results {
		if i >= limit {
			break
		}

		// Extract and parse the event
		eventData, ok := result.Values["data"]
		if !ok {
			continue // Skip malformed entries
		}

		var event domainstreamrelay.ChatEvent
		if err := json.Unmarshal([]byte(eventData.(string)), &event); err != nil {
			continue // Skip unparseable entries
		}

		events = append(events, &event)
	}

	return events, nil
}

// GetLastSequence returns the last sequence number for a stream.
func (s *RedisStreamEventStore) GetLastSequence(ctx context.Context, streamId string) (int, error) {
	key := s.streamKey(streamId)

	// Get the last entry using XREVRANGE
	results, err := s.client.XRevRange(ctx, key, "+", "-", 1).Result()
	if err != nil {
		if err == redis.Nil {
			// Stream doesn't exist yet
			return 0, nil
		}
		return 0, fmt.Errorf("failed to get last sequence: %w", err)
	}

	if len(results) == 0 {
		return 0, nil
	}

	// Parse sequence from the last entry's ID or sequence field
	seqStr, ok := results[0].Values["sequence"]
	if !ok {
		// Try parsing from entry ID
		return 0, nil
	}

	seq, err := strconv.Atoi(seqStr.(string))
	if err != nil {
		return 0, fmt.Errorf("failed to parse sequence: %w", err)
	}

	return seq, nil
}

// Verify RedisStreamEventStore implements StreamEventStore
var _ domainstreamrelay.StreamEventStore = (*RedisStreamEventStore)(nil)
