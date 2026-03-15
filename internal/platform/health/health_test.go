// Package health provides health check endpoints for the service.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLivenessHandler(t *testing.T) {
	handler := NewLivenessHandler()

	req := httptest.NewRequest("GET", "/health/live", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response LivenessResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !response.Alive {
		t.Error("expected alive to be true")
	}
}

func TestReadinessHandler_Ready(t *testing.T) {
	checker := &mockChecker{ready: true}
	handler := NewReadinessHandler(checker)

	req := httptest.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	var response ReadinessResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if !response.Ready {
		t.Error("expected ready to be true")
	}
}

func TestReadinessHandler_NotReady(t *testing.T) {
	checker := &mockChecker{ready: false}
	handler := NewReadinessHandler(checker)

	req := httptest.NewRequest("GET", "/health/ready", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Errorf("expected status 503, got %d", w.Code)
	}

	var response ReadinessResponse
	if err := json.NewDecoder(w.Body).Decode(&response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if response.Ready {
		t.Error("expected ready to be false")
	}
}

func TestMetricsHandler(t *testing.T) {
	handler := NewMetricsHandler()

	req := httptest.NewRequest("GET", "/metrics", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	// Metrics endpoint should return 200
	if w.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", w.Code)
	}

	// Should return content-type text/plain
	contentType := w.Header().Get("Content-Type")
	if contentType != "text/plain" {
		t.Errorf("expected content-type text/plain, got %s", contentType)
	}
}

// mockChecker is a mock implementation of DependencyChecker for testing.
type mockChecker struct {
	ready bool
}

func (m *mockChecker) Check(ctx context.Context) bool {
	return m.ready
}
