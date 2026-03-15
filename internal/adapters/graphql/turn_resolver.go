// Package graphql provides GraphQL resolvers for the BFF.
package graphql

import (
	"context"

	appconversation "github.com/anthropics/go-sse-example/internal/application/conversation"
	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
	adapterstreamrelay "github.com/anthropics/go-sse-example/internal/adapters/streamrelay"
)

// SubmitChatMessageInput represents the input for submitting a chat message.
type SubmitChatMessageInput struct {
	SessionID       string
	ClientRequestID string
	UserMessage     string
}

// SubmitChatMessagePayload represents the response for submitting a chat message.
type SubmitChatMessagePayload struct {
	TurnID       string
	StreamID     string
	StreamStatus string
}

// TurnResolver handles turn submission GraphQL operations.
type TurnResolver struct {
	submissionService *appstreamrelay.TurnSubmissionService
	createSessionUC    *appconversation.CreateSessionUseCase
}

// NewTurnResolver creates a new TurnResolver.
func NewTurnResolver(
	submissionService *appstreamrelay.TurnSubmissionService,
	createSessionUC *appconversation.CreateSessionUseCase,
) *TurnResolver {
	return &TurnResolver{
		submissionService: submissionService,
		createSessionUC:   createSessionUC,
	}
}

// SubmitChatMessage submits a new chat message or returns the previous result if idempotent.
func (r *TurnResolver) SubmitChatMessage(ctx context.Context, input SubmitChatMessageInput) (*SubmitChatMessagePayload, error) {
	subject, err := RequireSubject(ctx)
	if err != nil {
		return nil, err
	}

	appInput := appstreamrelay.SubmitChatMessageInput{
		SessionID:       input.SessionID,
		ClientRequestID: input.ClientRequestID,
		UserMessage:     input.UserMessage,
	}

	result, err := r.submissionService.SubmitChatMessage(ctx, subject, appInput)
	if err != nil {
		return nil, err
	}

	return &SubmitChatMessagePayload{
		TurnID:       result.TurnID,
		StreamID:     result.StreamID,
		StreamStatus: result.StreamStatus,
	}, nil
}

// Helper to use the in-memory repositories in tests
// Session helpers are in session_resolver.go

// NewInMemoryIdempotencyRepository creates a new in-memory idempotency repository.
func NewInMemoryIdempotencyRepository() *adapterstreamrelay.InMemoryIdempotencyRepository {
	return adapterstreamrelay.NewInMemoryIdempotencyRepository()
}

// NextStreamID generates the next stream ID for testing.
func NextStreamID() string {
	return adapterstreamrelay.NextStreamID()
}
