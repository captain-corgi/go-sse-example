// Package streamrelay provides adapter implementations for the StreamRelay bounded context.
package streamrelay

import (
	"context"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

func TestInMemoryIdempotencyRepository_Reserve(t *testing.T) {
	repo := NewInMemoryIdempotencyRepository()
	ctx := context.Background()

	key := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_abc",
		ClientRequestID: "client_req_1",
	}

	// Reserve a new key
	reservation, err := repo.Reserve(ctx, key, "turn_1", "stream_1")
	if err != nil {
		t.Fatalf("Reserve failed: %v", err)
	}

	if reservation.TurnID != "turn_1" {
		t.Errorf("expected turnId turn_1, got %s", reservation.TurnID)
	}
	if reservation.StreamID != "stream_1" {
		t.Errorf("expected streamId stream_1, got %s", reservation.StreamID)
	}
	if reservation.Key.SubjectID != "user_123" {
		t.Errorf("expected subjectId user_123, got %s", reservation.Key.SubjectID)
	}
}

func TestInMemoryIdempotencyRepository_Reserve_Duplicate(t *testing.T) {
	repo := NewInMemoryIdempotencyRepository()
	ctx := context.Background()

	key := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_abc",
		ClientRequestID: "client_req_1",
	}

	// First reservation should succeed
	res1, err := repo.Reserve(ctx, key, "turn_1", "stream_1")
	if err != nil {
		t.Fatalf("First Reserve failed: %v", err)
	}

	// Second reservation with same key should return the existing reservation (idempotent)
	res2, err := repo.Reserve(ctx, key, "turn_2", "stream_2")
	if err != nil {
		t.Fatalf("Second Reserve failed: %v", err)
	}

	// Should return the first reservation (idempotency)
	if res2.TurnID != "turn_1" {
		t.Errorf("expected original turnId turn_1, got %s", res2.TurnID)
	}
	if res2.StreamID != "stream_1" {
		t.Errorf("expected original streamId stream_1, got %s", res2.StreamID)
	}
	if res2.TurnID != res1.TurnID {
		t.Error("second reservation should return same turnId as first")
	}
}

func TestInMemoryIdempotencyRepository_Resolve(t *testing.T) {
	repo := NewInMemoryIdempotencyRepository()
	ctx := context.Background()

	key := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_abc",
		ClientRequestID: "client_req_1",
	}

	// Resolve non-existent key should return ErrReservationNotFound
	_, err := repo.Resolve(ctx, key)
	if err != streamrelay.ErrReservationNotFound {
		t.Errorf("expected ErrReservationNotFound, got %v", err)
	}

	// Reserve the key
	_, _ = repo.Reserve(ctx, key, "turn_1", "stream_1")

	// Now resolve should succeed
	reservation, err := repo.Resolve(ctx, key)
	if err != nil {
		t.Fatalf("Resolve failed after Reserve: %v", err)
	}

	if reservation.TurnID != "turn_1" {
		t.Errorf("expected turnId turn_1, got %s", reservation.TurnID)
	}
	if reservation.StreamID != "stream_1" {
		t.Errorf("expected streamId stream_1, got %s", reservation.StreamID)
	}
}

func TestInMemoryIdempotencyRepository_IdempotencyKeyIsolation(t *testing.T) {
	repo := NewInMemoryIdempotencyRepository()
	ctx := context.Background()

	key1 := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_abc",
		ClientRequestID: "client_req_1",
	}

	key2 := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_abc",
		ClientRequestID: "client_req_2", // Different client request ID
	}

	// Both keys should be reservable (different clientRequestID)
	_, err := repo.Reserve(ctx, key1, "turn_1", "stream_1")
	if err != nil {
		t.Fatalf("Reserve key1 failed: %v", err)
	}

	_, err = repo.Reserve(ctx, key2, "turn_2", "stream_2")
	if err != nil {
		t.Fatalf("Reserve key2 failed: %v", err)
	}

	// Verify both can be resolved
	res1, _ := repo.Resolve(ctx, key1)
	res2, _ := repo.Resolve(ctx, key2)

	if res1.TurnID != "turn_1" {
		t.Errorf("expected turn1, got %s", res1.TurnID)
	}
	if res2.TurnID != "turn_2" {
		t.Errorf("expected turn2, got %s", res2.TurnID)
	}
}

func TestInMemoryIdempotencyRepository_CrossSessionIsolation(t *testing.T) {
	repo := NewInMemoryIdempotencyRepository()
	ctx := context.Background()

	key1 := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_1",
		ClientRequestID: "req_1",
	}

	key2 := streamrelay.IdempotencyKey{
		SubjectID:       "user_123",
		SessionID:       "session_2", // Different session
		ClientRequestID: "req_1",
	}

	// Same clientRequestId but different sessions should be allowed
	_, err := repo.Reserve(ctx, key1, "turn_1", "stream_1")
	if err != nil {
		t.Fatalf("Reserve key1 failed: %v", err)
	}

	_, err = repo.Reserve(ctx, key2, "turn_2", "stream_2")
	if err != nil {
		t.Fatalf("Reserve key2 failed: %v", err)
	}
}
