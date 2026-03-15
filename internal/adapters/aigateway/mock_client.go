package aigateway

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/anthropics/go-sse-example/internal/domain/aigateway"
)

// MockAIStreamClient is a mock implementation of aigateway.AIStreamClient for testing.
// It simulates SSE streams using in-memory event queues.
type MockAIStreamClient struct {
	mu       sync.Mutex
	streams  map[string]*mockStreamHandle
	baseURL  string
	apiToken string
}

// NewMockAIStreamClient creates a new MockAIStreamClient.
func NewMockAIStreamClient() *MockAIStreamClient {
	return &MockAIStreamClient{
		streams: make(map[string]*mockStreamHandle),
	}
}

// SubmitRequest submits a request and returns a mock SSE stream handle.
// The stream can be controlled using QueueEvent and CompleteStream.
func (m *MockAIStreamClient) SubmitRequest(ctx context.Context, req *aigateway.AIRequest) (aigateway.AIResponseHandle, error) {
	if req == nil {
		return nil, fmt.Errorf("nil request")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	handle := &mockStreamHandle{
		streamID:   req.StreamID,
		client:     m,
		eventQueue: make(chan *aigateway.AIStreamEvent, 100),
		done:       make(chan struct{}),
	}

	m.streams[req.StreamID] = handle

	return handle, nil
}

// CancelStream cancels an active stream.
// If the stream doesn't exist, returns nil (idempotent cancellation).
func (m *MockAIStreamClient) CancelStream(ctx context.Context, streamId string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if handle, ok := m.streams[streamId]; ok {
		handle.Close()
		delete(m.streams, streamId)
	}
	// Return nil even if stream doesn't exist - cancellation is idempotent
	return nil
}

// QueueEvent queues an event to be delivered to the stream.
// This is a test helper for controlling mock stream behavior.
func (m *MockAIStreamClient) QueueEvent(streamId string, eventType string, data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	handle, ok := m.streams[streamId]
	if !ok {
		return fmt.Errorf("stream not found: %s", streamId)
	}

	select {
	case handle.eventQueue <- &aigateway.AIStreamEvent{
		Type: eventType,
		Data: data,
	}: return nil
	case <-handle.done:
		return fmt.Errorf("stream is closed")
	}
}

// CompleteStream marks the stream as complete.
func (m *MockAIStreamClient) CompleteStream(streamId string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if handle, ok := m.streams[streamId]; ok {
		close(handle.eventQueue)
		close(handle.done)
	}
}

// FailStream marks the stream as failed with an error.
func (m *MockAIStreamClient) FailStream(streamId string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if handle, ok := m.streams[streamId]; ok {
		handle.failErr = err
		close(handle.eventQueue)
		close(handle.done)
	}
}

// mockStreamHandle implements aigateway.AIResponseHandle for mock streams.
type mockStreamHandle struct {
	streamID   string
	client     *MockAIStreamClient
	eventQueue chan *aigateway.AIStreamEvent
	done       chan struct{}
	failErr    error
	mu         sync.Mutex
	closed     bool
	seq        int
}

// StreamID returns the associated stream ID.
func (h *mockStreamHandle) StreamID() string {
	return h.streamID
}

// Next returns the next event from the mock stream.
func (h *mockStreamHandle) Next() (*aigateway.AIStreamEvent, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil, io.EOF
	}

	select {
	case event, ok := <-h.eventQueue:
		if !ok {
			h.closed = true
			if h.failErr != nil {
				return nil, h.failErr
			}
			return nil, io.EOF
		}
		h.seq++
		event.Sequence = h.seq
		return event, nil
	case <-h.done:
		h.closed = true
		return nil, io.EOF
	}
}

// Close closes the mock stream.
func (h *mockStreamHandle) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil
	}

	h.closed = true
	close(h.eventQueue)
	close(h.done)

	h.client.mu.Lock()
	delete(h.client.streams, h.streamID)
	h.client.mu.Unlock()

	return nil
}

// Cancel cancels the mock stream.
func (h *mockStreamHandle) Cancel() error {
	return h.Close()
}

// Verify MockAIStreamClient implements aigateway.AIStreamClient
var _ aigateway.AIStreamClient = (*MockAIStreamClient)(nil)

// Verify mockStreamHandle implements aigateway.AIResponseHandle
var _ aigateway.AIResponseHandle = (*mockStreamHandle)(nil)
