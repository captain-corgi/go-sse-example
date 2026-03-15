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

// EventNormalizer is a domain service that validates upstream adapter events
// and emits normalized ChatEvent objects.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer where provider-specific events are handled.
//
// Responsibilities:
// - validate well-formedness of provider events
// - reject unsupported event types
// - normalize valid provider events into ChatEvent
// - map validation failures to terminal FailureReason
type EventNormalizer interface {
	// Normalize validates a provider event and returns a normalized ChatEvent.
	// Returns a terminal FailureReason if the event is malformed or unsupported.
	// The implementation must fail closed - any unrecognizable input returns an error.
	Normalize(ctx context.Context, streamId string, sequence int, providerEvent map[string]any) (*ChatEvent, *FailureReason)
}

// StreamEventStore is the port for storing and replaying normalized events.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., Redis Streams).
//
// Responsibilities:
// - append normalized events to a stream
// - replay events after a given sequence
// - manage stream lifecycle and TTL
type StreamEventStore interface {
	// Append appends a normalized event to the stream.
	// Returns error if the append fails or if the stream is terminal.
	Append(ctx context.Context, event *ChatEvent) error

	// Replay loads events from the stream after the given sequence.
	// Returns events where sequence > afterSequence, up to a limit.
	Replay(ctx context.Context, streamId string, afterSequence int, limit int) ([]*ChatEvent, error)

	// GetLastSequence returns the last sequence number for a stream.
	GetLastSequence(ctx context.Context, streamId string) (int, error)
}

// StreamPublisher is the port for fanning out events to live subscribers.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., Redis Pub/Sub).
//
// Responsibilities:
// - publish events to live subscribers
// - manage subscriber lifecycle
// - handle subscription and unsubscription
type StreamPublisher interface {
	// Publish publishes an event to all subscribers of the stream.
	Publish(ctx context.Context, event *ChatEvent) error

	// Subscribe subscribes to events for a stream.
	// Returns a channel that receives new events.
	Subscribe(ctx context.Context, streamId string) (<-chan *ChatEvent, error)

	// Unsubscribe removes a subscription.
	Unsubscribe(ctx context.Context, streamId string) error
}

// StreamEventStoreWriter is a write-only subset of StreamEventStore for operations
// that only need to append events.
type StreamEventStoreWriter interface {
	Append(ctx context.Context, event *ChatEvent) error
}

// StreamRepository is the port for ChatStream persistence and retrieval.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., Postgres repository).
//
// Responsibilities:
// - load and save ChatStream state
// - enforce single-writer ownership per streamId
type StreamRepository interface {
	// GetStream retrieves a stream by ID.
	// Returns ErrStreamNotFound if the stream does not exist.
	GetStream(ctx context.Context, streamId string) (*ChatStream, error)

	// SaveStream saves or updates a stream.
	SaveStream(ctx context.Context, stream *ChatStream) error

	// ClaimStream attempts to claim ownership of a stream for relay.
	// Returns nil with the stream if successful, ErrStreamTerminal if already terminal,
	// or ErrStreamAlreadyClaimed if another worker owns it.
	ClaimStream(ctx context.Context, streamId string, workerId string) (*ChatStream, error)

	// ReleaseStream releases ownership of a stream.
	ReleaseStream(ctx context.Context, streamId string, workerId string) error
}
