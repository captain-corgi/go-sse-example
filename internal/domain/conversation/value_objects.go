package conversation

// SessionStatus represents the lifecycle state of a ChatSession.
type SessionStatus string

const (
	// SessionStatusActive is the default state for new sessions that can accept turns.
	SessionStatusActive SessionStatus = "active"
	// SessionStatusArchived is for sessions that are read-only.
	SessionStatusArchived SessionStatus = "archived"
	// SessionStatusDeleted is for sessions that have been soft-deleted.
	SessionStatusDeleted SessionStatus = "deleted"
)

// IsValid returns true if the status is a known valid status.
func (s SessionStatus) IsValid() bool {
	switch s {
	case SessionStatusActive, SessionStatusArchived, SessionStatusDeleted:
		return true
	default:
		return false
	}
}

// String returns the string representation of the status.
func (s SessionStatus) String() string {
	return string(s)
}

// CanAcceptTurns returns true if sessions in this state can accept new turns.
func (s SessionStatus) CanAcceptTurns() bool {
	return s == SessionStatusActive
}

// TurnStatus represents the lifecycle state of a ChatTurn.
type TurnStatus string

const (
	// TurnStatusPending is the initial state when a turn is created.
	TurnStatusPending TurnStatus = "pending"
	// TurnStatusInProgress means the turn is being processed by the AI.
	TurnStatusInProgress TurnStatus = "in_progress"
	// TurnStatusCompleted means the turn completed successfully.
	TurnStatusCompleted TurnStatus = "completed"
	// TurnStatusFailed means the turn failed with a terminal error.
	TurnStatusFailed TurnStatus = "failed"
	// TurnStatusCancelled means the turn was cancelled by the user.
	TurnStatusCancelled TurnStatus = "cancelled"
)

// IsValid returns true if the status is a known valid status.
func (t TurnStatus) IsValid() bool {
	switch t {
	case TurnStatusPending, TurnStatusInProgress, TurnStatusCompleted, TurnStatusFailed, TurnStatusCancelled:
		return true
	default:
		return false
	}
}

// String returns the string representation of the status.
func (t TurnStatus) String() string {
	return string(t)
}

// IsTerminal returns true if this status is a terminal state (no further transitions).
func (t TurnStatus) IsTerminal() bool {
	return t == TurnStatusCompleted || t == TurnStatusFailed || t == TurnStatusCancelled
}

// IsInProgress returns true if the turn is currently being processed.
func (t TurnStatus) IsInProgress() bool {
	return t == TurnStatusInProgress
}
