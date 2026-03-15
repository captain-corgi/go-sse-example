package gql

// THIS CODE WILL BE UPDATED WITH SCHEMA CHANGES. PREVIOUS IMPLEMENTATION FOR SCHEMA CHANGES WILL BE KEPT IN THE COMMENT SECTION. IMPLEMENTATION FOR UNCHANGED SCHEMA WILL BE KEPT.

import (
	"context"
	"errors"

	"github.com/anthropics/go-sse-example/internal/adapters/graphql"
	appidentityaccess "github.com/anthropics/go-sse-example/internal/application/identityaccess"
	"github.com/anthropics/go-sse-example/internal/generated/gql/model"
)

// Resolver implements the generated ResolverRoot interface.
// It delegates to existing resolver implementations.
type Resolver struct {
	queryResolver    *graphql.QueryResolver
	sessionResolver  *graphql.SessionResolver
	turnResolver     *graphql.TurnResolver
}

// NewResolver creates a new Resolver with the given dependencies.
func NewResolver(
	meService *appidentityaccess.MeQueryService,
	sessionResolver *graphql.SessionResolver,
	turnResolver *graphql.TurnResolver,
) *Resolver {
	return &Resolver{
		queryResolver:   graphql.NewQueryResolver(meService),
		sessionResolver: sessionResolver,
		turnResolver:    turnResolver,
	}
}

// CreateChatSession is the resolver for the createChatSession field.
func (r *mutationResolver) CreateChatSession(ctx context.Context, input model.CreateChatSessionInput) (*model.CreateChatSessionPayload, error) {
	if r.Resolver.sessionResolver == nil {
		return nil, errors.New("not implemented: createChatSession")
	}

	gqlInput := graphql.CreateChatSessionInput{
		Title: func() string {
			if input.Title != nil {
				return *input.Title
			}
			return ""
		}(),
	}

	payload, err := r.Resolver.sessionResolver.CreateChatSession(ctx, gqlInput)
	if err != nil {
		return nil, err
	}

	return &model.CreateChatSessionPayload{
		Session: mapSessionDetailToModel(payload.Session),
		Cursor:  payload.Cursor,
	}, nil
}

// SubmitChatMessage is the resolver for the submitChatMessage field.
func (r *mutationResolver) SubmitChatMessage(ctx context.Context, input model.SubmitChatMessageInput) (*model.SubmitChatMessagePayload, error) {
	if r.Resolver.turnResolver == nil {
		return nil, errors.New("not implemented: submitChatMessage")
	}

	gqlInput := graphql.SubmitChatMessageInput{
		SessionID:       input.SessionID,
		ClientRequestID: input.ClientRequestID,
		UserMessage:     input.UserMessage,
	}

	payload, err := r.Resolver.turnResolver.SubmitChatMessage(ctx, gqlInput)
	if err != nil {
		return nil, err
	}

	return &model.SubmitChatMessagePayload{
		TurnID:       payload.TurnID,
		StreamID:     payload.StreamID,
		StreamStatus: payload.StreamStatus,
	}, nil
}

// Me is the resolver for the me field.
func (r *queryResolver) Me(ctx context.Context) (*model.Me, error) {
	if r.Resolver.queryResolver == nil {
		return nil, errors.New("not implemented: me")
	}

	// Extract subject from context (set by auth middleware)
	subject := graphql.SubjectFromContext(ctx)
	if subject == nil {
		return nil, errors.New("unauthenticated")
	}

	// Delegate to the existing query resolver via MeQueryService
	meService := appidentityaccess.NewMeQueryService()
	view, err := meService.GetMe(ctx, subject)
	if err != nil {
		return nil, err
	}

	return &model.Me{
		SubjectID:   view.SubjectID,
		DisplayName: view.DisplayName,
		Roles:       view.Roles,
	}, nil
}

// ChatSessions is the resolver for the chatSessions field.
func (r *queryResolver) ChatSessions(ctx context.Context, after *string, limit *int) ([]*model.ChatSession, error) {
	if r.Resolver.sessionResolver == nil {
		return nil, errors.New("not implemented: chatSessions")
	}

	sessions, _, err := r.Resolver.sessionResolver.ChatSessions(ctx, after, limit)
	if err != nil {
		return nil, err
	}

	result := make([]*model.ChatSession, len(sessions))
	for i, s := range sessions {
		result[i] = mapSessionToModel(s)
	}
	return result, nil
}

// ChatSession is the resolver for the chatSession field.
func (r *queryResolver) ChatSession(ctx context.Context, sessionID string) (*model.ChatSessionDetail, error) {
	if r.Resolver.sessionResolver == nil {
		return nil, errors.New("not implemented: chatSession")
	}

	detail, err := r.Resolver.sessionResolver.ChatSession(ctx, sessionID)
	if err != nil {
		return nil, err
	}

	return mapSessionDetailToModel(detail), nil
}

// Empty is the resolver for the _empty field.
func (r *subscriptionResolver) Empty(ctx context.Context) (<-chan *string, error) {
	return nil, errors.New("not implemented: subscriptions")
}

// Mutation returns MutationResolver implementation.
func (r *Resolver) Mutation() MutationResolver { return &mutationResolver{r} }

// Query returns QueryResolver implementation.
func (r *Resolver) Query() QueryResolver { return &queryResolver{r} }

// Subscription returns SubscriptionResolver implementation.
func (r *Resolver) Subscription() SubscriptionResolver { return &subscriptionResolver{r} }

type mutationResolver struct{ *Resolver }
type queryResolver struct{ *Resolver }
type subscriptionResolver struct{ *Resolver }

// Mapping helpers: convert existing GraphQL types to generated model types.

func mapSessionToModel(s *graphql.ChatSession) *model.ChatSession {
	return &model.ChatSession{
		SessionID:  s.SessionID,
		Title:      s.Title,
		Status:     s.Status,
		CreatedAt:  s.CreatedAt,
		UpdatedAt:  s.UpdatedAt,
		TurnCount:  s.TurnCount,
		LastTurnAt: s.LastTurnAt,
	}
}

func mapSessionDetailToModel(d *graphql.ChatSessionDetail) *model.ChatSessionDetail {
	turns := make([]*model.ChatTurn, len(d.Turns))
	for i, t := range d.Turns {
		turns[i] = &model.ChatTurn{
			TurnID:          t.TurnID,
			UserMessage:     t.UserMessage,
			Status:          t.Status,
			CreatedAt:       t.CreatedAt,
			CompletedAt:     t.CompletedAt,
			StreamID:        strPtr(t.StreamID),
			TerminalOutcome: strPtr(t.TerminalOutcome),
		}
	}

	return &model.ChatSessionDetail{
		SessionID: d.SessionID,
		Title:     d.Title,
		Status:    d.Status,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		TurnCount: d.TurnCount,
		Turns:     turns,
	}
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
