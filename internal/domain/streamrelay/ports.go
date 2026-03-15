package streamrelay

import (
	"context"
)

// IdempotencyRepository is the port for idempotency key management.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., Postgres repository).
//
// Idempotency keys are scoped to (subjectId, sessionId, clientRequestId) to ensure
// that retrying a submitChatMessage with the same clientRequestId returns the
// original turnId and streamId instead of creating a duplicate.
type IdempotencyRepository interface {
	// Reserve attempts to reserve a new idempotency key.
	// Returns ErrDuplicateClientRequestID if the key is already reserved.
	// Returns the IdempotencyReservation if a new reservation is created.
	Reserve(ctx context.Context, key IdempotencyKey, turnId string, streamId string) (*IdempotencyReservation, error)

	// Resolve looks up an existing idempotency reservation.
	// Returns the reservation if found, or ErrReservationNotFound if not found.
	Resolve(ctx context.Context, key IdempotencyKey) (*IdempotencyReservation, error)
}

// IdempotencyKey uniquely identifies a request for idempotency purposes.
// It is scoped to (subjectId, sessionId, clientRequestId).
type IdempotencyKey struct {
	SubjectID       string
	SessionID       string
	ClientRequestID string
}

// String returns a string representation of the key for storage.
func (k IdempotencyKey) String() string {
	// Format: subjectId:sessionId:clientRequestId
	return k.SubjectID + ":" + k.SessionID + ":" + k.ClientRequestID
}

// IdempotencyReservation represents a successful idempotency key reservation.
type IdempotencyReservation struct {
	Key      IdempotencyKey
	TurnID   string
	StreamID string
}

// NewIdempotencyReservation creates a new IdempotencyReservation.
func NewIdempotencyReservation(subjectId, sessionId, clientRequestId, turnId, streamId string) *IdempotencyReservation {
	return &IdempotencyReservation{
		Key: IdempotencyKey{
			SubjectID:       subjectId,
			SessionID:       sessionId,
			ClientRequestID: clientRequestId,
		},
		TurnID:   turnId,
		StreamID: streamId,
	}
}

// IdempotencyDecision represents the outcome of an idempotency check.
type IdempotencyDecision int

const (
	// IdempotencyNew means this is a new request (no existing reservation).
	IdempotencyNew IdempotencyDecision = iota
	// IdempotencyReplay means this request matches a previous successful submission.
	IdempotencyReplay
	// IdempotencyConflict means there's an ambiguous state (should fail safely).
	IdempotencyConflict
)

// String returns the string representation of the decision.
func (d IdempotencyDecision) String() string {
	switch d {
	case IdempotencyNew:
		return "new"
	case IdempotencyReplay:
		return "replay"
	case IdempotencyConflict:
		return "conflict"
	default:
		return "unknown"
	}
}
