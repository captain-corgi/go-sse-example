// Package logging provides platform-level logging functionality.
package logging

import (
	"context"
	"fmt"
	"io"
	"os"
	"sync"
	"time"
)

// contextKey is the type for context keys.
type contextKey string

const (
	requestIDKey contextKey = "request_id"
	subjectIDKey contextKey = "subject_id"
)

// WithRequestID adds a request ID to the context.
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, requestIDKey, requestID)
}

// WithSubjectID adds a subject ID to the context.
func WithSubjectID(ctx context.Context, subjectID string) context.Context {
	return context.WithValue(ctx, subjectIDKey, subjectID)
}

// Field represents a log field key-value pair.
type Field struct {
	Key   string
	Value interface{}
}

// String creates a string field.
func String(key, value string) Field {
	return Field{Key: key, Value: value}
}

// Int creates an int field.
func Int(key string, value int) Field {
	return Field{Key: key, Value: value}
}

// Err creates an error field.
func Err(err error) Field {
	return Field{Key: "error", Value: err}
}

// ContextFields extracts logging fields from the context.
func ContextFields(ctx context.Context) []Field {
	var fields []Field
	if ctx == nil {
		return fields
	}

	if requestID, ok := ctx.Value(requestIDKey).(string); ok && requestID != "" {
		fields = append(fields, String("request_id", requestID))
	}
	if subjectID, ok := ctx.Value(subjectIDKey).(string); ok && subjectID != "" {
		fields = append(fields, String("subject_id", subjectID))
	}
	return fields
}

// Logger is a simple structured logger.
type Logger struct {
	mu     sync.Mutex
	writer io.Writer
	fields []Field
}

// New creates a new Logger writing to stdout.
func New(w io.Writer) *Logger {
	if w == nil {
		w = os.Stdout
	}
	return &Logger{
		writer: w,
	}
}

// Stdout returns a logger that writes to stdout.
func Stdout() *Logger {
	return New(os.Stdout)
}

// With returns a new logger with additional fields.
func (l *Logger) With(fields ...Field) *Logger {
	return &Logger{
		writer: l.writer,
		fields: append(l.fields[:], fields...),
	}
}

// Info logs an info message.
func (l *Logger) Info(msg string, fields ...Field) {
	l.log("INFO", msg, fields)
}

// Error logs an error message.
func (l *Logger) Error(msg string, fields ...Field) {
	l.log("ERROR", msg, fields)
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, fields ...Field) {
	l.log("DEBUG", msg, fields)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, fields ...Field) {
	l.log("WARN", msg, fields)
}

// log writes a log line with the given level and message.
func (l *Logger) log(level, msg string, fields []Field) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().UTC().Format(time.RFC3339)
	allFields := append(l.fields[:], fields...)

	buf := fmt.Sprintf("%s [%s] %s", timestamp, level, msg)
	for _, f := range allFields {
		buf += fmt.Sprintf(" %s=%v", f.Key, f.Value)
	}
	buf += "\n"

	l.writer.Write([]byte(buf))
}

// InfoCtx logs an info message with context fields.
func (l *Logger) InfoCtx(ctx context.Context, msg string, fields ...Field) {
	ctxFields := ContextFields(ctx)
	allFields := append(ctxFields, fields...)
	l.Info(msg, allFields...)
}

// ErrorCtx logs an error message with context fields.
func (l *Logger) ErrorCtx(ctx context.Context, msg string, fields ...Field) {
	ctxFields := ContextFields(ctx)
	allFields := append(ctxFields, fields...)
	l.Error(msg, allFields...)
}
