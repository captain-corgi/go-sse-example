package identityaccess

import (
	"context"
	"errors"
	"testing"

	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
)

// Test helpers

func mustNewSubject(subjectId, displayName string, roles []identityaccess.Role) *identityaccess.Subject {
	subject, err := identityaccess.NewSubject(subjectId, displayName, roles)
	if err != nil {
		panic(err)
	}
	return subject
}

// F01-TC05: Query.me response contract
func TestMeQueryService_GetMe(t *testing.T) {
	tests := []struct {
		name    string
		subject *identityaccess.Subject
		want    MeView
		wantErr error
	}{
		{
			name:    "valid user subject",
			subject: mustNewSubject("user-123", "Test User", []identityaccess.Role{identityaccess.RoleUser}),
			want: MeView{
				SubjectID:   "user-123",
				DisplayName: "Test User",
				Roles:       []string{"user"},
			},
			wantErr: nil,
		},
		{
			name:    "admin subject with multiple roles",
			subject: mustNewSubject("admin-456", "Admin User", []identityaccess.Role{identityaccess.RoleUser, identityaccess.RoleAdmin}),
			want: MeView{
				SubjectID:   "admin-456",
				DisplayName: "Admin User",
				Roles:       []string{"user", "admin"},
			},
			wantErr: nil,
		},
		{
			name:    "service subject",
			subject: mustNewSubject("svc-789", "Service Account", []identityaccess.Role{identityaccess.RoleService}),
			want: MeView{
				SubjectID:   "svc-789",
				DisplayName: "Service Account",
				Roles:       []string{"service"},
			},
			wantErr: nil,
		},
		{
			name:    "subject with empty display name",
			subject: mustNewSubject("user-no-name", "", []identityaccess.Role{identityaccess.RoleUser}),
			want: MeView{
				SubjectID:   "user-no-name",
				DisplayName: "",
				Roles:       []string{"user"},
			},
			wantErr: nil,
		},
		{
			name:    "subject with no roles",
			subject: mustNewSubject("user-no-roles", "No Roles", []identityaccess.Role{}),
			want: MeView{
				SubjectID:   "user-no-roles",
				DisplayName: "No Roles",
				Roles:       []string{},
			},
			wantErr: nil,
		},
		{
			name:    "nil subject returns unauthenticated error",
			subject: nil,
			want:    MeView{},
			wantErr: identityaccess.ErrUnauthenticated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewMeQueryService()
			got, err := svc.GetMe(context.Background(), tt.subject)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("GetMe() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("GetMe() unexpected error: %v", err)
			}

			if got.SubjectID != tt.want.SubjectID {
				t.Errorf("GetMe().SubjectID = %v, want %v", got.SubjectID, tt.want.SubjectID)
			}

			if got.DisplayName != tt.want.DisplayName {
				t.Errorf("GetMe().DisplayName = %v, want %v", got.DisplayName, tt.want.DisplayName)
			}

			if len(got.Roles) != len(tt.want.Roles) {
				t.Errorf("GetMe().Roles length = %v, want %v", len(got.Roles), len(tt.want.Roles))
			} else {
				for i := range got.Roles {
					if got.Roles[i] != tt.want.Roles[i] {
						t.Errorf("GetMe().Roles[%d] = %v, want %v", i, got.Roles[i], tt.want.Roles[i])
					}
				}
			}
		})
	}
}

// F01-TC03: Owner access policy allows owned resource (behavior tested via mock)
func TestAuthorizationService_CanAccessSession(t *testing.T) {
	tests := []struct {
		name       string
		subject    *identityaccess.Subject
		sessionId  string
		authorize  func(ctx context.Context, subject *identityaccess.Subject, sessionId string) error
		wantErr    error
	}{
		{
			name:      "authorized for owned session",
			subject:   mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			sessionId: "session-123",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
				// Owner access - session belongs to subject
				return nil
			},
			wantErr: nil,
		},
		{
			name:      "unauthorized for foreign session",
			subject:   mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			sessionId: "session-456",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
				return identityaccess.ErrUnauthorized
			},
			wantErr: identityaccess.ErrUnauthorized,
		},
		{
			name:      "admin bypasses owner check (reserved behavior)",
			subject:   mustNewSubject("admin-1", "Admin", []identityaccess.Role{identityaccess.RoleAdmin}),
			sessionId: "session-456",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
				// In v1, even admins don't bypass - owner-first policy
				return identityaccess.ErrUnauthorized
			},
			wantErr: identityaccess.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authz := &mockAuthorizer{authorizeFn: tt.authorize}
			svc := NewAuthorizationService(authz)

			err := svc.CanAccessSession(context.Background(), tt.subject, tt.sessionId)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("CanAccessSession() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("CanAccessSession() unexpected error: %v", err)
			}
		})
	}
}

func TestAuthorizationService_CanAccessTurn(t *testing.T) {
	tests := []struct {
		name      string
		subject   *identityaccess.Subject
		turnId    string
		authorize func(ctx context.Context, subject *identityaccess.Subject, turnId string) error
		wantErr   error
	}{
		{
			name:    "authorized for owned turn",
			subject: mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			turnId:  "turn-123",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
				return nil
			},
			wantErr: nil,
		},
		{
			name:    "unauthorized for foreign turn",
			subject: mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			turnId:  "turn-456",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
				return identityaccess.ErrUnauthorized
			},
			wantErr: identityaccess.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authz := &mockAuthorizer{authorizeFn: func(ctx context.Context, subject *identityaccess.Subject, id string) error {
				return tt.authorize(ctx, subject, tt.turnId)
			}}
			svc := NewAuthorizationService(authz)

			err := svc.CanAccessTurn(context.Background(), tt.subject, tt.turnId)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("CanAccessTurn() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("CanAccessTurn() unexpected error: %v", err)
			}
		})
	}
}

func TestAuthorizationService_CanAccessStream(t *testing.T) {
	tests := []struct {
		name      string
		subject   *identityaccess.Subject
		streamId  string
		authorize func(ctx context.Context, subject *identityaccess.Subject, streamId string) error
		wantErr   error
	}{
		{
			name:     "authorized for owned stream",
			subject:  mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			streamId: "stream-123",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
				return nil
			},
			wantErr: nil,
		},
		{
			name:     "unauthorized for foreign stream",
			subject:  mustNewSubject("user-123", "User", []identityaccess.Role{identityaccess.RoleUser}),
			streamId: "stream-456",
			authorize: func(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
				return identityaccess.ErrUnauthorized
			},
			wantErr: identityaccess.ErrUnauthorized,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			authz := &mockAuthorizer{authorizeFn: func(ctx context.Context, subject *identityaccess.Subject, id string) error {
				return tt.authorize(ctx, subject, tt.streamId)
			}}
			svc := NewAuthorizationService(authz)

			err := svc.CanAccessStream(context.Background(), tt.subject, tt.streamId)

			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf("CanAccessStream() error = %v, wantErr %v", err, tt.wantErr)
				}
			} else if err != nil {
				t.Errorf("CanAccessStream() unexpected error: %v", err)
			}
		})
	}
}

// Mock authorizer for testing

type mockAuthorizer struct {
	authorizeFn func(ctx context.Context, subject *identityaccess.Subject, id string) error
}

func (m *mockAuthorizer) CanAccessSession(ctx context.Context, subject *identityaccess.Subject, sessionId string) error {
	if m.authorizeFn != nil {
		return m.authorizeFn(ctx, subject, sessionId)
	}
	return nil
}

func (m *mockAuthorizer) CanAccessTurn(ctx context.Context, subject *identityaccess.Subject, turnId string) error {
	if m.authorizeFn != nil {
		return m.authorizeFn(ctx, subject, turnId)
	}
	return nil
}

func (m *mockAuthorizer) CanAccessStream(ctx context.Context, subject *identityaccess.Subject, streamId string) error {
	if m.authorizeFn != nil {
		return m.authorizeFn(ctx, subject, streamId)
	}
	return nil
}

// Verify mock implements interface
var _ identityaccess.Authorizer = (*mockAuthorizer)(nil)
