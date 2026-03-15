package streamrelay

import (
	"context"
	"testing"

	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// Test InMemoryStreamRepository
func TestInMemoryStreamRepository_SaveAndGet(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create a test stream
	stream, err := domainstreamrelay.NewChatStream("strm_test_001", "turn_001", "subject_001")
	if err != nil {
		t.Fatalf("failed to create stream: %v", err)
	}

	// Save stream
	err = repo.SaveStream(ctx, stream)
	if err != nil {
		t.Fatalf("failed to save stream: %v", err)
	}

	// Get stream
	retrieved, err := repo.GetStream(ctx, "strm_test_001")
	if err != nil {
		t.Fatalf("failed to get stream: %v", err)
	}

	if retrieved.StreamID() != "strm_test_001" {
		t.Errorf("expected stream ID 'strm_test_001', got %s", retrieved.StreamID())
	}
}

// Test GetStream not found
func TestInMemoryStreamRepository_GetStreamNotFound(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	_, err := repo.GetStream(ctx, "nonexistent")
	if err != domainstreamrelay.ErrStreamNotFound {
		t.Errorf("expected ErrStreamNotFound, got %v", err)
	}
}

// Test ClaimStream
func TestInMemoryStreamRepository_ClaimStream(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_002", "turn_002", "subject_002")
	repo.SaveStream(ctx, stream)

	// Claim the stream
	claimed, err := repo.ClaimStream(ctx, "strm_test_002", "worker_1")
	if err != nil {
		t.Fatalf("failed to claim stream: %v", err)
	}

	if claimed.StreamID() != "strm_test_002" {
		t.Errorf("expected stream ID 'strm_test_002', got %s", claimed.StreamID())
	}
}

// Test ClaimStream terminal stream
func TestInMemoryStreamRepository_ClaimStreamTerminal(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a terminal stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_003", "turn_003", "subject_003")
	stream.MarkCompleted()
	repo.SaveStream(ctx, stream)

	// Try to claim terminal stream
	_, err := repo.ClaimStream(ctx, "strm_test_003", "worker_1")
	if err != domainstreamrelay.ErrStreamTerminal {
		t.Errorf("expected ErrStreamTerminal, got %v", err)
	}
}

// Test ClaimStream already claimed
func TestInMemoryStreamRepository_ClaimStreamAlreadyClaimed(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_004", "turn_004", "subject_004")
	repo.SaveStream(ctx, stream)

	// First claim
	_, err := repo.ClaimStream(ctx, "strm_test_004", "worker_1")
	if err != nil {
		t.Fatalf("first claim failed: %v", err)
	}

	// Second claim by different worker
	_, err = repo.ClaimStream(ctx, "strm_test_004", "worker_2")
	if err != domainstreamrelay.ErrStreamAlreadyClaimed {
		t.Errorf("expected ErrStreamAlreadyClaimed, got %v", err)
	}
}

// Test ClaimStream same worker reclaims
func TestInMemoryStreamRepository_ClaimStreamSameWorker(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_005", "turn_005", "subject_005")
	repo.SaveStream(ctx, stream)

	// First claim
	_, err := repo.ClaimStream(ctx, "strm_test_005", "worker_1")
	if err != nil {
		t.Fatalf("first claim failed: %v", err)
	}

	// Same worker reclaims - should succeed
	_, err = repo.ClaimStream(ctx, "strm_test_005", "worker_1")
	if err != nil {
		t.Errorf("same worker re-claim failed: %v", err)
	}
}

// Test ReleaseStream
func TestInMemoryStreamRepository_ReleaseStream(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_006", "turn_006", "subject_006")
	repo.SaveStream(ctx, stream)

	// Claim
	_, err := repo.ClaimStream(ctx, "strm_test_006", "worker_1")
	if err != nil {
		t.Fatalf("claim failed: %v", err)
	}

	// Release
	err = repo.ReleaseStream(ctx, "strm_test_006", "worker_1")
	if err != nil {
		t.Fatalf("release failed: %v", err)
	}

	// Should be claimable by another worker now
	_, err = repo.ClaimStream(ctx, "strm_test_006", "worker_2")
	if err != nil {
		t.Errorf("claim after release failed: %v", err)
	}
}

// Test ReleaseStream different worker
func TestInMemoryStreamRepository_ReleaseStreamDifferentWorker(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_007", "turn_007", "subject_007")
	repo.SaveStream(ctx, stream)

	// Claim by worker_1
	_, err := repo.ClaimStream(ctx, "strm_test_007", "worker_1")
	if err != nil {
		t.Fatalf("claim failed: %v", err)
	}

	// Release by worker_2 (not owner) - should be no-op
	err = repo.ReleaseStream(ctx, "strm_test_007", "worker_2")
	if err != nil {
		t.Fatalf("release by different worker failed: %v", err)
	}

	// Should still be owned by worker_1
	_, err = repo.ClaimStream(ctx, "strm_test_007", "worker_2")
	if err != domainstreamrelay.ErrStreamAlreadyClaimed {
		t.Errorf("expected ErrStreamAlreadyClaimed, got %v", err)
	}
}

// Test SaveStream updates existing stream
func TestInMemoryStreamRepository_SaveStreamUpdates(t *testing.T) {
	ctx := context.Background()
	repo := NewInMemoryStreamRepository()

	// Create and save a stream
	stream, _ := domainstreamrelay.NewChatStream("strm_test_008", "turn_008", "subject_008")
	repo.SaveStream(ctx, stream)

	// Update stream status
	stream.MarkStarted()
	repo.SaveStream(ctx, stream)

	// Get and verify
	retrieved, _ := repo.GetStream(ctx, "strm_test_008")
	if retrieved.Status() != domainstreamrelay.StreamStatusActive {
		t.Errorf("expected status Active, got %s", retrieved.Status())
	}
}
