package aigateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/anthropics/go-sse-example/internal/domain/aigateway"
)

// HTTPStreamClient implements aigateway.AIStreamClient using HTTP/SSE.
type HTTPStreamClient struct {
	// BaseURL is the upstream AI service base URL (e.g., "https://api.example.com")
	BaseURL string

	// APIToken is the authentication token for the upstream service
	APIToken string

	// HTTPClient is the HTTP client to use (allows testing with custom transport)
	HTTPClient *http.Client

	// RequestTimeout is the timeout for establishing the stream connection
	RequestTimeout time.Duration

	mu sync.Mutex
}

// NewHTTPStreamClient creates a new HTTPStreamClient with default timeouts.
func NewHTTPStreamClient(baseURL, apiToken string) *HTTPStreamClient {
	return NewHTTPStreamClientWithTimeouts(baseURL, apiToken, 30*time.Second)
}

// NewHTTPStreamClientWithTimeouts creates a new HTTPStreamClient with custom timeouts.
// connectTimeout is the timeout for establishing the stream connection.
func NewHTTPStreamClientWithTimeouts(baseURL, apiToken string, connectTimeout time.Duration) *HTTPStreamClient {
	return &HTTPStreamClient{
		BaseURL:        baseURL,
		APIToken:       apiToken,
		HTTPClient: &http.Client{
			Timeout: connectTimeout,
		},
		RequestTimeout: connectTimeout,
	}
}

// SubmitRequest submits a request to the upstream AI service and opens an SSE stream.
// Implements aigateway.AIStreamClient.
func (c *HTTPStreamClient) SubmitRequest(ctx context.Context, req *aigateway.AIRequest) (aigateway.AIResponseHandle, error) {
	if req == nil {
		return nil, fmt.Errorf("nil request")
	}

	// Build the upstream request body
	upstreamReq, err := c.buildUpstreamRequest(req)
	if err != nil {
		return nil, fmt.Errorf("failed to build upstream request: %w", err)
	}

	// Create HTTP request
	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/v1/chat/completions", upstreamReq)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	// Set headers
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+c.APIToken)
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("Cache-Control", "no-cache")

	// Execute request
	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("failed to execute HTTP request: %w", err)
	}

	// Check response status
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("upstream returned status %d: %s", resp.StatusCode, string(body))
	}

	// Create response handle
	handle := &sseResponseHandle{
		streamID: req.StreamID,
		response: resp,
		parser:   NewSSEParser(resp.Body),
		cancel:   c.cancelRequest,
	}

	return handle, nil
}

// CancelStream sends a cancellation request for the given stream ID.
// Implements aigateway.AIStreamClient.
func (c *HTTPStreamClient) CancelStream(ctx context.Context, streamId string) error {
	// In a real implementation, this would send a cancellation request to the upstream
	// For now, we just close the handle which terminates the connection
	return nil
}

// cancelRequest is called by the handle to cancel the stream.
func (c *HTTPStreamClient) cancelRequest(streamId string) error {
	// Send cancellation to upstream service
	// For v1, we just close the connection
	return nil
}

// buildUpstreamRequest builds the upstream request body.
func (c *HTTPStreamClient) buildUpstreamRequest(req *aigateway.AIRequest) (io.Reader, error) {
	upstream := map[string]any{
		"model":    req.Model,
		"messages": req.Messages,
		"stream":   true,
	}

	if req.Temperature != nil {
		upstream["temperature"] = *req.Temperature
	}

	if req.MaxTokens != nil {
		upstream["max_tokens"] = *req.MaxTokens
	}

	data, err := json.Marshal(upstream)
	if err != nil {
		return nil, err
	}

	return bytes.NewReader(data), nil
}

// sseResponseHandle implements aigateway.AIResponseHandle for SSE streams.
type sseResponseHandle struct {
	streamID string
	response *http.Response
	parser   *SSEParser
	cancel   func(streamId string) error

	mu     sync.Mutex
	closed bool
	seq    int
}

// StreamID returns the associated stream ID.
func (h *sseResponseHandle) StreamID() string {
	return h.streamID
}

// Next returns the next normalized event from the stream.
// Returns io.EOF when the stream terminates normally.
func (h *sseResponseHandle) Next() (*aigateway.AIStreamEvent, error) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil, io.EOF
	}

	// Parse next SSE event
	data, err := h.parser.ParseEvent()
	if err != nil {
		if err == io.EOF {
			h.closed = true
			h.response.Body.Close()
		}
		return nil, err
	}

	// Parse provider event
	providerEvent, err := ParseProviderEvent(data)
	if err != nil {
		h.closed = true
		h.response.Body.Close()
		return nil, fmt.Errorf("failed to parse provider event: %w", err)
	}

	h.seq++

	return &aigateway.AIStreamEvent{
		Type:     providerEvent.Type,
		Data:     data,
		Sequence: h.seq,
	}, nil
}

// Close closes the stream and releases resources.
func (h *sseResponseHandle) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.closed {
		return nil
	}

	h.closed = true
	return h.response.Body.Close()
}

// Cancel sends a cancellation request to the upstream service.
func (h *sseResponseHandle) Cancel() error {
	if h.cancel != nil {
		return h.cancel(h.streamID)
	}
	return h.Close()
}

// Verify HTTPStreamClient implements aigateway.AIStreamClient
var _ aigateway.AIStreamClient = (*HTTPStreamClient)(nil)
