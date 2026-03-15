// Package streamrelay provides adapter implementations for the StreamRelay bounded context.
package streamrelay

import (
	"context"
	"fmt"
	"sync"

	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// InMemoryIdempotencyRepository is an in-memory implementation of IdempotencyRepository.
// This is suitable for testing and development but not for production use.
// Data is lost when the process exits.
type InMemoryIdempotencyRepository struct {
	mu            sync.RWMutex
	reservations  map[string]*streamrelay.IdempotencyReservation
}

// NewInMemoryIdempotencyRepository creates a new InMemoryIdempotencyRepository.
func NewInMemoryIdempotencyRepository() *InMemoryIdempotencyRepository {
	return &InMemoryIdempotencyRepository{
		reservations: make(map[string]*streamrelay.IdempotencyReservation),
	}
}

// Reserve attempts to reserve a new idempotency key.
// Returns the existing reservation if the key is already reserved.
// Returns a new reservation if the key is available.
func (r *InMemoryIdempotencyRepository) Reserve(ctx context.Context, key streamrelay.IdempotencyKey, turnId string, streamId string) (*streamrelay.IdempotencyReservation, error) {
	if key.SubjectID == "" || key.SessionID == "" || key.ClientRequestID == "" {
		return nil, streamrelay.ErrInvalidSubjectID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	keyStr := key.String()

	// Check if already reserved
	if existing, exists := r.reservations[keyStr]; exists {
		// Return existing reservation for idempotency
		return existing, nil
	}

	// Create new reservation
	reservation := &streamrelay.IdempotencyReservation{
		Key:      key,
		TurnID:   turnId,
		StreamID: streamId,
	}

	r.reservations[keyStr] = reservation
	return reservation, nil
}

// Resolve looks up an existing idempotency reservation.
// Returns the reservation if found, or ErrReservationNotFound if not found.
func (r *InMemoryIdempotencyRepository) Resolve(ctx context.Context, key streamrelay.IdempotencyKey) (*streamrelay.IdempotencyReservation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	keyStr := key.String()

	reservation, exists := r.reservations[keyStr]
	if !exists {
		return nil, streamrelay.ErrReservationNotFound
	}

	return reservation, nil
}

// Verify that InMemoryIdempotencyRepository implements IdempotencyRepository interface
var _ streamrelay.IdempotencyRepository = (*InMemoryIdempotencyRepository)(nil)

// StreamIDPrefix is the prefix for stream IDs.
const StreamIDPrefix = "strm_"

// GenerateStreamID generates a unique stream ID.
func GenerateStreamID() string {
	return StreamIDPrefix + randomString(16)
}

// Simple unique stream ID generator using a counter (for deterministic tests)
var (
	streamCounter int
	streamCounterMu sync.Mutex
)

// NextStreamID generates a deterministic stream ID for testing.
func NextStreamID() string {
	streamCounterMu.Lock()
	defer streamCounterMu.Unlock()
	streamCounter++
	return fmt.Sprintf("%s%04d", StreamIDPrefix, streamCounter)
}

// ResetStreamCounters resets the stream ID counter (for testing).
func ResetStreamCounters() {
	streamCounterMu.Lock()
	defer streamCounterMu.Unlock()
	streamCounter = 0
}

// randomString generates a random string of the given length.
// This is a simple implementation for development - not cryptographically secure.
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}
