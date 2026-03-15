package identityaccess

// Role represents the access level granted to a subject.
type Role string

const (
	// RoleUser is the standard end-user role.
	RoleUser Role = "user"
	// RoleAdmin is the administrative role for internal tooling and audit.
	RoleAdmin Role = "admin"
	// RoleService is for service-to-service communication.
	RoleService Role = "service"
)

// IsValid returns true if the role is a known valid role.
func (r Role) IsValid() bool {
	switch r {
	case RoleUser, RoleAdmin, RoleService:
		return true
	default:
		return false
	}
}

// String returns the string representation of the role.
func (r Role) String() string {
	return string(r)
}

// SubjectRef is a stable reference to an authenticated identity.
// It is used as a value object when a full Subject is not required.
type SubjectRef struct {
	subjectId string
}

// NewSubjectRef creates a new SubjectRef with validation.
func NewSubjectRef(subjectId string) (SubjectRef, error) {
	if subjectId == "" {
		return SubjectRef{}, ErrInvalidSubjectID
	}
	return SubjectRef{subjectId: subjectId}, nil
}

// SubjectID returns the subject identifier.
func (s SubjectRef) SubjectID() string {
	return s.subjectId
}

// IsZero returns true if this is a zero-value SubjectRef.
func (s SubjectRef) IsZero() bool {
	return s.subjectId == ""
}

// TokenClaims represents the claims extracted from a verified credential.
// This is the output of TokenVerifier and used to construct a Subject.
type TokenClaims struct {
	SubjectID   string
	DisplayName string
	Roles       []Role
}

// NewTokenClaims creates a new TokenClaims with the given values.
func NewTokenClaims(subjectId string, displayName string, roles []Role) TokenClaims {
	return TokenClaims{
		SubjectID:   subjectId,
		DisplayName: displayName,
		Roles:       roles,
	}
}

// ToSubject converts TokenClaims to a Subject entity.
func (c TokenClaims) ToSubject() (*Subject, error) {
	return NewSubject(c.SubjectID, c.DisplayName, c.Roles)
}
