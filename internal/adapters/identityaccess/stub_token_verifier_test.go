// Package identityaccess provides adapter implementations for the IdentityAccess bounded context.
package identityaccess

import (
	"context"
	"strings"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

func TestStubTokenVerifier_Verify(t *testing.T) {
	tests := []struct {
		name       string
		credential string
		wantErr    error
		check      func(*testing.T, *identityaccess.TokenClaims, error)
	}{
		{
			name:       "valid user token returns subject claims",
			credential: "valid_user_user_123",
			wantErr:    nil,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if claims.SubjectID != "user_123" {
					t.Errorf("expected subjectId user_123, got %s", claims.SubjectID)
				}
				if len(claims.Roles) != 1 || claims.Roles[0] != identityaccess.RoleUser {
					t.Errorf("expected single user role, got %v", claims.Roles)
				}
			},
		},
		{
			name:       "valid admin token returns subject claims with admin role",
			credential: "valid_admin_admin_456",
			wantErr:    nil,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}
				if claims.SubjectID != "admin_456" {
					t.Errorf("expected subjectId admin_456, got %s", claims.SubjectID)
				}
				if len(claims.Roles) != 1 || claims.Roles[0] != identityaccess.RoleAdmin {
					t.Errorf("expected single admin role, got %v", claims.Roles)
				}
			},
		},
		{
			name:       "empty credential returns ErrMissingCredentials",
			credential: "",
			wantErr:    identityaccess.ErrMissingCredentials,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != identityaccess.ErrMissingCredentials {
					t.Errorf("expected ErrMissingCredentials, got %v", err)
				}
			},
		},
		{
			name:       "whitespace-only credential returns ErrMissingCredentials",
			credential: "   ",
			wantErr:    identityaccess.ErrMissingCredentials,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != identityaccess.ErrMissingCredentials {
					t.Errorf("expected ErrMissingCredentials, got %v", err)
				}
			},
		},
		{
			name:       "invalid token format returns ErrInvalidCredentials",
			credential: "invalid_token",
			wantErr:    identityaccess.ErrInvalidCredentials,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != identityaccess.ErrInvalidCredentials {
					t.Errorf("expected ErrInvalidCredentials, got %v", err)
				}
			},
		},
		{
			name:       "expired token format returns ErrInvalidCredentials",
			credential: "expired_token_123",
			wantErr:    identityaccess.ErrInvalidCredentials,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != identityaccess.ErrInvalidCredentials {
					t.Errorf("expected ErrInvalidCredentials, got %v", err)
				}
			},
		},
		{
			name:       "malformed signature token returns ErrInvalidCredentials",
			credential: "bad_signature_token_123",
			wantErr:    identityaccess.ErrInvalidCredentials,
			check: func(t *testing.T, claims *identityaccess.TokenClaims, err error) {
				if err != identityaccess.ErrInvalidCredentials {
					t.Errorf("expected ErrInvalidCredentials, got %v", err)
				}
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := NewStubTokenVerifier()
			claims, err := verifier.Verify(context.Background(), tt.credential)
			if tt.check != nil {
				tt.check(t, claims, err)
			}
		})
	}
}

func TestStubTokenVerifier_Verify_DisplayName(t *testing.T) {
	tests := []struct {
		name             string
		credential       string
		expectedSubject  string
		expectedName     string
	}{
		{
			name:         "user token has display name",
			credential:   "valid_user_alice",
			expectedName: "alice",
		},
		{
			name:         "admin token has display name",
			credential:   "valid_admin_bob",
			expectedName: "bob",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := NewStubTokenVerifier()
			claims, err := verifier.Verify(context.Background(), tt.credential)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if claims.DisplayName != tt.expectedName {
				t.Errorf("expected display name %s, got %s", tt.expectedName, claims.DisplayName)
			}
		})
	}
}

func TestStubTokenVerifier_TokenExtraction(t *testing.T) {
	// Test that tokens with the "valid_*" prefix are parsed correctly
	// Format: valid_{role}_{id} -> subjectId={id}, role={role}
	tests := []struct {
		name         string
		token        string
		expectedID   string
		expectedRole identityaccess.Role
	}{
		{
			name:         "user token parsed correctly",
			token:        "valid_user_test_user_1",
			expectedID:   "test_user_1",
			expectedRole: identityaccess.RoleUser,
		},
		{
			name:         "admin token parsed correctly",
			token:        "valid_admin_test_admin_1",
			expectedID:   "test_admin_1",
			expectedRole: identityaccess.RoleAdmin,
		},
		{
			name:         "service token parsed correctly",
			token:        "valid_service_test_service_1",
			expectedID:   "test_service_1",
			expectedRole: identityaccess.RoleService,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			verifier := NewStubTokenVerifier()
			claims, err := verifier.Verify(context.Background(), tt.token)
			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if claims.SubjectID != tt.expectedID {
				t.Errorf("expected subjectId %s, got %s", tt.expectedID, claims.SubjectID)
			}
			if len(claims.Roles) != 1 {
				t.Fatalf("expected 1 role, got %d", len(claims.Roles))
			}
			if claims.Roles[0] != tt.expectedRole {
				t.Errorf("expected role %s, got %s", tt.expectedRole, claims.Roles[0])
			}
		})
	}
}

// Test that credentials with "Bearer " prefix work
func TestStubTokenVerifier_BearerPrefix(t *testing.T) {
	verifier := NewStubTokenVerifier()

	// Without Bearer prefix
	claims1, err1 := verifier.Verify(context.Background(), "valid_user_user_123")
	if err1 != nil {
		t.Fatalf("expected no error without Bearer, got %v", err1)
	}

	// With Bearer prefix - should also work
	claims2, err2 := verifier.Verify(context.Background(), "Bearer valid_user_user_123")
	if err2 != nil {
		t.Fatalf("expected no error with Bearer, got %v", err2)
	}

	// Both should return same claims
	if claims1.SubjectID != claims2.SubjectID {
		t.Errorf("Bearer prefix should not affect parsing: got %s and %s", claims1.SubjectID, claims2.SubjectID)
	}
}

// Test that tokens never appear in error messages
func TestStubTokenVerifier_TokenNotInErrors(t *testing.T) {
	verifier := NewStubTokenVerifier()
	token := "secret_token_abc"

	_, err := verifier.Verify(context.Background(), token)
	if err == nil {
		t.Fatal("expected error for invalid token")
	}

	errStr := err.Error()
	if strings.Contains(errStr, token) {
		t.Errorf("token should not appear in error message: %s", errStr)
	}
	if strings.Contains(errStr, "secret") {
		t.Errorf("token content should not leak in error: %s", errStr)
	}
}
