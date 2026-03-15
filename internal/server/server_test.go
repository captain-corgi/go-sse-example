package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/anthropics/go-sse-example/internal/platform/config"
)

// TestIntegration_AuthenticatedMeQuery tests F01-TC06: authenticated query path works end-to-end.
func TestIntegration_AuthenticatedMeQuery(t *testing.T) {
	cfg := config.Config{
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	}

	handler := NewHandler(cfg, nil, nil, nil)

	reqBody := graphQLRequest{Query: `{ me { subjectId displayName roles } }`}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid_user_alice")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp graphQLResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Errors) > 0 {
		t.Errorf("unexpected errors: %v", resp.Errors)
	}

	if resp.Data == nil {
		t.Fatal("expected data in response")
	}

	me := resp.Data.(map[string]any)
	meObj := me["me"].(map[string]any)

	if meObj["subjectId"] != "alice" {
		t.Errorf("expected subjectId alice, got %v", meObj["subjectId"])
	}
	if meObj["displayName"] != "alice" {
		t.Errorf("expected displayName alice, got %v", meObj["displayName"])
	}
	roles := meObj["roles"].([]any)
	if len(roles) != 1 || roles[0] != "user" {
		t.Errorf("expected roles [user], got %v", roles)
	}
}

// TestIntegration_UnauthenticatedMeQuery tests that unauthenticated requests fail.
func TestIntegration_UnauthenticatedMeQuery(t *testing.T) {
	cfg := config.Config{
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	}

	handler := NewHandler(cfg, nil, nil, nil)

	reqBody := graphQLRequest{Query: `{ me { subjectId } }`}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}
}

// TestIntegration_InvalidTokenFails tests that invalid credentials are rejected.
func TestIntegration_InvalidTokenFails(t *testing.T) {
	cfg := config.Config{
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	}

	handler := NewHandler(cfg, nil, nil, nil)

	reqBody := graphQLRequest{Query: `{ me { subjectId } }`}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer invalid_token_xyz")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}

	var resp graphQLResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Errors) == 0 {
		t.Error("expected errors in response")
	}
}

// TestIntegration_RequestIDInResponse tests that X-Request-ID header is set.
func TestIntegration_RequestIDInResponse(t *testing.T) {
	cfg := config.Config{
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	}

	handler := NewHandler(cfg, nil, nil, nil)

	reqBody := graphQLRequest{Query: `{ me { subjectId } }`}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer valid_user_alice")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	requestID := rec.Header().Get("X-Request-ID")
	if requestID == "" {
		t.Error("expected X-Request-ID header in response")
	}
}

// TestIntegration_AuthErrorHasStableCode tests that auth errors use stable codes (F01-US04).
func TestIntegration_AuthErrorHasStableCode(t *testing.T) {
	cfg := config.Config{
		AuthHeader:      "Authorization",
		AuthTokenPrefix: "Bearer ",
	}

	handler := NewHandler(cfg, nil, nil, nil)

	reqBody := graphQLRequest{Query: `{ me { subjectId } }`}
	body, _ := json.Marshal(reqBody)

	// Missing credentials
	req := httptest.NewRequest("POST", "/graphql", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rec.Code)
	}

	var resp graphQLResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(resp.Errors) == 0 {
		t.Fatal("expected errors in response")
	}

	// Error message should be a stable code, not a raw error description
	msg := resp.Errors[0].Message
	if msg == "" {
		t.Error("expected non-empty error message")
	}

	// Verify it contains a stable auth error code
	validCodes := map[string]bool{
		"UNAUTHENTICATED":   true,
		"MISSING_CREDENTIALS": true,
		"INVALID_CREDENTIALS": true,
		"UNAUTHORIZED":       true,
	}
	if !validCodes[msg] {
		t.Errorf("expected stable error code, got: %s", msg)
	}
}

// graphQLRequest represents a GraphQL request body.
type graphQLRequest struct {
	Query string `json:"query"`
}

// graphQLResponse represents a GraphQL response.
type graphQLResponse struct {
	Data   any      `json:"data"`
	Errors []gqlErr `json:"errors,omitempty"`
}

type gqlErr struct {
	Message string `json:"message"`
}
