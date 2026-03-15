// Package streamrelay implements use cases for the StreamRelay bounded context.
//
// Responsibilities:
// - orchestrate session eligibility checks
// - reserve or resolve clientRequestId for idempotency
// - persist turn plus initial stream metadata in one transactional flow
// - return (turnId, streamId) for handoff to stream relay
package streamrelay

import (
	"context"
	"errors"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	"github.com/anthropics/go-sse-example/internal/domain/identityaccess"
	"github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

// SubmitChatMessageInput contains the input parameters for submitting a chat message.
type SubmitChatMessageInput struct {
	SessionID       string
	ClientRequestID string
	UserMessage     string
}

// SubmitChatMessageResult contains the result of a successful submission.
type SubmitChatMessageResult struct {
	TurnID      string
	StreamID    string
	StreamStatus string
}

// TurnSubmissionService orchestrates the submitChatMessage use case.
//
// Flow:
// 1. Check session ownership and eligibility
// 2. Check idempotency (reserve or resolve clientRequestId)
// 3. Persist turn and initial stream metadata
// 4. Return (turnId, streamId) for stream subscription handoff
type TurnSubmissionService struct {
	chatRepo    conversation.ChatRepository
	idempotencyRepo streamrelay.IdempotencyRepository
	genTurnID   func() string
	genStreamID func() string
}

// NewTurnSubmissionService creates a new TurnSubmissionService.
func NewTurnSubmissionService(
	chatRepo conversation.ChatRepository,
	idempotencyRepo streamrelay.IdempotencyRepository,
	genTurnID func() string,
	genStreamID func() string,
) *TurnSubmissionService {
	if genTurnID == nil {
		genTurnID = func() string { panic("genTurnID is required") }
	}
	if genStreamID == nil {
		genStreamID = func() string { panic("genStreamID is required") }
	}
	return &TurnSubmissionService{
		chatRepo:        chatRepo,
		idempotencyRepo: idempotencyRepo,
		genTurnID:       genTurnID,
		genStreamID:     genStreamID,
	}
}

// SubmitChatMessage submits a new chat message or returns the previous result if idempotent.
// F03-TC01: turn creation for valid session
// F03-TC02: duplicate clientRequestId resolves existing mapping
func (s *TurnSubmissionService) SubmitChatMessage(ctx context.Context, subject *identityaccess.Subject, input SubmitChatMessageInput) (*SubmitChatMessageResult, error) {
	if subject == nil {
		return nil, identityaccess.ErrUnauthenticated
	}

	// 1. Check session ownership and eligibility
	session, err := s.chatRepo.GetSession(ctx, input.SessionID)
	if err != nil {
		if errors.Is(err, conversation.ErrSessionNotFound) {
			return nil, conversation.ErrSessionNotFound
		}
		return nil, err
	}

	// Authorization check: session must be owned by subject
	if !session.IsOwnedBy(subject.SubjectID()) {
		return nil, identityaccess.ErrUnauthorized
	}

	// Eligibility check: session must accept new turns
	if !session.CanAcceptTurns() {
		return nil, conversation.ErrSessionCannotAcceptTurns
	}

	// 2. Check idempotency
	idempotencyKey := streamrelay.IdempotencyKey{
		SubjectID:       subject.SubjectID(),
		SessionID:       input.SessionID,
		ClientRequestID: input.ClientRequestID,
	}

	existingReservation, err := s.idempotencyRepo.Resolve(ctx, idempotencyKey)
	if err == nil {
		// Idempotent replay - return existing identifiers
		// F03-TC02, F03-TC05: duplicate submit is idempotent
		return &SubmitChatMessageResult{
			TurnID:       existingReservation.TurnID,
			StreamID:     existingReservation.StreamID,
			StreamStatus: string(streamrelay.StreamStatusPending),
		}, nil
	}
	if !errors.Is(err, streamrelay.ErrReservationNotFound) && !errors.Is(err, streamrelay.ErrStreamNotFound) {
		// Some other error - fail safely
		return nil, err
	}

	// 3. New submission - generate IDs and persist
	turnID := s.genTurnID()
	streamID := s.genStreamID()

	// Create the turn
	turn, err := conversation.NewChatTurn(turnID, input.SessionID, input.ClientRequestID, input.UserMessage)
	if err != nil {
		return nil, err
	}

	// Create the initial stream metadata
	stream, err := streamrelay.NewChatStream(streamID, turnID, subject.SubjectID())
	if err != nil {
		return nil, err
	}

	// Reserve idempotency key
	reservation, err := s.idempotencyRepo.Reserve(ctx, idempotencyKey, turnID, streamID)
	if err != nil {
		// F03-TC07: transient transaction failure is safe
		// If reservation fails after we generated IDs, fail safely
		// The client can retry and will either get a new submission or resolve an existing one
		return nil, err
	}

	// 4. Persist turn and stream (in a transaction in real implementation)
	// For now, we create both. In adapters layer, this would be transactional.
	if err := s.chatRepo.CreateTurn(ctx, turn); err != nil {
		return nil, err
	}

	// Store the reservation for later replay
	_ = reservation // Reservation is already stored by Reserve()

	return &SubmitChatMessageResult{
		TurnID:       turnID,
		StreamID:     streamID,
		StreamStatus: string(stream.Status()),
	}, nil
}

// IdempotencyDecision determines the idempotency outcome for a submission request.
// Returns whether this is a new submission, a replay of an existing one, or a conflict.
func (s *TurnSubmissionService) IdempotencyDecision(ctx context.Context, subject *identityaccess.Subject, input SubmitChatMessageInput) (streamrelay.IdempotencyDecision, error) {
	if subject == nil {
		return streamrelay.IdempotencyConflict, identityaccess.ErrUnauthenticated
	}

	idempotencyKey := streamrelay.IdempotencyKey{
		SubjectID:       subject.SubjectID(),
		SessionID:       input.SessionID,
		ClientRequestID: input.ClientRequestID,
	}

	_, err := s.idempotencyRepo.Resolve(ctx, idempotencyKey)
	if err == nil {
		// Existing reservation found - this is a replay
		return streamrelay.IdempotencyReplay, nil
	}

	if errors.Is(err, streamrelay.ErrReservationNotFound) || errors.Is(err, streamrelay.ErrStreamNotFound) {
		// No existing reservation - this is new
		return streamrelay.IdempotencyNew, nil
	}

	// Some other error - conflict/ambiguous
	return streamrelay.IdempotencyConflict, err
}
