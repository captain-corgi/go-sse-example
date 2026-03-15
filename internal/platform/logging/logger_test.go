// Package logging provides platform-level logging functionality.
package logging

import (
	"bytes"
	"context"
	"testing"
)

func TestLogger_Info(t *testing.T) {
	tests := []struct {
		name    string
		msg     string
		fields  []Field
		wantMsg string
	}{
		{
			name:    "logs info message",
			msg:     "test message",
			fields:  nil,
			wantMsg: "test message",
		},
		{
			name:    "logs info message with field",
			msg:     "test message",
			fields:  []Field{String("key", "value")},
			wantMsg: "test message",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := New(&buf)
			logger.Info(tt.msg, tt.fields...)
			output := buf.String()
			if output == "" {
				t.Error("expected non-empty output")
			}
			if !contains(output, tt.wantMsg) {
				t.Errorf("expected output to contain %q, got %q", tt.wantMsg, output)
			}
		})
	}
}

func TestLogger_Error(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf)
	logger.Error("error message", String("key", "value"))
	output := buf.String()
	if output == "" {
		t.Error("expected non-empty output")
	}
	if !contains(output, "error message") {
		t.Errorf("expected output to contain %q, got %q", "error message", output)
	}
}

func TestLogger_With(t *testing.T) {
	var buf bytes.Buffer
	logger := New(&buf).With(String("service", "test"))
	logger.Info("message")
	output := buf.String()
	if !contains(output, "service") || !contains(output, "test") {
		t.Errorf("expected output to contain service field, got %q", output)
	}
}

func TestContextFields(t *testing.T) {
	tests := []struct {
		name     string
		setupCtx func() context.Context
		wantKeys []string
	}{
		{
			name: "context with request id",
			setupCtx: func() context.Context {
				return WithRequestID(context.Background(), "req-123")
			},
			wantKeys: []string{"request_id"},
		},
		{
			name: "context with subject id",
			setupCtx: func() context.Context {
				return WithSubjectID(context.Background(), "user-456")
			},
			wantKeys: []string{"subject_id"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := tt.setupCtx()
			fields := ContextFields(ctx)
			if len(fields) != len(tt.wantKeys) {
				t.Errorf("expected %d fields, got %d", len(tt.wantKeys), len(fields))
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
