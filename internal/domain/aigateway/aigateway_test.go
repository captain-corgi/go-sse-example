package aigateway

import (
	"testing"
)

// Test AIRequest construction and validation

func TestAIRequest(t *testing.T) {
	t.Run("construction: valid request with all fields", func(t *testing.T) {
		temperature := 0.7
		maxTokens := 1000

		req := &AIRequest{
			StreamID:    "stream-123",
			Messages:    []AIMessage{{Role: "user", Content: "hello"}},
			Model:       "gpt-4",
			Temperature: &temperature,
			MaxTokens:   &maxTokens,
		}

		if req.StreamID != "stream-123" {
			t.Errorf("expected StreamID 'stream-123', got '%s'", req.StreamID)
		}
		if len(req.Messages) != 1 {
			t.Errorf("expected 1 message, got %d", len(req.Messages))
		}
	})

	t.Run("construction: valid request with optional fields nil", func(t *testing.T) {
		req := &AIRequest{
			StreamID: "stream-456",
			Messages: []AIMessage{
				{Role: "system", Content: "you are helpful"},
				{Role: "user", Content: "test"},
			},
			Model: "gpt-3.5-turbo",
		}

		if req.Temperature != nil {
			t.Error("expected Temperature to be nil")
		}
		if req.MaxTokens != nil {
			t.Error("expected MaxTokens to be nil")
		}
	})
}

// Test AIStreamEvent

func TestAIStreamEvent(t *testing.T) {
	t.Run("construction: event with all fields", func(t *testing.T) {
		event := &AIStreamEvent{
			Type:     "delta",
			Data:     []byte(`{"content": "hello"}`),
			Sequence: 1,
		}

		if event.Type != "delta" {
			t.Errorf("expected Type 'delta', got '%s'", event.Type)
		}
		if event.Sequence != 1 {
			t.Errorf("expected Sequence 1, got %d", event.Sequence)
		}
	})
}
