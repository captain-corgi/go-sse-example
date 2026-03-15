package identityaccess

import "errors"

// Auth error codes - stable failure reasons for authorization failures.

var (
	// ErrInvalidSubjectID is returned when a subject ID is empty or invalid.
	ErrInvalidSubjectID = errors.New("invalid subject id")

	// ErrMissingCredentials is returned when credentials are not provided.
	ErrMissingCredentials = errors.New("missing credentials")

	// ErrInvalidCredentials is returned when credentials are malformed or expired.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrUnauthorized is returned when a subject is not authorized for a resource.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrUnauthenticated is returned when authentication fails.
	ErrUnauthenticated = errors.New("unauthenticated")
)

// AuthErrorCode represents a stable, display-safe error code for auth failures.
type AuthErrorCode string

const (
	// AuthCodeMissingCredentials - credentials not provided
	AuthCodeMissingCredentials AuthErrorCode = "MISSING_CREDENTIALS"
	// AuthCodeInvalidCredentials - credentials malformed or expired
	AuthCodeInvalidCredentials AuthErrorCode = "INVALID_CREDENTIALS"
	// AuthCodeUnauthorized - subject lacks access to resource
	AuthCodeUnauthorized AuthErrorCode = "UNAUTHORIZED"
	// AuthCodeUnauthenticated - authentication failed
	AuthCodeUnauthenticated AuthErrorCode = "UNAUTHENTICATED"
)

// AuthError represents a structured auth error with a stable code.
type AuthError struct {
	Code    AuthErrorCode
	Message string
	Err     error
}

// Error returns the error message.
func (e *AuthError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap returns the underlying error.
func (e *AuthError) Unwrap() error {
	return e.Err
}

// NewAuthError creates a new AuthError.
func NewAuthError(code AuthErrorCode, message string, err error) *AuthError {
	return &AuthError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// CodeString returns the auth error code as a string.
func (e *AuthError) CodeString() string {
	return string(e.Code)
}
