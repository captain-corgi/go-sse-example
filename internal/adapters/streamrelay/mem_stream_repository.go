package streamrelay

import (
	"context"
	"fmt"
	"sync"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// InMemoryStreamRepository is an in-memory implementation of StreamRepository.
// This is suitable for testing but not for production use.
type InMemoryStreamRepository struct {
	mu       sync.RWMutex
	streams  map[string]*domainstreamrelay.ChatStream
	owners   map[string]string // streamId -> workerId
}

// NewInMemoryStreamRepository creates a new InMemoryStreamRepository.
func NewInMemoryStreamRepository() *InMemoryStreamRepository {
	return &InMemoryStreamRepository{
		streams: make(map[string]*domainstreamrelay.ChatStream),
		owners:  make(map[string]string),
	}
}

// GetStream retrieves a stream by ID.
func (r *InMemoryStreamRepository) GetStream(ctx context.Context, streamId string) (*domainstreamrelay.ChatStream, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	stream, exists := r.streams[streamId]
	if !exists {
		return nil, domainstreamrelay.ErrStreamNotFound
	}
	return stream, nil
}

// SaveStream saves or updates a stream.
func (r *InMemoryStreamRepository) SaveStream(ctx context.Context, stream *domainstreamrelay.ChatStream) error {
	if stream == nil {
		return fmt.Errorf("nil stream")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.streams[stream.StreamID()] = stream
	return nil
}

// ClaimStream attempts to claim ownership of a stream for relay.
func (r *InMemoryStreamRepository) ClaimStream(ctx context.Context, streamId string, workerId string) (*domainstreamrelay.ChatStream, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	stream, exists := r.streams[streamId]
	if !exists {
		return nil, domainstreamrelay.ErrStreamNotFound
	}

	// Check if already terminal
	if stream.HasTerminalEvent() {
		return nil, domainstreamrelay.ErrStreamTerminal
	}

	// Check if already claimed
	if owner, claimed := r.owners[streamId]; claimed && owner != workerId {
		return nil, domainstreamrelay.ErrStreamAlreadyClaimed
	}

	// Claim the stream
	r.owners[streamId] = workerId
	return stream, nil
}

// ReleaseStream releases ownership of a stream.
func (r *InMemoryStreamRepository) ReleaseStream(ctx context.Context, streamId string, workerId string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Only release if owned by this worker
	if owner, claimed := r.owners[streamId]; claimed && owner == workerId {
		delete(r.owners, streamId)
	}
	return nil
}

// Clear removes all streams (for testing).
func (r *InMemoryStreamRepository) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.streams = make(map[string]*domainstreamrelay.ChatStream)
	r.owners = make(map[string]string)
}

// Verify InMemoryStreamRepository implements StreamRepository
var _ domainstreamrelay.StreamRepository = (*InMemoryStreamRepository)(nil)
