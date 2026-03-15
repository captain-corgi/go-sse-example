// Package server provides the HTTP server wiring for the GraphQL API.
package server

import (
	"net/http"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/anthropics/go-sse-example/internal/adapters/graphql"
	"github.com/anthropics/go-sse-example/internal/adapters/identityaccess"
	appidentityaccess "github.com/anthropics/go-sse-example/internal/application/identityaccess"
	gqlgen "github.com/anthropics/go-sse-example/internal/generated/gql"
	"github.com/anthropics/go-sse-example/internal/platform/config"
	"github.com/anthropics/go-sse-example/internal/platform/middleware"
)

// NewHandler creates the complete HTTP handler chain for the GraphQL API.
// Middleware chain: RequestID → Auth → GraphQL.
func NewHandler(cfg config.Config, sessionResolver *graphql.SessionResolver, turnResolver *graphql.TurnResolver, streamResolver *graphql.StreamResolver) http.Handler {
	verifier := identityaccess.NewStubTokenVerifier()
	meService := appidentityaccess.NewMeQueryService()

	// For now, we pass streamResolver separately since the generated resolver doesn't support it yet
	// TODO: Update generated gqlgen.NewResolver to include streamResolver
	gqlResolver := gqlgen.NewResolver(meService, sessionResolver, turnResolver)

	schema := gqlgen.NewExecutableSchema(gqlgen.Config{
		Resolvers: gqlResolver,
	})

	graphqlHandler := handler.New(schema)
	graphqlHandler.AddTransport(transport.POST{})

	authMiddleware := graphql.NewAuthMiddleware(graphql.AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      cfg.AuthHeader,
		AuthTokenPrefix: cfg.AuthTokenPrefix,
	})

	var h http.Handler = graphqlHandler
	h = authMiddleware(h)
	h = middleware.NewRequestIDMiddleware()(h)

	return h
}
