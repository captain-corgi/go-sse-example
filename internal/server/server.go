// Package server provides the HTTP server wiring for the GraphQL API.
package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/anthropics/go-sse-example/internal/adapters/graphql"
	"github.com/anthropics/go-sse-example/internal/adapters/identityaccess"
	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
	appidentityaccess "github.com/anthropics/go-sse-example/internal/application/identityaccess"
	gqlgen "github.com/anthropics/go-sse-example/internal/generated/gql"
	"github.com/anthropics/go-sse-example/internal/platform/config"
	"github.com/anthropics/go-sse-example/internal/platform/health"
	"github.com/anthropics/go-sse-example/internal/platform/metrics"
	"github.com/anthropics/go-sse-example/internal/platform/middleware"
)

// Dependencies holds the required dependencies for the server.
type Dependencies struct {
	SessionResolver      *graphql.SessionResolver
	TurnResolver         *graphql.TurnResolver
	StreamResolver       *graphql.StreamResolver
	ShutdownCoordinator  *appstreamrelay.ShutdownCoordinator
	MetricsEmitter       interface{} // F07: Can be *metrics.MetricsEmitter or nil
	DependencyChecker    health.DependencyChecker // F07: Optional readiness checker
}

// Server wraps the HTTP server with graceful shutdown support.
type Server struct {
	server         *http.Server
	handler        http.Handler
	shutdownCoord  *appstreamrelay.ShutdownCoordinator
	cfg            config.Config
	shutdownTimeout time.Duration
}

// NewServer creates a new Server with all routes configured.
func NewServer(cfg config.Config, deps Dependencies) *Server {
	verifier := identityaccess.NewStubTokenVerifier()
	meService := appidentityaccess.NewMeQueryService()

	// GraphQL resolver setup
	gqlResolver := gqlgen.NewResolver(meService, deps.SessionResolver, deps.TurnResolver)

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

	loggingMiddleware := middleware.NewLoggingMiddleware()

	// Build middleware chain: Logging → RequestID → Auth → GraphQL
	var graphQLHandler http.Handler = graphqlHandler
	graphQLHandler = authMiddleware(graphQLHandler)
	graphQLHandler = middleware.NewRequestIDMiddleware()(graphQLHandler)
	graphQLHandler = loggingMiddleware.Handler(graphQLHandler)

	// Build main handler with health endpoints
	mux := http.NewServeMux()

	// Health endpoints
	mux.Handle("/health/live", health.NewLivenessHandler())

	// Readiness endpoint - use dependency checker if provided
	mux.Handle("/health/ready", health.NewReadinessHandler(deps.DependencyChecker))

	// Metrics endpoint - use MetricsEmitter if provided, otherwise use placeholder
	if emitter, ok := deps.MetricsEmitter.(*metrics.MetricsEmitter); ok && emitter != nil {
		mux.Handle("/metrics", emitter.PrometheusHandler())
	} else {
		mux.Handle("/metrics", health.NewMetricsHandler())
	}

	// GraphQL endpoint
	mux.Handle("/graphql", graphQLHandler)

	// Fallback for GraphQL playground at root
	mux.Handle("/", graphQLHandler)

	return &Server{
		handler:        mux,
		shutdownCoord:  deps.ShutdownCoordinator,
		cfg:            cfg,
		shutdownTimeout: time.Duration(cfg.StreamShutdownTimeout) * time.Second,
	}
}

// Start starts the HTTP server and blocks until the server is shut down.
// It handles shutdown signals (SIGINT, SIGTERM) and performs graceful shutdown.
func (s *Server) Start() error {
	s.server = &http.Server{
		Addr:         ":" + s.cfg.Port,
		Handler:      s.handler,
		ReadTimeout:  time.Duration(s.cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(s.cfg.WriteTimeout) * time.Second,
	}

	// Start server in a goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := s.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errChan <- err
		}
	}()

	// Wait for shutdown signal
	select {
	case err := <-errChan:
		return err
	case <-s.shutdownSignal():
		// Shutdown initiated
	}

	// Perform graceful shutdown
	return s.shutdown()
}

// shutdown performs graceful shutdown of the server.
func (s *Server) shutdown() error {
	// Signal shutdown coordinator to stop accepting new work
	if s.shutdownCoord != nil {
		s.shutdownCoord.InitiateShutdown()
	}

	// Create context with timeout for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	// Shutdown server
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}

	// Wait for shutdown coordinator to complete draining
	if s.shutdownCoord != nil {
		s.shutdownCoord.Wait(context.Background())
	}

	return nil
}

// shutdownSignal waits for SIGINT or SIGTERM signals.
func (s *Server) shutdownSignal() chan struct{} {
	sigChan := make(chan struct{}, 1)

	go func() {
		shutdownSignals := make(chan os.Signal, 2)
		signal.Notify(shutdownSignals, syscall.SIGINT, syscall.SIGTERM)
		<-shutdownSignals
		close(sigChan)
	}()

	return sigChan
}

// NewHandler creates the complete HTTP handler chain for the GraphQL API.
// This is a compatibility function for existing code.
// Middleware chain: RequestID → Auth → GraphQL.
//
// Deprecated: Use NewServer instead for full server lifecycle management.
func NewHandler(cfg config.Config, sessionResolver *graphql.SessionResolver, turnResolver *graphql.TurnResolver, streamResolver *graphql.StreamResolver) http.Handler {
	deps := Dependencies{
		SessionResolver: sessionResolver,
		TurnResolver:    turnResolver,
		StreamResolver:  streamResolver,
	}
	srv := NewServer(cfg, deps)
	return srv.handler
}
