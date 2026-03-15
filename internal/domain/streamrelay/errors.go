package streamrelay

import "errors"

// Domain error codes for the StreamRelay bounded context.

var (
	// ErrInvalidStreamID is returned when a stream ID is empty or invalid.
	ErrInvalidStreamID = errors.New("invalid stream id")

	// ErrInvalidTurnID is returned when a turn ID is empty or invalid.
	ErrInvalidTurnID = errors.New("invalid turn id")

	// ErrInvalidSubjectID is returned when a subject ID is empty or invalid.
	ErrInvalidSubjectID = errors.New("invalid subject id")

	// ErrStreamNotFound is returned when a stream cannot be found.
	ErrStreamNotFound = errors.New("stream not found")

	// ErrReservationNotFound is returned when an idempotency reservation cannot be found.
	ErrReservationNotFound = errors.New("reservation not found")

	// ErrStreamTerminal is returned when trying to modify a terminal stream.
	ErrStreamTerminal = errors.New("stream is terminal")

	// ErrInvalidSequence is returned when a sequence number is invalid.
	ErrInvalidSequence = errors.New("invalid sequence number")

	// ErrInvalidEventType is returned when an event type is invalid.
	ErrInvalidEventType = errors.New("invalid event type")

	// ErrInvalidFailureCode is returned when a failure code is empty.
	ErrInvalidFailureCode = errors.New("invalid failure code")

	// ErrInvalidFailureMessage is returned when a failure message is empty.
	ErrInvalidFailureMessage = errors.New("invalid failure message")

	// ErrInvalidStatusTransition is returned when a stream status transition is invalid.
	ErrInvalidStatusTransition = errors.New("invalid status transition")

	// ErrDuplicateTerminalEvent is returned when a second terminal event is attempted.
	ErrDuplicateTerminalEvent = errors.New("duplicate terminal event")

	// ErrUnauthorizedSubscription is returned when a subject is not authorized to subscribe to a stream.
	ErrUnauthorizedSubscription = errors.New("unauthorized subscription")

	// ErrInvalidAfterSequence is returned when the afterSequence parameter is invalid.
	ErrInvalidAfterSequence = errors.New("invalid afterSequence")

	// ErrStreamAlreadyClaimed is returned when a stream is already owned by another worker.
	ErrStreamAlreadyClaimed = errors.New("stream already claimed")

	// ErrInvalidTimeout is returned when a timeout configuration is invalid.
	ErrInvalidTimeout = errors.New("invalid timeout")
)

// StreamErrorCode represents a stable, display-safe error code for stream failures.
type StreamErrorCode string

const (
	// StreamCodeNotFound - stream does not exist or caller does not own it
	StreamCodeNotFound StreamErrorCode = "STREAM_NOT_FOUND"
	// StreamCodeTerminal - stream is in terminal state
	StreamCodeTerminal StreamErrorCode = "STREAM_TERMINAL"
	// StreamCodeInvalidInput - input validation failed
	StreamCodeInvalidInput StreamErrorCode = "INVALID_INPUT"
)
