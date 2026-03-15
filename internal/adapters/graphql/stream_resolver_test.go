// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"
	"testing"

	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
	adapteraigateway "github.com/anthropics/go-sse-example/internal/adapters/aigateway"
	adapterconversation "github.com/anthropics/go-sse-example/internal/adapters/conversation"
	adapterstreamrelay "github.com/anthropics/go-sse-example/internal/adapters/streamrelay"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// testNormalizer is a test implementation of EventNormalizer
type testNormalizer struct{}

func (t *testNormalizer) Normalize(ctx context.Context, streamId string, sequence int, providerEvent map[string]any) (*domainstreamrelay.ChatEvent, *domainstreamrelay.FailureReason) {
	data := map[string]any{
		"content": "test response",
	}
	event, _ := domainstreamrelay.NewChatEvent(streamId, sequence, domainstreamrelay.MessageDelta, data)
	return event, nil
}

// Ensure testNormalizer implements EventNormalizer
var _ domainstreamrelay.EventNormalizer = (*testNormalizer)(nil)

func setupTestResolver(t *testing.T) (*StreamResolver, *adapterstreamrelay.InMemoryStreamRepository) {
	// Setup repositories
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	streamRepo := adapterstreamrelay.NewInMemoryStreamRepository()
	eventStore := adapterstreamrelay.NewInMemoryStreamEventStore()
	publisher := adapterstreamrelay.NewInMemoryStreamPublisher()
	normalizer := &testNormalizer{}

	// Create application services
	aiClient := adapteraigateway.NewMockAIStreamClient()
	coordinator := appstreamrelay.NewStreamCoordinator(
		aiClient,
		normalizer,
		eventStore,
		publisher,
		streamRepo,
		chatRepo,
		"test-worker",
	)

	// Create replay service for resolver
	authorizer := adapterstreamrelay.NewTestAuthorizer()
	replayService := appstreamrelay.NewReplayService(
		streamRepo,
		eventStore,
		publisher,
		authorizer,
	)

	// Create resolver with coordinator and streamRepo
	resolver := NewStreamResolver(replayService, chatRepo, coordinator, streamRepo)

	return resolver, streamRepo
}

func TestStreamResolver_CancelStream_Success(t *testing.T) {
	resolver, streamRepo := setupTestResolver(t)

	// Create subject and context
	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create an active stream owned by the user
	stream, _ := domainstreamrelay.NewChatStream("stream_123", "turn_123", "user_123")
	stream.MarkStarted()
	if err := streamRepo.SaveStream(ctx, stream); err != nil {
		t.Fatalf("Failed to save stream: %v", err)
	}

	// Cancel the stream
	cancelled, err := resolver.CancelStream(ctx, "stream_123")
	if err != nil {
		t.Fatalf("CancelStream failed: %v", err)
	}
	if !cancelled {
		t.Error("expected cancelled to be true")
	}

	// Verify stream is cancelled
	loadedStream, err := streamRepo.GetStream(ctx, "stream_123")
	if err != nil {
		t.Fatalf("Failed to load stream: %v", err)
	}
	if loadedStream.Status() != domainstreamrelay.StreamStatusCancelled {
		t.Errorf("expected status cancelled, got %s", loadedStream.Status())
	}
}

func TestStreamResolver_CancelStream_Unauthenticated(t *testing.T) {
	resolver, _ := setupTestResolver(t)
	ctx := context.Background() // No subject

	cancelled, err := resolver.CancelStream(ctx, "stream_123")
	if err != identityaccess.ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
	if cancelled {
		t.Error("expected cancelled to be false")
	}
}

func TestStreamResolver_CancelStream_Unauthorized(t *testing.T) {
	resolver, streamRepo := setupTestResolver(t)

	// Create subject and context
	subject, _ := identityaccess.NewSubject("user_456", "Other User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create a stream owned by user_123
	stream, _ := domainstreamrelay.NewChatStream("stream_123", "turn_123", "user_123")
	if err := streamRepo.SaveStream(ctx, stream); err != nil {
		t.Fatalf("Failed to save stream: %v", err)
	}

	cancelled, err := resolver.CancelStream(ctx, "stream_123")
	if err != identityaccess.ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
	if cancelled {
		t.Error("expected cancelled to be false")
	}
}

func TestStreamResolver_CancelStream_AlreadyTerminal(t *testing.T) {
	resolver, streamRepo := setupTestResolver(t)

	// Create subject and context
	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	// Create an already-terminal stream
	stream, _ := domainstreamrelay.NewChatStream("stream_123", "turn_123", "user_123")
	stream.MarkCompleted()
	if err := streamRepo.SaveStream(ctx, stream); err != nil {
		t.Fatalf("Failed to save stream: %v", err)
	}

	// Cancellation of terminal stream is idempotent:
	// - returns nil error (success)
	// - returns false for cancelled (stream was already terminal)
	cancelled, err := resolver.CancelStream(ctx, "stream_123")
	if err != nil {
		t.Errorf("expected nil error for idempotent cancel, got %v", err)
	}
	if cancelled {
		t.Error("expected cancelled=false for already-terminal stream, got true")
	}
}

func TestStreamResolver_CancelStream_StreamNotFound(t *testing.T) {
	resolver, _ := setupTestResolver(t)

	// Create subject and context
	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	cancelled, err := resolver.CancelStream(ctx, "nonexistent_stream")
	if err == nil {
		t.Error("expected error for nonexistent stream")
	}
	if cancelled {
		t.Error("expected cancelled to be false")
	}
}
