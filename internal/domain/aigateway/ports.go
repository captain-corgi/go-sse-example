package aigateway

import (
	"context"
)

// AIStreamClient is the port for interacting with the upstream AI service.
//
// This interface is defined where consumed (in the application layer) but
// implemented in the adapters layer (e.g., HTTP/SSE client).
//
// Responsibilities:
// - submit requests to the upstream REST endpoint
// - open SSE streams and return a handle for reading events
// - send cancellation requests to active streams
type AIStreamClient interface {
	// SubmitRequest submits a request to the upstream AI service and opens an SSE stream.
	// Returns a handle for reading normalized events from the stream.
	// Returns an error if the request fails or the stream cannot be established.
	SubmitRequest(ctx context.Context, req *AIRequest) (AIResponseHandle, error)

	// CancelStream sends a cancellation request for the given stream ID.
	// Returns an error if the cancellation request fails.
	CancelStream(ctx context.Context, streamId string) error
}
