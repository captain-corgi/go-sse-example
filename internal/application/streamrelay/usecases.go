// Package streamrelay implements use cases for the StreamRelay bounded context.
//
// Responsibilities:
// - orchestrate session eligibility checks
// - reserve or resolve clientRequestId for idempotency
// - persist turn plus initial stream metadata in one transactional flow
// - return (turnId, streamId) for handoff to stream relay
// - coordinate AI gateway interaction and event normalization
// - manage stream relay worker lifecycle
package streamrelay

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/anthropics/go-sse-example/internal/domain/aigateway"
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

// StreamCoordinator orchestrates the stream relay lifecycle.
//
// Flow:
// 1. Submit request to AI gateway
// 2. Consume provider events from SSE stream
// 3. Normalize events through EventNormalizer
// 4. Append to StreamEventStore and publish to StreamPublisher
// 5. Handle terminal events and stream lifecycle
type StreamCoordinator struct {
	aiClient      aigateway.AIStreamClient
	normalizer    streamrelay.EventNormalizer
	eventStore    streamrelay.StreamEventStore
	publisher     streamrelay.StreamPublisher
	streamRepo    streamrelay.StreamRepository
	chatRepo      conversation.ChatRepository
	workerID      string
}

// NewStreamCoordinator creates a new StreamCoordinator.
func NewStreamCoordinator(
	aiClient aigateway.AIStreamClient,
	normalizer streamrelay.EventNormalizer,
	eventStore streamrelay.StreamEventStore,
	publisher streamrelay.StreamPublisher,
	streamRepo streamrelay.StreamRepository,
	chatRepo conversation.ChatRepository,
	workerID string,
) *StreamCoordinator {
	if workerID == "" {
		workerID = "coordinator-" + generateID()
	}
	return &StreamCoordinator{
		aiClient:   aiClient,
		normalizer: normalizer,
		eventStore: eventStore,
		publisher:  publisher,
		streamRepo: streamRepo,
		chatRepo:   chatRepo,
		workerID:   workerID,
	}
}

// generateID generates a short unique ID for worker identification.
func generateID() string {
	// Simple ID generation - in production, use a proper ID generator
	return "worker"
}

// StartStream initiates the stream relay for a given turn.
// It runs the relay loop in a goroutine and returns immediately.
// The caller should use a WaitGroup or similar to wait for completion.
func (c *StreamCoordinator) StartStream(ctx context.Context, turnID, streamID, subjectID string, userMessage string) error {
	// Claim the stream for this worker
	stream, err := c.streamRepo.ClaimStream(ctx, streamID, c.workerID)
	if err != nil {
		return fmt.Errorf("failed to claim stream: %w", err)
	}
	defer func() {
		// Release ownership when done
		_ = c.streamRepo.ReleaseStream(ctx, streamID, c.workerID)
	}()

	// Verify stream ownership
	if !stream.IsOwnedBy(subjectID) {
		return identityaccess.ErrUnauthorized
	}

	// Mark stream as started
	stream.MarkStarted()
	if err := c.streamRepo.SaveStream(ctx, stream); err != nil {
		return fmt.Errorf("failed to update stream status: %w", err)
	}

	// Create the AI request
	aiRequest := &aigateway.AIRequest{
		StreamID: streamID,
		Messages: []aigateway.AIMessage{
			{Role: "user", Content: userMessage},
		},
		Model: "gpt-4", // Default model - should be configurable
	}

	// Submit request to AI gateway
	handle, err := c.aiClient.SubmitRequest(ctx, aiRequest)
	if err != nil {
		// Mark stream as failed
		_ = c.FailStream(ctx, streamID, "Failed to submit AI request")
		return fmt.Errorf("failed to submit AI request: %w", err)
	}

	// Start the relay loop in a goroutine
	go c.relayLoop(ctx, handle, streamID, turnID, subjectID)

	return nil
}

// relayLoop consumes events from the AI stream and normalizes them.
func (c *StreamCoordinator) relayLoop(ctx context.Context, handle aigateway.AIResponseHandle, streamID, turnID, subjectID string) {
	defer handle.Close()

	sequence := 0

	for {
		// Check context
		if err := ctx.Err(); err != nil {
			// Context cancelled - mark stream as cancelled
			c.emitTerminalEvent(ctx, streamID, sequence, streamrelay.StreamCancelled, "Stream cancelled by context")
			return
		}

		// Read next event from AI stream
		aiEvent, err := handle.Next()
		if err != nil {
			// Stream error or EOF
			c.emitTerminalEvent(ctx, streamID, sequence, streamrelay.StreamFailed, "Stream error: "+err.Error())
			return
		}

		sequence++

		// Parse provider event data
		providerEvent, err := c.parseProviderEvent(aiEvent)
		if err != nil {
			c.emitTerminalEvent(ctx, streamID, sequence, streamrelay.StreamFailed, "Parse error: "+err.Error())
			return
		}

		// Normalize the event
		chatEvent, failureReason := c.normalizer.Normalize(ctx, streamID, sequence, providerEvent)
		if failureReason != nil {
			// Normalization failed - emit terminal failure event
			c.emitTerminalEvent(ctx, streamID, sequence, streamrelay.StreamFailed, failureReason.Message)
			return
		}

		if chatEvent == nil {
			// Normalizer returned nil event without failure - skip
			continue
		}

		// Append to event store
		if err := c.eventStore.Append(ctx, chatEvent); err != nil {
			// Log error but continue - we may still want to publish
			// In production, this should be more robust
		}

		// Publish to live subscribers
		if err := c.publisher.Publish(ctx, chatEvent); err != nil {
			// Log error but continue
		}

		// Check if this is a terminal event
		if chatEvent.IsTerminal() {
			// Update turn status
			c.updateTurnStatus(ctx, turnID, chatEvent.EventType())
			return
		}
	}
}

// parseProviderEvent converts AIStreamEvent Data to a map.
func (c *StreamCoordinator) parseProviderEvent(aiEvent *aigateway.AIStreamEvent) (map[string]any, error) {
	if aiEvent == nil {
		return nil, fmt.Errorf("nil AI event")
	}
	// In real implementation, this would parse the provider-specific format
	// For now, we return a basic map with the raw data
	return map[string]any{
		"type": aiEvent.Type,
		"data": string(aiEvent.Data),
	}, nil
}

// emitTerminalEvent creates and emits a terminal event for the stream.
func (c *StreamCoordinator) emitTerminalEvent(ctx context.Context, streamID string, sequence int, eventType streamrelay.ChatEventType, message string) {
	// Create terminal event
	data := map[string]any{
		"reason": message,
	}
	chatEvent, err := streamrelay.NewChatEvent(streamID, sequence, eventType, data)
	if err != nil {
		return // Validation failed - nothing we can do
	}

	// Append to event store
	_ = c.eventStore.Append(ctx, chatEvent)

	// Publish to subscribers
	_ = c.publisher.Publish(ctx, chatEvent)
}

// updateTurnStatus updates the turn status based on the terminal event type.
func (c *StreamCoordinator) updateTurnStatus(ctx context.Context, turnID string, eventType streamrelay.ChatEventType) {
	// Map event type to turn status
	var status string
	switch eventType {
	case streamrelay.StreamCompleted:
		status = "completed"
	case streamrelay.StreamFailed:
		status = "failed"
	case streamrelay.StreamCancelled:
		status = "cancelled"
	default:
		return
	}

	// Update turn status via repository
	// In real implementation, this would call chatRepo.UpdateTurnStatus
	_ = status
}

// CancelStream cancels an active stream.
// F06-TC04: owner cancels active stream
// F06-TC05: foreign user cancel is denied (handled by authorization layer)
//
// This method is idempotent - calling it multiple times on the same stream
// will not produce duplicate terminal events or errors.
func (c *StreamCoordinator) CancelStream(ctx context.Context, streamID string) error {
	// Load the stream
	stream, err := c.streamRepo.GetStream(ctx, streamID)
	if err != nil {
		return err
	}

	// F06: Check if stream can be cancelled (idempotency check)
	if !stream.CanCancel() {
		// Stream is already terminal - this is a no-op for idempotency
		// Return nil instead of error to allow safe retries
		return nil
	}

	// Send cancellation to upstream
	// Note: Even if this fails, we proceed with local cancellation
	// to ensure the stream is marked terminal.
	_ = c.aiClient.CancelStream(ctx, streamID)

	// Mark stream as cancelled (idempotent - only first call has effect)
	if !stream.TryCancel() {
		// Another goroutine cancelled the stream between our check and now
		return nil
	}

	// Save stream state
	if err := c.streamRepo.SaveStream(ctx, stream); err != nil {
		return err
	}

	// Emit terminal event
	lastSeq := stream.LastSequence()
	c.emitTerminalEvent(ctx, streamID, lastSeq+1, streamrelay.StreamCancelled, "Stream cancelled by user")

	return nil
}

// OnEvent handles an incoming normalized event for a stream.
// It validates the event against stream lifecycle and persists it.
func (c *StreamCoordinator) OnEvent(ctx context.Context, streamID string, event *streamrelay.ChatEvent) error {
	// Load the stream
	stream, err := c.streamRepo.GetStream(ctx, streamID)
	if err != nil {
		return err
	}

	// Validate: stream must accept this event type
	if !stream.AcceptsEvent(event.EventType()) {
		if event.EventType().IsTerminal() && stream.HasTerminalEvent() {
			return streamrelay.ErrDuplicateTerminalEvent
		}
		return streamrelay.ErrStreamTerminal
	}

	// Validate: sequence must be strictly increasing
	if event.Sequence() <= stream.LastSequence() {
		return streamrelay.ErrInvalidSequence
	}

	// F06: Record event timestamp for idle timeout detection
	stream.RecordEvent()

	// Append to event store
	if err := c.eventStore.Append(ctx, event); err != nil {
		return err
	}

	// Publish to live subscribers
	if err := c.publisher.Publish(ctx, event); err != nil {
		return err
	}

	// Update stream state
	if event.IsTerminal() {
		switch event.EventType() {
		case streamrelay.StreamCompleted:
			stream.MarkCompleted()
		case streamrelay.StreamFailed:
			// Extract failure reason from event data
			reason := "UNKNOWN_ERROR"
			if code, ok := event.Data()["failureCode"].(string); ok && code != "" {
				reason = code
			}
			stream.SetTerminalFailure(reason)
		case streamrelay.StreamCancelled:
			stream.MarkCancelled()
		}
		if err := c.streamRepo.SaveStream(ctx, stream); err != nil {
			return err
		}
	}

	return nil
}

// CompleteStream marks a stream as successfully completed.
func (c *StreamCoordinator) CompleteStream(ctx context.Context, streamID string) error {
	stream, err := c.streamRepo.GetStream(ctx, streamID)
	if err != nil {
		return err
	}

	if !stream.AcceptsEvent(streamrelay.StreamCompleted) {
		return streamrelay.ErrStreamTerminal
	}

	stream.MarkCompleted()
	return c.streamRepo.SaveStream(ctx, stream)
}

// FailStream marks a stream as failed with a reason.
func (c *StreamCoordinator) FailStream(ctx context.Context, streamID string, reason string) error {
	stream, err := c.streamRepo.GetStream(ctx, streamID)
	if err != nil {
		return err
	}

	// Even if stream is terminal, we can record the failure reason
	stream.SetTerminalFailure(reason)

	// Emit terminal event
	lastSeq := stream.LastSequence()
	c.emitTerminalEvent(ctx, streamID, lastSeq+1, streamrelay.StreamFailed, reason)

	return c.streamRepo.SaveStream(ctx, stream)
}

// ReplayService orchestrates the replay and live-tail subscription flow.
//
// Flow:
// 1. Authorize subscription (subject must own stream)
// 2. Replay cached events after afterSequence
// 3. Switch to live tail mode
// 4. Stop after terminal event
type ReplayService struct {
	streamRepo   streamrelay.StreamRepository
	eventStore   streamrelay.StreamEventStore
	publisher    streamrelay.StreamPublisher
	authorizer   identityaccess.Authorizer
}

// NewReplayService creates a new ReplayService.
func NewReplayService(
	streamRepo streamrelay.StreamRepository,
	eventStore streamrelay.StreamEventStore,
	publisher streamrelay.StreamPublisher,
	authorizer identityaccess.Authorizer,
) *ReplayService {
	return &ReplayService{
		streamRepo:  streamRepo,
		eventStore:  eventStore,
		publisher:   publisher,
		authorizer:  authorizer,
	}
}

// SubscribeInput contains the input parameters for a stream subscription.
type SubscribeInput struct {
	Subject       *identityaccess.Subject
	StreamID      string
	AfterSequence int
}

// SubscribeResult contains the result of a successful subscription.
type SubscribeResult struct {
	EventChan <-chan *streamrelay.ChatEvent
	Cancel    func()
}

// Subscribe subscribes to a stream with replay and live-tail.
//
// The subscription flow:
// 1. Authorization check (subject must own stream)
// 2. Replay phase: send all cached events where sequence > afterSequence
// 3. Live tail phase: switch to publishing new events
// 4. Terminal event: close channel after delivery
func (s *ReplayService) Subscribe(ctx context.Context, input SubscribeInput) (*SubscribeResult, error) {
	// 1. Authorization check
	if input.Subject == nil {
		return nil, identityaccess.ErrUnauthenticated
	}

	// Check if subject can access the stream
	if err := s.authorizer.CanAccessStream(ctx, input.Subject, input.StreamID); err != nil {
		return nil, err
	}

	// Load the stream to validate afterSequence
	stream, err := s.streamRepo.GetStream(ctx, input.StreamID)
	if err != nil {
		return nil, err
	}

	// Validate afterSequence
	if !stream.CanReplayAfter(input.AfterSequence) {
		return nil, streamrelay.ErrInvalidAfterSequence
	}

	// 2. Replay phase: load cached events
	const replayLimit = 1000 // Reasonable limit for replay
	cachedEvents, err := s.eventStore.Replay(ctx, input.StreamID, input.AfterSequence, replayLimit)
	if err != nil {
		return nil, fmt.Errorf("failed to load replay events: %w", err)
	}

	// 3. Create event channel for subscriber
	eventChan := make(chan *streamrelay.ChatEvent, 100)

	// Start subscription goroutine
	go s.subscriptionLoop(ctx, input.StreamID, eventChan, cachedEvents)

	// Create cancel function
	cancel := func() {
		s.publisher.Unsubscribe(ctx, input.StreamID)
		close(eventChan)
	}

	return &SubscribeResult{
		EventChan: eventChan,
		Cancel:    cancel,
	}, nil
}

// subscriptionLoop manages the subscription lifecycle.
// It first delivers replay events, then switches to live tail mode.
func (s *ReplayService) subscriptionLoop(ctx context.Context, streamID string, eventChan chan<- *streamrelay.ChatEvent, cachedEvents []*streamrelay.ChatEvent) {
	defer close(eventChan)

	// Replay phase: deliver cached events
	for _, event := range cachedEvents {
		select {
		case <-ctx.Done():
			return
		case eventChan <- event:
			// If this is a terminal event, close after delivery
			if event.IsTerminal() {
				return
			}
		}
	}

	// Live tail phase: subscribe to new events
	liveChan, err := s.publisher.Subscribe(ctx, streamID)
	if err != nil {
		return
	}
	defer s.publisher.Unsubscribe(ctx, streamID)

	// Deliver live events
	for {
		select {
		case <-ctx.Done():
			return
		case event, ok := <-liveChan:
			if !ok {
				return
			}
			eventChan <- event
			// Close after terminal event
			if event.IsTerminal() {
				return
			}
		}
	}
}

// F07: Graceful shutdown coordination

// ShutdownCoordinator manages graceful shutdown for stream relay operations.
//
// Responsibilities:
// - signal when shutdown has started
// - coordinate draining of active streams
// - enforce shutdown timeout
type ShutdownCoordinator struct {
	mu            sync.RWMutex
	shuttingDown  bool
	shutdownTimeout time.Duration
	shutdownDone  chan struct{}
}

// NewShutdownCoordinator creates a new ShutdownCoordinator.
func NewShutdownCoordinator(shutdownTimeout time.Duration) *ShutdownCoordinator {
	return &ShutdownCoordinator{
		shutdownTimeout: shutdownTimeout,
		shutdownDone:    make(chan struct{}),
	}
}

// InitiateShutdown signals that shutdown has begun.
// After calling this, CanAcceptNewWork will return false.
func (c *ShutdownCoordinator) InitiateShutdown() {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.shuttingDown {
		return
	}

	c.shuttingDown = true
	close(c.shutdownDone)
}

// IsShuttingDown returns true if shutdown has been initiated.
func (c *ShutdownCoordinator) IsShuttingDown() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.shuttingDown
}

// CanAcceptNewWork returns true if the system can accept new work.
// Returns false after shutdown has been initiated.
func (c *ShutdownCoordinator) CanAcceptNewWork() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return !c.shuttingDown
}

// Wait blocks until shutdown is complete or the context is cancelled.
// Shutdown is considered complete after the shutdown timeout has elapsed.
func (c *ShutdownCoordinator) Wait(ctx context.Context) {
	select {
	case <-c.shutdownDone:
		// Shutdown initiated, wait for timeout
		timeout := time.After(c.shutdownTimeout)
		select {
		case <-timeout:
			return
		case <-ctx.Done():
			return
		}
	case <-ctx.Done():
		return
	}
}

// F07: Correlation ID propagation

// CorrelationIDs holds all correlation identifiers for a request.
type CorrelationIDs struct {
	RequestID string
	SubjectID string
	SessionID string
	TurnID    string
	StreamID  string
}

// ToLogFields converts correlation IDs to logging fields.
// Returns only non-empty IDs.
func (c CorrelationIDs) ToLogFields() []struct {
	Key   string
	Value interface{}
} {
	var fields []struct {
		Key   string
		Value interface{}
	}

	if c.RequestID != "" {
		fields = append(fields, struct {
			Key   string
			Value interface{}
		}{"request_id", c.RequestID})
	}
	if c.SubjectID != "" {
		fields = append(fields, struct {
			Key   string
			Value interface{}
		}{"subject_id", c.SubjectID})
	}
	if c.SessionID != "" {
		fields = append(fields, struct {
			Key   string
			Value interface{}
		}{"session_id", c.SessionID})
	}
	if c.TurnID != "" {
		fields = append(fields, struct {
			Key   string
			Value interface{}
		}{"turn_id", c.TurnID})
	}
	if c.StreamID != "" {
		fields = append(fields, struct {
			Key   string
			Value interface{}
		}{"stream_id", c.StreamID})
	}

	return fields
}

// contextKey is the type for context keys to avoid collisions.
type contextKey string

const (
	correlationIDsKey contextKey = "correlation_ids"
)

// ExtractCorrelationIDs extracts all correlation IDs from the context.
// Returns empty CorrelationIDs if none are set.
func ExtractCorrelationIDs(ctx context.Context) CorrelationIDs {
	if ctx == nil {
		return CorrelationIDs{}
	}

	ids, ok := ctx.Value(correlationIDsKey).(*CorrelationIDs)
	if !ok || ids == nil {
		return CorrelationIDs{}
	}

	return *ids
}

// withCorrelationIDs sets all correlation IDs in the context.
func withCorrelationIDs(ctx context.Context, ids *CorrelationIDs) context.Context {
	return context.WithValue(ctx, correlationIDsKey, ids)
}

// getOrCreateCorrelationIDs gets or creates the CorrelationIDs in the context.
func getOrCreateCorrelationIDs(ctx context.Context) (*CorrelationIDs, context.Context) {
	ids, ok := ctx.Value(correlationIDsKey).(*CorrelationIDs)
	if !ok || ids == nil {
		ids = &CorrelationIDs{}
		ctx = context.WithValue(ctx, correlationIDsKey, ids)
	}
	return ids, ctx
}

// WithCorrelationRequestID adds a request ID to the correlation context.
func WithCorrelationRequestID(ctx context.Context, requestID string) context.Context {
	ids, newCtx := getOrCreateCorrelationIDs(ctx)
	ids.RequestID = requestID
	return newCtx
}

// WithCorrelationSubjectID adds a subject ID to the correlation context.
func WithCorrelationSubjectID(ctx context.Context, subjectID string) context.Context {
	ids, newCtx := getOrCreateCorrelationIDs(ctx)
	ids.SubjectID = subjectID
	return newCtx
}

// WithCorrelationSessionID adds a session ID to the correlation context.
func WithCorrelationSessionID(ctx context.Context, sessionID string) context.Context {
	ids, newCtx := getOrCreateCorrelationIDs(ctx)
	ids.SessionID = sessionID
	return newCtx
}

// WithCorrelationTurnID adds a turn ID to the correlation context.
func WithCorrelationTurnID(ctx context.Context, turnID string) context.Context {
	ids, newCtx := getOrCreateCorrelationIDs(ctx)
	ids.TurnID = turnID
	return newCtx
}

// WithCorrelationStreamID adds a stream ID to the correlation context.
func WithCorrelationStreamID(ctx context.Context, streamID string) context.Context {
	ids, newCtx := getOrCreateCorrelationIDs(ctx)
	ids.StreamID = streamID
	return newCtx
}

// F06: Timeout handling

// TimeoutService monitors streams for timeout conditions.
//
// Responsibilities:
// - detect idle timeouts (no events for configured duration)
// - terminate timed-out streams with appropriate failure codes
// - coordinate with StreamCoordinator for timeout handling
type TimeoutService struct {
	streamRepo    streamrelay.StreamRepository
	eventStore    streamrelay.StreamEventStore
	publisher     streamrelay.StreamPublisher
	timeouts      *streamrelay.StreamTimeout
}

// NewTimeoutService creates a new TimeoutService.
func NewTimeoutService(
	streamRepo streamrelay.StreamRepository,
	eventStore streamrelay.StreamEventStore,
	publisher streamrelay.StreamPublisher,
	timeouts *streamrelay.StreamTimeout,
) *TimeoutService {
	if timeouts == nil {
		timeouts = streamrelay.DefaultStreamTimeout()
	}
	return &TimeoutService{
		streamRepo: streamRepo,
		eventStore: eventStore,
		publisher:  publisher,
		timeouts:   timeouts,
	}
}

// CheckIdleTimeout checks if a stream has exceeded the idle timeout.
// F06-TC07: upstream idle timeout
// Returns true if the stream should be terminated due to idle timeout.
func (s *TimeoutService) CheckIdleTimeout(stream *streamrelay.ChatStream) bool {
	if stream == nil {
		return false
	}
	return stream.IsIdleTimeout(s.timeouts.IdleTimeout())
}

// HandleIdleTimeout terminates a stream that has exceeded the idle timeout.
// This method is idempotent - calling it on an already-terminal stream is safe.
func (s *TimeoutService) HandleIdleTimeout(ctx context.Context, streamID string) error {
	stream, err := s.streamRepo.GetStream(ctx, streamID)
	if err != nil {
		return err
	}

	// Only handle timeout for non-terminal streams
	if stream.Status().IsTerminal() {
		return nil // Already terminal - idempotent
	}

	// Check if actually timed out
	if !stream.IsIdleTimeout(s.timeouts.IdleTimeout()) {
		return nil // Not timed out yet
	}

	// Create failure reason for timeout
	fr, err := streamrelay.NewFailureReason(
		streamrelay.FailureCodeUpstreamTimeout,
		"Idle timeout - no events received",
	)
	if err != nil {
		return err
	}

	// Mark stream as failed
	stream.SetTerminalFailure(fr.GetCode())
	if err := s.streamRepo.SaveStream(ctx, stream); err != nil {
		return err
	}

	// Emit terminal event
	data := map[string]any{
		"failureCode":    fr.GetCode(),
		"failureMessage": fr.GetMessage(),
	}
	chatEvent, err := streamrelay.NewChatEvent(
		streamID,
		stream.LastSequence()+1,
		streamrelay.StreamFailed,
		data,
	)
	if err != nil {
		return err
	}

	_ = s.eventStore.Append(ctx, chatEvent)
	_ = s.publisher.Publish(ctx, chatEvent)

	return nil
}

// MonitorStream starts a goroutine that monitors a single stream for idle timeout.
// The goroutine exits when the stream becomes terminal or the context is cancelled.
func (s *TimeoutService) MonitorStream(ctx context.Context, streamID string) {
	go func() {
		ticker := time.NewTicker(5 * time.Second) // Check every 5 seconds
		defer ticker.Stop()

		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				stream, err := s.streamRepo.GetStream(ctx, streamID)
				if err != nil {
					// Stream not found - stop monitoring
					return
				}

				// Stop monitoring if terminal
				if stream.Status().IsTerminal() {
					return
				}

				// Check for idle timeout
				if s.CheckIdleTimeout(stream) {
					_ = s.HandleIdleTimeout(ctx, streamID)
					return // Stream terminated - stop monitoring
				}
			}
		}
	}()
}

// GetTimeouts returns the timeout configuration.
func (s *TimeoutService) GetTimeouts() *streamrelay.StreamTimeout {
	return s.timeouts
}

// F07: Observability service

// MetricsEmitter is the port for emitting metrics.
// This interface is defined where consumed (in the application layer) but
// implemented in the platform layer where the actual metrics backend lives.
//
// Responsibilities:
// - emit counter, gauge, and histogram metrics
// - tag metrics with relevant dimensions
// - handle metric aggregation and export
type MetricsEmitter interface {
	// EmitCounter increments a counter metric.
	EmitCounter(ctx context.Context, name string, value float64, tags map[string]string) error

	// EmitGauge sets a gauge metric to a specific value.
	EmitGauge(ctx context.Context, name string, value float64, tags map[string]string) error

	// EmitHistogram records a value in a histogram distribution.
	EmitHistogram(ctx context.Context, name string, value float64, tags map[string]string) error
}

// ObservabilityService coordinates observability for stream operations.
//
// Responsibilities:
// - track domain events for metrics and logging
// - manage stream metrics collection
// - emit metrics at appropriate lifecycle points
type ObservabilityService struct {
	metricsEmitter MetricsEmitter
}

// NewObservabilityService creates a new ObservabilityService.
func NewObservabilityService(emitter MetricsEmitter) *ObservabilityService {
	return &ObservabilityService{
		metricsEmitter: emitter,
	}
}

// EmitDomainEvent emits a domain event to metrics.
func (s *ObservabilityService) EmitDomainEvent(ctx context.Context, event *streamrelay.DomainEvent) error {
	if s.metricsEmitter == nil {
		return nil // No emitter configured
	}

	// Emit counter for the event type
	tags := event.MetricTags()
	if err := s.metricsEmitter.EmitCounter(ctx, event.MetricKey(), 1, tags); err != nil {
		return err
	}

	// Emit duration histogram if this is a terminal event
	if event.IsTerminal() && event.DurationMillis() > 0 {
		durationName := "streamrelay.stream.duration"
		if err := s.metricsEmitter.EmitHistogram(ctx, durationName, float64(event.DurationMillis()), tags); err != nil {
			return err
		}
	}

	return nil
}

// RecordStreamCreated records that a stream was created.
func (s *ObservabilityService) RecordStreamCreated(ctx context.Context, streamId, turnId, subjectId string) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamCreated,
		streamId,
		turnId,
		subjectId,
	)
	return s.EmitDomainEvent(ctx, event)
}

// RecordStreamStarted records that a stream started processing.
func (s *ObservabilityService) RecordStreamStarted(ctx context.Context, streamId, turnId, subjectId string) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamStarted,
		streamId,
		turnId,
		subjectId,
	)
	return s.EmitDomainEvent(ctx, event)
}

// RecordStreamCompleted records that a stream completed successfully.
func (s *ObservabilityService) RecordStreamCompleted(ctx context.Context, streamId, turnId, subjectId string, duration time.Duration) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamCompleted,
		streamId,
		turnId,
		subjectId,
	)
	event.SetDuration(duration)
	return s.EmitDomainEvent(ctx, event)
}

// RecordStreamFailed records that a stream failed.
func (s *ObservabilityService) RecordStreamFailed(ctx context.Context, streamId, turnId, subjectId string, failureCode string, duration time.Duration) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamFailed,
		streamId,
		turnId,
		subjectId,
	)
	event.SetFailureCode(failureCode)
	event.SetDuration(duration)
	return s.EmitDomainEvent(ctx, event)
}

// RecordStreamCancelled records that a stream was cancelled.
func (s *ObservabilityService) RecordStreamCancelled(ctx context.Context, streamId, turnId, subjectId string, duration time.Duration) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamCancelled,
		streamId,
		turnId,
		subjectId,
	)
	event.SetDuration(duration)
	return s.EmitDomainEvent(ctx, event)
}

// RecordStreamTimedOut records that a stream timed out.
func (s *ObservabilityService) RecordStreamTimedOut(ctx context.Context, streamId, turnId, subjectId string, timeoutType string) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventStreamTimedOut,
		streamId,
		turnId,
		subjectId,
	)
	event.SetMetadata("timeout_type", timeoutType)
	return s.EmitDomainEvent(ctx, event)
}

// RecordValidationFailure records that an event validation failed.
func (s *ObservabilityService) RecordValidationFailure(ctx context.Context, streamId, turnId, subjectId string, reason string) error {
	event := streamrelay.NewDomainEvent(
		streamrelay.DomainEventValidationFailed,
		streamId,
		turnId,
		subjectId,
	)
	event.SetMetadata("reason", reason)
	return s.EmitDomainEvent(ctx, event)
}

// RecordActiveStreams records the current count of active streams.
func (s *ObservabilityService) RecordActiveStreams(ctx context.Context, count int) error {
	if s.metricsEmitter == nil {
		return nil
	}
	tags := map[string]string{"state": "active"}
	return s.metricsEmitter.EmitGauge(ctx, "streamrelay.streams.active", float64(count), tags)
}
