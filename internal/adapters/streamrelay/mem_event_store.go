// Package streamrelay provides adapter implementations for the StreamRelay bounded context.
//
// Responsibilities:
// - in-memory event storage for testing
// - in-memory pub/sub for testing
// - Redis-based implementations for production
package streamrelay

import (
	"context"
	"fmt"
	"sync"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// InMemoryStreamEventStore is an in-memory implementation of StreamEventStore.
// This is suitable for testing but not for production use.
type InMemoryStreamEventStore struct {
	mu     sync.RWMutex
	streams map[string][]*domainstreamrelay.ChatEvent
	// Tracks last sequence per stream
	sequences map[string]int
}

// NewInMemoryStreamEventStore creates a new InMemoryStreamEventStore.
func NewInMemoryStreamEventStore() *InMemoryStreamEventStore {
	return &InMemoryStreamEventStore{
		streams:   make(map[string][]*domainstreamrelay.ChatEvent),
		sequences: make(map[string]int),
	}
}

// Append appends a normalized event to the stream.
func (s *InMemoryStreamEventStore) Append(ctx context.Context, event *domainstreamrelay.ChatEvent) error {
	if event == nil {
		return fmt.Errorf("nil event")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	streamID := event.StreamID()

	// Initialize stream if needed
	if s.streams[streamID] == nil {
		s.streams[streamID] = []*domainstreamrelay.ChatEvent{}
	}

	// Check sequence is increasing
	lastSeq := s.sequences[streamID]
	if event.Sequence() <= lastSeq {
		return fmt.Errorf("sequence %d is not greater than last sequence %d", event.Sequence(), lastSeq)
	}

	// Append event
	s.streams[streamID] = append(s.streams[streamID], event)
	s.sequences[streamID] = event.Sequence()

	return nil
}

// Replay loads events from the stream after the given sequence.
func (s *InMemoryStreamEventStore) Replay(ctx context.Context, streamId string, afterSequence int, limit int) ([]*domainstreamrelay.ChatEvent, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	events, exists := s.streams[streamId]
	if !exists {
		return []*domainstreamrelay.ChatEvent{}, nil
	}

	// Filter events after the given sequence
	var result []*domainstreamrelay.ChatEvent
	for _, event := range events {
		if event.Sequence() > afterSequence {
			result = append(result, event)
			if limit > 0 && len(result) >= limit {
				break
			}
		}
	}

	return result, nil
}

// GetLastSequence returns the last sequence number for a stream.
func (s *InMemoryStreamEventStore) GetLastSequence(ctx context.Context, streamId string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	seq, exists := s.sequences[streamId]
	if !exists {
		return 0, nil
	}
	return seq, nil
}

// Clear removes all events for a stream (for testing).
func (s *InMemoryStreamEventStore) Clear(streamId string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.streams, streamId)
	delete(s.sequences, streamId)
}

// Verify InMemoryStreamEventStore implements StreamEventStore
var _ domainstreamrelay.StreamEventStore = (*InMemoryStreamEventStore)(nil)
