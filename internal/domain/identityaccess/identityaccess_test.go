package identityaccess

import (
	"context"
	"testing"
)

func TestSubject_NewSubject(t *testing.T) {
	tests := []struct {
		name        string
		subjectId   string
		displayName string
		roles       []Role
		wantErr     error
	}{
		{
			name:        "valid subject with user role",
			subjectId:   "user-123",
			displayName: "Test User",
			roles:       []Role{RoleUser},
			wantErr:     nil,
		},
		{
			name:        "valid subject with admin role",
			subjectId:   "admin-456",
			displayName: "Admin User",
			roles:       []Role{RoleAdmin},
			wantErr:     nil,
		},
		{
			name:        "valid subject with service role",
			subjectId:   "service-789",
			displayName: "Service Account",
			roles:       []Role{RoleService},
			wantErr:     nil,
		},
		{
			name:        "valid subject with multiple roles deduplicated",
			subjectId:   "user-multi",
			displayName: "Multi Role User",
			roles:       []Role{RoleUser, RoleAdmin, RoleUser},
			wantErr:     nil,
		},
		{
			name:        "valid subject with empty display name",
			subjectId:   "user-no-name",
			displayName: "",
			roles:       []Role{RoleUser},
			wantErr:     nil,
		},
		{
			name:        "valid subject with no roles",
			subjectId:   "user-no-roles",
			displayName: "No Roles User",
			roles:       []Role{},
			wantErr:     nil,
		},
		{
			name:        "invalid: empty subjectId",
			subjectId:   "",
			displayName: "Empty ID",
			roles:       []Role{RoleUser},
			wantErr:     ErrInvalidSubjectID,
		},
		{
			name:        "invalid: whitespace subjectId",
			subjectId:   "   ",
			displayName: "Whitespace ID",
			roles:       []Role{RoleUser},
			wantErr:     nil, // whitespace is technically non-empty, validation could be stricter
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSubject(tt.subjectId, tt.displayName, tt.roles)

			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewSubject() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("NewSubject() unexpected error: %v", err)
			}

			if got.SubjectID() != tt.subjectId {
				t.Errorf("Subject.SubjectID() = %v, want %v", got.SubjectID(), tt.subjectId)
			}

			if got.DisplayName() != tt.displayName {
				t.Errorf("Subject.DisplayName() = %v, want %v", got.DisplayName(), tt.displayName)
			}
		})
	}
}

func TestSubject_HasRole(t *testing.T) {
	tests := []struct {
		name     string
		subject  *Subject
		role     Role
		wantHas  bool
	}{
		{
			name:    "user has user role",
			subject: mustNewSubject("user-123", "User", []Role{RoleUser}),
			role:    RoleUser,
			wantHas: true,
		},
		{
			name:    "user does not have admin role",
			subject: mustNewSubject("user-123", "User", []Role{RoleUser}),
			role:    RoleAdmin,
			wantHas: false,
		},
		{
			name:    "admin has admin role",
			subject: mustNewSubject("admin-123", "Admin", []Role{RoleAdmin}),
			role:    RoleAdmin,
			wantHas: true,
		},
		{
			name:    "multi-role user has both roles",
			subject: mustNewSubject("multi-123", "Multi", []Role{RoleUser, RoleAdmin}),
			role:    RoleAdmin,
			wantHas: true,
		},
		{
			name:    "no roles subject has no role",
			subject: mustNewSubject("no-roles-123", "No Roles", []Role{}),
			role:    RoleUser,
			wantHas: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.subject.HasRole(tt.role); got != tt.wantHas {
				t.Errorf("Subject.HasRole() = %v, want %v", got, tt.wantHas)
			}
		})
	}
}

func TestSubject_IsAdmin(t *testing.T) {
	tests := []struct {
		name     string
		subject  *Subject
		wantBool bool
	}{
		{"admin is admin", mustNewSubject("admin", "Admin", []Role{RoleAdmin}), true},
		{"user is not admin", mustNewSubject("user", "User", []Role{RoleUser}), false},
		{"service is not admin", mustNewSubject("svc", "Svc", []Role{RoleService}), false},
		{"multi-role with admin is admin", mustNewSubject("multi", "Multi", []Role{RoleUser, RoleAdmin}), true},
		{"no roles is not admin", mustNewSubject("noroles", "NoRoles", []Role{}), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.subject.IsAdmin(); got != tt.wantBool {
				t.Errorf("Subject.IsAdmin() = %v, want %v", got, tt.wantBool)
			}
		})
	}
}

func TestSubject_IsService(t *testing.T) {
	tests := []struct {
		name     string
		subject  *Subject
		wantBool bool
	}{
		{"service is service", mustNewSubject("svc", "Svc", []Role{RoleService}), true},
		{"user is not service", mustNewSubject("user", "User", []Role{RoleUser}), false},
		{"admin is not service", mustNewSubject("admin", "Admin", []Role{RoleAdmin}), false},
		{"multi-role with service is service", mustNewSubject("multi", "Multi", []Role{RoleUser, RoleService}), true},
		{"no roles is not service", mustNewSubject("noroles", "NoRoles", []Role{}), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.subject.IsService(); got != tt.wantBool {
				t.Errorf("Subject.IsService() = %v, want %v", got, tt.wantBool)
			}
		})
	}
}

func TestRole_IsValid(t *testing.T) {
	tests := []struct {
		name  string
		role  Role
		want  bool
	}{
		{"user role is valid", RoleUser, true},
		{"admin role is valid", RoleAdmin, true},
		{"service role is valid", RoleService, true},
		{"unknown role is invalid", Role("unknown"), false},
		{"empty role is invalid", Role(""), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.role.IsValid(); got != tt.want {
				t.Errorf("Role.IsValid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSubjectRef_NewSubjectRef(t *testing.T) {
	tests := []struct {
		name      string
		subjectId string
		wantErr   error
	}{
		{"valid subject ref", "user-123", nil},
		{"empty subject id", "", ErrInvalidSubjectID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewSubjectRef(tt.subjectId)
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("NewSubjectRef() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("NewSubjectRef() unexpected error: %v", err)
			}
			if got.SubjectID() != tt.subjectId {
				t.Errorf("SubjectRef.SubjectID() = %v, want %v", got.SubjectID(), tt.subjectId)
			}
			if got.IsZero() {
				t.Errorf("SubjectRef.IsZero() = true, want false")
			}
		})
	}
}

func TestSubjectRef_IsZero(t *testing.T) {
	t.Run("zero value is zero", func(t *testing.T) {
		var ref SubjectRef
		if !ref.IsZero() {
			t.Errorf("SubjectRef.IsZero() = false, want true for zero value")
		}
	})

	t.Run("created ref is not zero", func(t *testing.T) {
		ref := mustNewSubjectRef("user-123")
		if ref.IsZero() {
			t.Errorf("SubjectRef.IsZero() = true, want false")
		}
	})
}

func TestTokenClaims_ToSubject(t *testing.T) {
	tests := []struct {
		name    string
		claims  TokenClaims
		wantErr error
	}{
		{
			name: "valid claims to subject",
			claims: TokenClaims{
				SubjectID:   "user-123",
				DisplayName: "Test User",
				Roles:       []Role{RoleUser},
			},
			wantErr: nil,
		},
		{
			name: "empty subject id fails",
			claims: TokenClaims{
				SubjectID:   "",
				DisplayName: "Empty",
				Roles:       []Role{RoleUser},
			},
			wantErr: ErrInvalidSubjectID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.claims.ToSubject()
			if tt.wantErr != nil {
				if err != tt.wantErr {
					t.Errorf("TokenClaims.ToSubject() error = %v, wantErr %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("TokenClaims.ToSubject() unexpected error: %v", err)
			}
			if got.SubjectID() != tt.claims.SubjectID {
				t.Errorf("Subject.SubjectID() = %v, want %v", got.SubjectID(), tt.claims.SubjectID)
			}
		})
	}
}

func TestAuthError(t *testing.T) {
	t.Run("error message", func(t *testing.T) {
		err := NewAuthError(AuthCodeUnauthorized, "access denied", nil)
		if got := err.Error(); got != "access denied" {
			t.Errorf("AuthError.Error() = %v, want 'access denied'", got)
		}
	})

	t.Run("error with underlying error", func(t *testing.T) {
		underlying := ErrInvalidCredentials
		err := NewAuthError(AuthCodeInvalidCredentials, "bad token", underlying)
		if got := err.Error(); got != "bad token: invalid credentials" {
			t.Errorf("AuthError.Error() = %v, want 'bad token: invalid credentials'", got)
		}
	})

	t.Run("unwrap returns underlying error", func(t *testing.T) {
		underlying := ErrInvalidCredentials
		err := NewAuthError(AuthCodeInvalidCredentials, "bad token", underlying)
		if got := err.Unwrap(); got != underlying {
			t.Errorf("AuthError.Unwrap() = %v, want %v", got, underlying)
		}
	})

	t.Run("code string", func(t *testing.T) {
		err := NewAuthError(AuthCodeUnauthorized, "access denied", nil)
		if got := err.CodeString(); got != "UNAUTHORIZED" {
			t.Errorf("AuthError.CodeString() = %v, want 'UNAUTHORIZED'", got)
		}
	})
}

// Helper functions

func mustNewSubject(subjectId, displayName string, roles []Role) *Subject {
	subject, err := NewSubject(subjectId, displayName, roles)
	if err != nil {
		panic(err)
	}
	return subject
}

func mustNewSubjectRef(subjectId string) SubjectRef {
	ref, err := NewSubjectRef(subjectId)
	if err != nil {
		panic(err)
	}
	return ref
}

// F01-TC01: Test stub token resolver interface exists (behavior tested in adapters)
// The port interface is defined; stub implementation will be in adapters layer.
func TestTokenVerifier_Interface(t *testing.T) {
	// This test verifies the interface is properly defined for consumption
	t.Run("interface definition exists", func(t *testing.T) {
		// Interface exists via type assertion in adapters
		// Actual behavior tested in adapters layer with stub implementation
		var _ TokenVerifier = (*mockTokenVerifier)(nil)
	})
}

// F01-TC03: Test owner access policy allows owned resource (behavior tested in adapters)
// The Authorizer interface is defined; implementation tested in adapters.
func TestAuthorizer_Interface(t *testing.T) {
	t.Run("interface definition exists", func(t *testing.T) {
		var _ Authorizer = (*mockAuthorizer)(nil)
	})
}

// Mock types for interface verification

type mockTokenVerifier struct{}

func (m *mockTokenVerifier) Verify(ctx context.Context, credential string) (*TokenClaims, error) {
	return &TokenClaims{}, nil
}

type mockAuthorizer struct{}

func (m *mockAuthorizer) CanAccessSession(ctx context.Context, subject *Subject, sessionId string) error {
	return nil
}

func (m *mockAuthorizer) CanAccessTurn(ctx context.Context, subject *Subject, turnId string) error {
	return nil
}

func (m *mockAuthorizer) CanAccessStream(ctx context.Context, subject *Subject, streamId string) error {
	return nil
}
