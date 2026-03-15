// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"
	"testing"

	appconversation "github.com/anthropics/go-sse-example/internal/application/conversation"
	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
	adapterconversation "github.com/anthropics/go-sse-example/internal/adapters/conversation"
	adapterstreamrelay "github.com/anthropics/go-sse-example/internal/adapters/streamrelay"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

func TestTurnResolver_SubmitChatMessage(t *testing.T) {
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	idempotencyRepo := adapterstreamrelay.NewInMemoryIdempotencyRepository()

	submissionService := appstreamrelay.NewTurnSubmissionService(
		chatRepo,
		idempotencyRepo,
		adapterconversation.NextTurnID,
		adapterstreamrelay.NextStreamID,
	)

	// Create a session first
	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	createUC := appconversation.NewCreateSessionUseCase(chatRepo, adapterconversation.NextSessionID)
	session, _ := createUC.CreateSession(ctx, subject, appconversation.CreateSessionInput{Title: "Test Session"})

	resolver := NewTurnResolver(submissionService, createUC)

	input := SubmitChatMessageInput{
		SessionID:       session.SessionID,
		ClientRequestID: "client_req_1",
		UserMessage:     "Hello, AI!",
	}

	result, err := resolver.SubmitChatMessage(ctx, input)
	if err != nil {
		t.Fatalf("SubmitChatMessage failed: %v", err)
	}

	if result.TurnID == "" {
		t.Error("expected non-empty turnId")
	}
	if result.StreamID == "" {
		t.Error("expected non-empty streamId")
	}
	if result.StreamStatus != "pending" {
		t.Errorf("expected status 'pending', got %s", result.StreamStatus)
	}
}

func TestTurnResolver_SubmitChatMessage_Unauthenticated(t *testing.T) {
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	idempotencyRepo := adapterstreamrelay.NewInMemoryIdempotencyRepository()

	submissionService := appstreamrelay.NewTurnSubmissionService(
		chatRepo,
		idempotencyRepo,
		adapterconversation.NextTurnID,
		adapterstreamrelay.NextStreamID,
	)

	createUC := appconversation.NewCreateSessionUseCase(chatRepo, adapterconversation.NextSessionID)
	resolver := NewTurnResolver(submissionService, createUC)

	ctx := context.Background() // No subject

	input := SubmitChatMessageInput{
		SessionID:       "session_abc",
		ClientRequestID: "client_req_1",
		UserMessage:     "Hello",
	}

	_, err := resolver.SubmitChatMessage(ctx, input)
	if err != identityaccess.ErrUnauthenticated {
		t.Errorf("expected ErrUnauthenticated, got %v", err)
	}
}

func TestTurnResolver_SubmitChatMessage_Idempotent(t *testing.T) {
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	idempotencyRepo := adapterstreamrelay.NewInMemoryIdempotencyRepository()

	submissionService := appstreamrelay.NewTurnSubmissionService(
		chatRepo,
		idempotencyRepo,
		adapterconversation.NextTurnID,
		adapterstreamrelay.NextStreamID,
	)

	createUC := appconversation.NewCreateSessionUseCase(chatRepo, adapterconversation.NextSessionID)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	session, _ := createUC.CreateSession(ctx, subject, appconversation.CreateSessionInput{Title: "Test"})

	resolver := NewTurnResolver(submissionService, createUC)

	input := SubmitChatMessageInput{
		SessionID:       session.SessionID,
		ClientRequestID: "client_req_1",
		UserMessage:     "Hello",
	}

	// First submission
	result1, err1 := resolver.SubmitChatMessage(ctx, input)
	if err1 != nil {
		t.Fatalf("First SubmitChatMessage failed: %v", err1)
	}

	// Second submission with same clientRequestId (idempotent)
	result2, err2 := resolver.SubmitChatMessage(ctx, input)
	if err2 != nil {
		t.Fatalf("Second SubmitChatMessage failed: %v", err2)
	}

	// Should return the same turnId and streamId
	if result1.TurnID != result2.TurnID {
		t.Errorf("expected same turnId, got %s and %s", result1.TurnID, result2.TurnID)
	}
	if result1.StreamID != result2.StreamID {
		t.Errorf("expected same streamId, got %s and %s", result1.StreamID, result2.StreamID)
	}
}

func TestTurnResolver_SubmitChatMessage_Unauthorized(t *testing.T) {
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	idempotencyRepo := adapterstreamrelay.NewInMemoryIdempotencyRepository()

	submissionService := appstreamrelay.NewTurnSubmissionService(
		chatRepo,
		idempotencyRepo,
		adapterconversation.NextTurnID,
		adapterstreamrelay.NextStreamID,
	)

	createUC := appconversation.NewCreateSessionUseCase(chatRepo, adapterconversation.NextSessionID)

	// Create a session as user_1
	subject1, _ := identityaccess.NewSubject("user_1", "User 1", []identityaccess.Role{identityaccess.RoleUser})
	ctx1 := WithSubject(context.Background(), subject1)
	session, _ := createUC.CreateSession(ctx1, subject1, appconversation.CreateSessionInput{Title: "User 1's Session"})

	// Try to submit as user_2
	subject2, _ := identityaccess.NewSubject("user_2", "User 2", []identityaccess.Role{identityaccess.RoleUser})
	ctx2 := WithSubject(context.Background(), subject2)

	resolver := NewTurnResolver(submissionService, createUC)

	input := SubmitChatMessageInput{
		SessionID:       session.SessionID,
		ClientRequestID: "client_req_1",
		UserMessage:     "Hello",
	}

	_, err := resolver.SubmitChatMessage(ctx2, input)
	if err != identityaccess.ErrUnauthorized {
		t.Errorf("expected ErrUnauthorized, got %v", err)
	}
}

func TestTurnResolver_SubmitChatMessage_SessionNotFound(t *testing.T) {
	chatRepo := adapterconversation.NewInMemoryChatRepository()
	idempotencyRepo := adapterstreamrelay.NewInMemoryIdempotencyRepository()

	submissionService := appstreamrelay.NewTurnSubmissionService(
		chatRepo,
		idempotencyRepo,
		adapterconversation.NextTurnID,
		adapterstreamrelay.NextStreamID,
	)

	createUC := appconversation.NewCreateSessionUseCase(chatRepo, adapterconversation.NextSessionID)

	subject, _ := identityaccess.NewSubject("user_123", "Test User", []identityaccess.Role{identityaccess.RoleUser})
	ctx := WithSubject(context.Background(), subject)

	resolver := NewTurnResolver(submissionService, createUC)

	input := SubmitChatMessageInput{
		SessionID:       "nonexistent_session",
		ClientRequestID: "client_req_1",
		UserMessage:     "Hello",
	}

	_, err := resolver.SubmitChatMessage(ctx, input)
	if err == nil {
		t.Error("expected error for nonexistent session")
	}
}
