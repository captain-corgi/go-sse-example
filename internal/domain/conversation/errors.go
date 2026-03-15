package conversation

import "errors"

// Domain error codes for the Conversation bounded context.

var (
	// ErrInvalidSessionID is returned when a session ID is empty or invalid.
	ErrInvalidSessionID = errors.New("invalid session id")

	// ErrInvalidSubjectID is returned when a subject ID is empty or invalid.
	ErrInvalidSubjectID = errors.New("invalid subject id")

	// ErrInvalidTurnID is returned when a turn ID is empty or invalid.
	ErrInvalidTurnID = errors.New("invalid turn id")

	// ErrInvalidClientRequestID is returned when a client request ID is empty or invalid.
	ErrInvalidClientRequestID = errors.New("invalid client request id")

	// ErrSessionNotFound is returned when a session cannot be found.
	ErrSessionNotFound = errors.New("session not found")

	// ErrTurnNotFound is returned when a turn cannot be found.
	ErrTurnNotFound = errors.New("turn not found")

	// ErrStreamAlreadySet is returned when trying to set a stream ID on a turn that already has one.
	ErrStreamAlreadySet = errors.New("stream already set")

	// ErrDuplicateClientRequestID is returned when a client request ID is not unique within the session.
	ErrDuplicateClientRequestID = errors.New("duplicate client request id")

	// ErrSessionCannotAcceptTurns is returned when trying to add a turn to a session that cannot accept turns.
	ErrSessionCannotAcceptTurns = errors.New("session cannot accept turns")
)

// SessionErrorCode represents a stable, display-safe error code for session failures.
type SessionErrorCode string

const (
	// SessionCodeNotFound - session does not exist or caller does not own it
	SessionCodeNotFound SessionErrorCode = "SESSION_NOT_FOUND"
	// SessionCodeInvalidInput - input validation failed
	SessionCodeInvalidInput SessionErrorCode = "INVALID_INPUT"
	// SessionCodeCannotAcceptTurns - session is archived or deleted
	SessionCodeCannotAcceptTurns SessionErrorCode = "SESSION_CANNOT_ACCEPT_TURNS"
)
