// Package identityaccess provides adapter implementations for the IdentityAccess bounded context.
package identityaccess

import (
	"context"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

func TestOwnerAuthorizer_CanAccessSession(t *testing.T) {
	tests := []struct {
		name      string
		subject   string
		sessionId string
		wantErr   error
	}{
		{
			name:      "user can access their own session",
			subject:   "user_123",
			sessionId: "session_abc",
			wantErr:   nil, // authorized
		},
		{
			name:      "user cannot access another user's session",
			subject:   "user_456",
			sessionId: "session_abc",
			wantErr:   identityaccess.ErrUnauthorized,
		},
		{
			name:      "admin can access any session",
			subject:   "admin_1",
			sessionId: "session_xyz",
			wantErr:   nil, // admin is authorized
		},
		{
			name:      "service can access any session",
			subject:   "service_1",
			sessionId: "session_xyz",
			wantErr:   nil, // service is authorized
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// For this test, we use a simple mock where the session owner is "user_123"
			// In production, this would query a repository
			authz := NewOwnerAuthorizer()
			subject, _ := identityaccess.NewSubject(tt.subject, "Test User", []identityaccess.Role{identityaccess.RoleUser})
			if tt.subject == "admin_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Admin", []identityaccess.Role{identityaccess.RoleAdmin})
			}
			if tt.subject == "service_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Service", []identityaccess.Role{identityaccess.RoleService})
			}

			err := authz.CanAccessSession(context.Background(), subject, tt.sessionId)
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected authorization, got %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Errorf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestOwnerAuthorizer_CanAccessTurn(t *testing.T) {
	tests := []struct {
		name    string
		subject string
		turnId  string
		wantErr error
	}{
		{
			name:    "user can access their own turn",
			subject: "user_123",
			turnId:  "turn_abc",
			wantErr: nil,
		},
		{
			name:    "user cannot access another user's turn",
			subject: "user_456",
			turnId:  "turn_abc",
			wantErr: identityaccess.ErrUnauthorized,
		},
		{
			name:    "admin can access any turn",
			subject: "admin_1",
			turnId:  "turn_xyz",
			wantErr: nil,
		},
		{
			name:    "service can access any turn",
			subject: "service_1",
			turnId:  "turn_xyz",
			wantErr: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authz := NewOwnerAuthorizer()
			subject, _ := identityaccess.NewSubject(tt.subject, "Test User", []identityaccess.Role{identityaccess.RoleUser})
			if tt.subject == "admin_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Admin", []identityaccess.Role{identityaccess.RoleAdmin})
			}
			if tt.subject == "service_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Service", []identityaccess.Role{identityaccess.RoleService})
			}

			err := authz.CanAccessTurn(context.Background(), subject, tt.turnId)
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected authorization, got %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Errorf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestOwnerAuthorizer_CanAccessStream(t *testing.T) {
	tests := []struct {
		name     string
		subject  string
		streamId string
		wantErr  error
	}{
		{
			name:     "user can access their own stream",
			subject:  "user_123",
			streamId: "stream_abc",
			wantErr:  nil,
		},
		{
			name:     "user cannot access another user's stream",
			subject:  "user_456",
			streamId: "stream_abc",
			wantErr:  identityaccess.ErrUnauthorized,
		},
		{
			name:     "admin can access any stream",
			subject:  "admin_1",
			streamId: "stream_xyz",
			wantErr:  nil,
		},
		{
			name:     "service can access any stream",
			subject:  "service_1",
			streamId: "stream_xyz",
			wantErr:  nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authz := NewOwnerAuthorizer()
			subject, _ := identityaccess.NewSubject(tt.subject, "Test User", []identityaccess.Role{identityaccess.RoleUser})
			if tt.subject == "admin_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Admin", []identityaccess.Role{identityaccess.RoleAdmin})
			}
			if tt.subject == "service_1" {
				subject, _ = identityaccess.NewSubject(tt.subject, "Service", []identityaccess.Role{identityaccess.RoleService})
			}

			err := authz.CanAccessStream(context.Background(), subject, tt.streamId)
			if tt.wantErr == nil && err != nil {
				t.Errorf("expected authorization, got %v", err)
			}
			if tt.wantErr != nil && err != tt.wantErr {
				t.Errorf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}
