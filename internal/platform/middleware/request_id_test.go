package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/go-sse-example/internal/platform/logging"
)

func TestRequestIDMiddleware_GeneratesID(t *testing.T) {
	middleware := NewRequestIDMiddleware()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := logging.ContextFields(r.Context())
		if len(fields) != 1 {
			t.Fatalf("expected 1 context field, got %d", len(fields))
		}
		if fields[0].Key != "request_id" {
			t.Errorf("expected key request_id, got %s", fields[0].Key)
		}
		if fields[0].Value == "" {
			t.Error("expected non-empty request ID")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/graphql", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestRequestIDMiddleware_PreservesExistingID(t *testing.T) {
	middleware := NewRequestIDMiddleware()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := logging.ContextFields(r.Context())
		if len(fields) != 1 {
			t.Fatalf("expected 1 context field, got %d", len(fields))
		}
		if fields[0].Value != "existing-req-id" {
			t.Errorf("expected request_id to be preserved, got %v", fields[0].Value)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/graphql", nil)
	ctx := logging.WithRequestID(req.Context(), "existing-req-id")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestRequestIDMiddleware_UniqueIDs(t *testing.T) {
	middleware := NewRequestIDMiddleware()

	var ids []string
	for i := 0; i < 100; i++ {
		handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			fields := logging.ContextFields(r.Context())
			if len(fields) != 1 {
				t.Fatal("expected 1 context field")
			}
			ids = append(ids, fields[0].Value.(string))
			w.WriteHeader(http.StatusOK)
		}))

		req := httptest.NewRequest("GET", "/graphql", nil)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
	}

	// Check that all IDs are unique
	seen := make(map[string]bool)
	for _, id := range ids {
		if seen[id] {
			t.Errorf("duplicate request ID generated: %s", id)
		}
		seen[id] = true
	}
}

func TestRequestIDMiddleware_SetsResponseHeader(t *testing.T) {
	middleware := NewRequestIDMiddleware()

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/graphql", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	requestID := rec.Header().Get("X-Request-ID")
	if requestID == "" {
		t.Error("expected X-Request-ID response header")
	}
}
