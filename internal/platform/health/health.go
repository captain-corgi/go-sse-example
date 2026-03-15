// Package health provides health check endpoints for the service.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// LivenessResponse is the response for the liveness endpoint.
type LivenessResponse struct {
	Alive bool `json:"alive"`
}

// ReadinessResponse is the response for the readiness endpoint.
type ReadinessResponse struct {
	Ready bool `json:"ready"`
}

// DependencyChecker checks if a dependency is ready.
type DependencyChecker interface {
	// Check returns true if the dependency is ready.
	Check(ctx context.Context) bool
}

// LivenessHandler returns an http.Handler that reports liveness.
// Liveness is simple: if the handler responds, the service is alive.
// This endpoint should not depend on any external services.
func NewLivenessHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(LivenessResponse{Alive: true})
	})
}

// ReadinessHandler returns an http.Handler that reports readiness.
// Readiness checks if all required dependencies are available.
func NewReadinessHandler(checker DependencyChecker) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		ready := true
		if checker != nil {
			ready = checker.Check(ctx)
		}

		w.Header().Set("Content-Type", "application/json")
		if ready {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		json.NewEncoder(w).Encode(ReadinessResponse{Ready: ready})
	})
}

// CompositeChecker combines multiple dependency checkers.
type CompositeChecker struct {
	checkers []DependencyChecker
}

// NewCompositeChecker creates a new CompositeChecker.
func NewCompositeChecker(checkers ...DependencyChecker) *CompositeChecker {
	return &CompositeChecker{
		checkers: checkers,
	}
}

// Check returns true only if all checkers return true.
func (c *CompositeChecker) Check(ctx context.Context) bool {
	for _, checker := range c.checkers {
		if !checker.Check(ctx) {
			return false
		}
	}
	return true
}

// MetricsHandler returns an http.Handler that exposes metrics.
// This is a placeholder implementation that returns a simple metrics text.
// In production, this would integrate with a metrics library like Prometheus.
func NewMetricsHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("# Metrics placeholder\n"))
	})
}

// RequestCounter is a simple counter for HTTP requests.
// This is a basic metrics implementation for v1.
type RequestCounter struct {
	total atomic.Int64
}

// Increment increments the request counter.
func (r *RequestCounter) Increment() {
	r.total.Add(1)
}

// Count returns the current count.
func (r *RequestCounter) Count() int64 {
	return r.total.Load()
}

// StreamCounter tracks active stream counts.
type StreamCounter struct {
	active atomic.Int64
}

// Increment increments the active stream counter.
func (s *StreamCounter) Increment() {
	s.active.Add(1)
}

// Decrement decrements the active stream counter.
func (s *StreamCounter) Decrement() {
	s.active.Add(-1)
}

// Count returns the current active stream count.
func (s *StreamCounter) Count() int64 {
	return s.active.Load()
}
