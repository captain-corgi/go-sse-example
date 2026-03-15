// Package identityaccess implements the IdentityAccess bounded context.
//
// Responsibilities:
// - verify JWT-like credentials through a stub boundary
// - map token claims to a Subject
// - apply owner-based authorization rules
// - expose subject identity and role information to application services
package identityaccess

// Subject represents an authenticated actor within the system.
// It is the domain entity that represents the identity resolved from token claims.
type Subject struct {
	subjectId   string
	displayName string
	roles       []Role
}

// NewSubject creates a new Subject with validation.
// The subjectId must be non-empty. displayName may be empty.
func NewSubject(subjectId string, displayName string, roles []Role) (*Subject, error) {
	if subjectId == "" {
		return nil, ErrInvalidSubjectID
	}

	// Normalize roles - deduplicate and ensure valid values
	normalizedRoles := make([]Role, 0, len(roles))
	seen := make(map[Role]bool)
	for _, r := range roles {
		if !seen[r] {
			normalizedRoles = append(normalizedRoles, r)
			seen[r] = true
		}
	}

	return &Subject{
		subjectId:   subjectId,
		displayName: displayName,
		roles:       normalizedRoles,
	}, nil
}

// SubjectID returns the unique identifier for this subject.
func (s *Subject) SubjectID() string {
	return s.subjectId
}

// DisplayName returns the human-readable display name.
func (s *Subject) DisplayName() string {
	return s.displayName
}

// Roles returns the list of roles assigned to this subject.
func (s *Subject) Roles() []Role {
	return s.roles
}

// HasRole returns true if the subject has the specified role.
func (s *Subject) HasRole(role Role) bool {
	for _, r := range s.roles {
		if r == role {
			return true
		}
	}
	return false
}

// IsAdmin returns true if the subject has admin role.
func (s *Subject) IsAdmin() bool {
	return s.HasRole(RoleAdmin)
}

// IsService returns true if the subject has service role.
func (s *Subject) IsService() bool {
	return s.HasRole(RoleService)
}
