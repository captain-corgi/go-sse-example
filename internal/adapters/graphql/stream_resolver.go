package graphql

import (
	"context"
	"time"

	appstreamrelay "github.com/anthropics/go-sse-example/internal/application/streamrelay"
	"github.com/anthropics/go-sse-example/internal/domain/conversation"
	domainstreamrelay "github.com/anthropics/go-sse-example/internal/domain/streamrelay"
)

const (
	// keepaliveInterval is the interval for sending SSE keepalive comments.
	// Per ADR-0001, this is 15 seconds.
	keepaliveInterval = 15 * time.Second
)

// StreamResolver handles chat stream GraphQL subscriptions.
type StreamResolver struct {
	replayService *appstreamrelay.ReplayService
	chatRepo      conversation.ChatRepository
}

// NewStreamResolver creates a new StreamResolver.
func NewStreamResolver(
	replayService *appstreamrelay.ReplayService,
	chatRepo conversation.ChatRepository,
) *StreamResolver {
	return &StreamResolver{
		replayService: replayService,
		chatRepo:      chatRepo,
	}
}

// ChatEvent represents a normalized chat event for GraphQL.
type ChatEvent struct {
	StreamID   string
	Sequence   int
	EventType  string
	Timestamp  string
	Data       map[string]any
	IsTerminal bool
}

// StreamID returns the stream ID.
func (e *ChatEvent) GetStreamID() string {
	return e.StreamID
}

// Sequence returns the sequence number.
func (e *ChatEvent) GetSequence() int {
	return e.Sequence
}

// EventType returns the event type.
func (e *ChatEvent) GetEventType() string {
	return e.EventType
}

// Timestamp returns when the event was created.
func (e *ChatEvent) GetTimestamp() string {
	return e.Timestamp
}

// Data returns the event data.
func (e *ChatEvent) GetData() map[string]any {
	return e.Data
}

// IsTerminal returns whether this is a terminal event.
func (e *ChatEvent) GetIsTerminal() bool {
	return e.IsTerminal
}

// ChatStream subscribes to real-time events for a chat stream.
// Implements the GraphQL subscription with replay + live-tail and SSE keepalive.
func (r *StreamResolver) ChatStream(ctx context.Context, streamID string, afterSequence int) (<-chan *ChatEvent, error) {
	// Verify authentication
	subject, err := RequireSubject(ctx)
	if err != nil {
		return nil, err
	}

	// Create output channel with buffer for SSE delivery
	out := make(chan *ChatEvent, 100)

	// Subscribe using ReplayService
	result, err := r.replayService.Subscribe(ctx, appstreamrelay.SubscribeInput{
		Subject:       subject,
		StreamID:      streamID,
		AfterSequence: afterSequence,
	})
	if err != nil {
		return nil, err
	}

	// Start the subscription goroutine with keepalive
	go r.subscriptionLoop(ctx, result.EventChan, out, result.Cancel)

	return out, nil
}

// subscriptionLoop manages the subscription with keepalive and SSE formatting.
func (r *StreamResolver) subscriptionLoop(
	ctx context.Context,
	domainChan <-chan *domainstreamrelay.ChatEvent,
	out chan<- *ChatEvent,
	cancelFunc func(),
) {
	defer close(out)
	defer cancelFunc()

	// Create a ticker for keepalive
	keepalive := time.NewTicker(keepaliveInterval)
	defer keepalive.Stop()

	for {
		select {
		case event, ok := <-domainChan:
			if !ok {
				// Domain channel closed
				return
			}

			// Convert domain event to GraphQL event
			graphqlEvent := domainEventToGraphQLEvent(event)

			// Send to client
			select {
			case out <- graphqlEvent:
				// Close after delivering terminal event
				if graphqlEvent.IsTerminal {
					return
				}
			case <-ctx.Done():
				return
			}

		case <-keepalive.C:
			// Send SSE keepalive
			select {
			case out <- &ChatEvent{
				EventType:  "keepalive",
				IsTerminal: false,
			}:
			case <-ctx.Done():
				return
			}

		case <-ctx.Done():
			return
		}
	}
}

// CancelStream cancels an active chat stream.
func (r *StreamResolver) CancelStream(ctx context.Context, streamID string) (bool, error) {
	_, err := RequireSubject(ctx)
	if err != nil {
		return false, err
	}

	// TODO: Implement actual cancellation via StreamCoordinator
	// For now, this is a placeholder
	return true, nil
}

// domainEventToGraphQLEvent converts a domain ChatEvent to a GraphQL ChatEvent.
func domainEventToGraphQLEvent(event *domainstreamrelay.ChatEvent) *ChatEvent {
	return &ChatEvent{
		StreamID:   event.StreamID(),
		Sequence:   event.Sequence(),
		EventType:  string(event.EventType()),
		Timestamp:  event.Timestamp().Format("2006-01-02T15:04:05Z07:00"),
		Data:       event.Data(),
		IsTerminal: event.IsTerminal(),
	}
}
