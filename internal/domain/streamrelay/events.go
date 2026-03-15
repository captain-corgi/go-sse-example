// Package streamrelay implements the StreamRelay bounded context.
//
// This file contains domain events for observability (F07).
// These events represent significant state changes that should be
// tracked for metrics, logs, and traces.
package streamrelay

import "time"

// DomainEventType represents the type of a domain event.
type DomainEventType string

const (
	// DomainEventStreamCreated is emitted when a new stream is created.
	DomainEventStreamCreated DomainEventType = "stream.created"
	// DomainEventStreamStarted is emitted when a stream begins active processing.
	DomainEventStreamStarted DomainEventType = "stream.started"
	// DomainEventStreamCompleted is emitted when a stream completes successfully.
	DomainEventStreamCompleted DomainEventType = "stream.completed"
	// DomainEventStreamFailed is emitted when a stream fails.
	DomainEventStreamFailed DomainEventType = "stream.failed"
	// DomainEventStreamCancelled is emitted when a stream is cancelled.
	DomainEventStreamCancelled DomainEventType = "stream.cancelled"
	// DomainEventStreamTimedOut is emitted when a stream times out.
	DomainEventStreamTimedOut DomainEventType = "stream.timed_out"
	// DomainEventValidationFailed is emitted when event validation fails.
	DomainEventValidationFailed DomainEventType = "validation.failed"
)

// String returns the string representation of the event type.
func (e DomainEventType) String() string {
	return string(e)
}

// DomainEvent represents a significant domain state change.
// These events are used for observability - metrics, logging, and tracing.
type DomainEvent struct {
	eventType      DomainEventType
	streamId       string
	turnId         string
	subjectId      string
	timestamp      time.Time
	metadata       map[string]string
	failureCode    string
	durationMillis  int64
}

// NewDomainEvent creates a new domain event.
func NewDomainEvent(eventType DomainEventType, streamId, turnId, subjectId string) *DomainEvent {
	return &DomainEvent{
		eventType: eventType,
		streamId:  streamId,
		turnId:    turnId,
		subjectId: subjectId,
		timestamp: time.Now(),
		metadata:  make(map[string]string),
	}
}

// EventType returns the type of the domain event.
func (e *DomainEvent) EventType() DomainEventType {
	return e.eventType
}

// StreamID returns the stream ID associated with this event.
func (e *DomainEvent) StreamID() string {
	return e.streamId
}

// TurnID returns the turn ID associated with this event.
func (e *DomainEvent) TurnID() string {
	return e.turnId
}

// SubjectID returns the subject ID associated with this event.
func (e *DomainEvent) SubjectID() string {
	return e.subjectId
}

// Timestamp returns when the event occurred.
func (e *DomainEvent) Timestamp() time.Time {
	return e.timestamp
}

// Metadata returns the event metadata.
func (e *DomainEvent) Metadata() map[string]string {
	return e.metadata
}

// SetMetadata sets a metadata key-value pair.
func (e *DomainEvent) SetMetadata(key, value string) {
	e.metadata[key] = value
}

// GetMetadata returns the metadata value for a key, or empty string if not set.
func (e *DomainEvent) GetMetadata(key string) string {
	return e.metadata[key]
}

// FailureCode returns the failure code if this is a failure event.
func (e *DomainEvent) FailureCode() string {
	return e.failureCode
}

// SetFailureCode sets the failure code for this event.
func (e *DomainEvent) SetFailureCode(code string) {
	e.failureCode = code
}

// DurationMillis returns the duration of the operation in milliseconds.
func (e *DomainEvent) DurationMillis() int64 {
	return e.durationMillis
}

// SetDuration sets the duration of the operation.
func (e *DomainEvent) SetDuration(d time.Duration) {
	e.durationMillis = d.Milliseconds()
}

// IsFailure returns true if this is a failure event.
func (e *DomainEvent) IsFailure() bool {
	return e.eventType == DomainEventStreamFailed ||
		e.eventType == DomainEventStreamTimedOut ||
		e.eventType == DomainEventValidationFailed
}

// IsTerminal returns true if this is a terminal event (ends the stream).
func (e *DomainEvent) IsTerminal() bool {
	return e.eventType == DomainEventStreamCompleted ||
		e.eventType == DomainEventStreamFailed ||
		e.eventType == DomainEventStreamCancelled ||
		e.eventType == DomainEventStreamTimedOut
}

// MetricKey returns a string suitable for use as a metric key.
func (e *DomainEvent) MetricKey() string {
	return "streamrelay." + string(e.eventType)
}

// MetricTags returns tags for use in metrics.
func (e *DomainEvent) MetricTags() map[string]string {
	tags := make(map[string]string)
	tags["stream_id"] = e.streamId
	if e.turnId != "" {
		tags["turn_id"] = e.turnId
	}
	if e.subjectId != "" {
		tags["subject_id"] = e.subjectId
	}
	if e.failureCode != "" {
		tags["failure_code"] = e.failureCode
	}
	for k, v := range e.metadata {
		tags[k] = v
	}
	return tags
}

// F07: Stream metrics

// StreamMetrics represents collected metrics for a stream.
type StreamMetrics struct {
	StreamID         string
	TurnID           string
	SubjectID        string
	StartTime        time.Time
	EndTime          *time.Time
	EventCount       int
	ByteCount        int64
	TerminalStatus   string
	FailureReason    string
	DurationMillis   int64
}

// NewStreamMetrics creates a new stream metrics collector.
func NewStreamMetrics(streamId, turnId, subjectId string) *StreamMetrics {
	return &StreamMetrics{
		StreamID:   streamId,
		TurnID:     turnId,
		SubjectID:  subjectId,
		StartTime:  time.Now(),
		EventCount: 0,
		ByteCount:  0,
	}
}

// RecordEvent records that an event was processed.
func (m *StreamMetrics) RecordEvent() {
	m.EventCount++
}

// RecordBytes records that bytes were processed.
func (m *StreamMetrics) RecordBytes(bytes int64) {
	m.ByteCount += bytes
}

// Complete marks the stream as completed with the given status.
func (m *StreamMetrics) Complete(status string) {
	m.TerminalStatus = status
	now := time.Now()
	m.EndTime = &now
	m.DurationMillis = now.Sub(m.StartTime).Milliseconds()
}

// SetFailure sets the failure reason.
func (m *StreamMetrics) SetFailure(reason string) {
	m.FailureReason = reason
	m.Complete("failed")
}

// Duration returns the duration of the stream.
// Returns 0 if the stream hasn't ended.
func (m *StreamMetrics) Duration() time.Duration {
	if m.EndTime == nil {
		return 0
	}
	return m.EndTime.Sub(m.StartTime)
}

// IsTerminal returns true if the stream has reached a terminal state.
func (m *StreamMetrics) IsTerminal() bool {
	return m.TerminalStatus != ""
}
