package graphql

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/go-sse-example/internal/adapters/identityaccess"
	domainidentityaccess "github.com/anthropics/go-sse-example/internal/domain/identityaccess"
	"github.com/anthropics/go-sse-example/internal/platform/logging"
)

func TestAuthMiddleware_ValidCredential(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject := SubjectFromContext(r.Context())
		if subject == nil {
			t.Fatal("expected subject in context")
		}
		if subject.SubjectID() != "user_123" {
			t.Errorf("expected subjectId user_123, got %s", subject.SubjectID())
		}
		if !subject.HasRole(domainidentityaccess.RoleUser) {
			t.Error("expected user role")
		}

		// Verify logging context has subjectId
		fields := logging.ContextFields(r.Context())
		foundSubjectID := false
		for _, f := range fields {
			if f.Key == "subject_id" {
				foundSubjectID = true
				if f.Value != "user_123" {
					t.Errorf("expected subject_id=user_123, got %v", f.Value)
				}
			}
		}
		if !foundSubjectID {
			t.Error("expected subject_id in logging context")
		}

		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("POST", "/graphql", nil)
	req.Header.Set("Authorization", "Bearer valid_user_user_123")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestAuthMiddleware_MissingCredential(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called for missing credentials")
	}))

	req := httptest.NewRequest("POST", "/graphql", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}

	// Verify response body contains stable error code
	var body map[string]interface{}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	errors, ok := body["errors"].([]interface{})
	if !ok || len(errors) == 0 {
		t.Fatal("expected errors in response")
	}

	firstErr, ok := errors[0].(map[string]interface{})
	if !ok {
		t.Fatal("expected error to be a map")
	}

	message, ok := firstErr["message"].(string)
	if !ok || message == "" {
		t.Error("expected non-empty error message")
	}
}

func TestAuthMiddleware_InvalidCredential(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called for invalid credentials")
	}))

	req := httptest.NewRequest("POST", "/graphql", nil)
	req.Header.Set("Authorization", "Bearer invalid_token")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}
}

func TestAuthMiddleware_CredentialWithoutPrefix(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		subject := SubjectFromContext(r.Context())
		if subject == nil {
			t.Fatal("expected subject in context")
		}
		if subject.SubjectID() != "user_456" {
			t.Errorf("expected subjectId user_456, got %s", subject.SubjectID())
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Token without the "Bearer " prefix should still work (verifier handles prefix stripping)
	req := httptest.NewRequest("POST", "/graphql", nil)
	req.Header.Set("Authorization", "valid_user_user_456")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func TestAuthMiddleware_TokenNotInResponse(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("handler should not be called")
	}))

	secretToken := "my_secret_jwt_token_abc123"
	req := httptest.NewRequest("POST", "/graphql", nil)
	req.Header.Set("Authorization", "Bearer "+secretToken)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Verify the secret token never appears in the response
	body := rec.Body.String()
	if len(body) > 0 {
		if containsToken(body, secretToken) {
			t.Errorf("token should not appear in response body: %s", body)
		}
		if containsToken(body, "my_secret") {
			t.Errorf("token content should not leak in response: %s", body)
		}
	}
}

func TestAuthMiddleware_PreservesExistingRequestID(t *testing.T) {
	verifier := identityaccess.NewStubTokenVerifier()
	middleware := NewAuthMiddleware(AuthMiddlewareConfig{
		Verifier:        verifier,
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	})

	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fields := logging.ContextFields(r.Context())
		if len(fields) != 2 {
			t.Errorf("expected 2 context fields (request_id, subject_id), got %d", len(fields))
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("POST", "/graphql", nil)
	req.Header.Set("Authorization", "Bearer valid_user_user_123")
	// Simulate request ID already set by a previous middleware
	ctx := logging.WithRequestID(req.Context(), "existing-req-id")
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}
}

func containsToken(s, token string) bool {
	return len(s) >= len(token) && stringContains(s, token)
}

func stringContains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
