// Package conversation provides adapter implementations for the Conversation bounded context.
package conversation

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/anthropics/go-sse-example/internal/domain/conversation"
)

// SessionIDPrefix is the prefix for session IDs.
const SessionIDPrefix = "sess_"

// TurnIDPrefix is the prefix for turn IDs.
const TurnIDPrefix = "turn_"

// InMemoryChatRepository is an in-memory implementation of ChatRepository.
// This is suitable for testing and development but not for production use.
// Data is lost when the process exits.
type InMemoryChatRepository struct {
	mu        sync.RWMutex
	sessions  map[string]*conversation.ChatSession
	turns     map[string]*conversation.ChatTurn
	turnsBySession map[string][]*conversation.ChatTurn
	// Index for client request ID lookups: subjectId:sessionId:clientRequestId -> turnId
	clientRequestIndex map[string]string
}

// NewInMemoryChatRepository creates a new InMemoryChatRepository.
func NewInMemoryChatRepository() *InMemoryChatRepository {
	return &InMemoryChatRepository{
		sessions:          make(map[string]*conversation.ChatSession),
		turns:              make(map[string]*conversation.ChatTurn),
		turnsBySession:     make(map[string][]*conversation.ChatTurn),
		clientRequestIndex: make(map[string]string),
	}
}

// CreateSession saves a new chat session.
func (r *InMemoryChatRepository) CreateSession(ctx context.Context, session *conversation.ChatSession) error {
	if session == nil {
		return conversation.ErrInvalidSessionID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	r.sessions[session.SessionID()] = session
	r.turnsBySession[session.SessionID()] = []*conversation.ChatTurn{}

	return nil
}

// GetSession retrieves a session by ID.
func (r *InMemoryChatRepository) GetSession(ctx context.Context, sessionId string) (*conversation.ChatSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	session, exists := r.sessions[sessionId]
	if !exists {
		return nil, conversation.ErrSessionNotFound
	}
	return session, nil
}

// ListSessions retrieves sessions for a subject with pagination.
// The after parameter is a cursor for pagination (session ID).
// Returns sessions ordered by createdAt descending (most recent first).
func (r *InMemoryChatRepository) ListSessions(ctx context.Context, subjectId string, after string, limit int) ([]*conversation.ChatSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	// Filter sessions by subjectId
	var userSessions []*conversation.ChatSession
	for _, s := range r.sessions {
		if s.SubjectID() == subjectId {
			userSessions = append(userSessions, s)
		}
	}

	// Sort by createdAt descending (simple bubble sort for small datasets)
	for i := 0; i < len(userSessions)-1; i++ {
		for j := 0; j < len(userSessions)-i-1; j++ {
			if userSessions[j].CreatedAt().Before(userSessions[j+1].CreatedAt()) {
				userSessions[j], userSessions[j+1] = userSessions[j+1], userSessions[j]
			}
		}
	}

	// Apply pagination cursor
	var result []*conversation.ChatSession
	startIncluding := after == ""

	for _, s := range userSessions {
		if !startIncluding {
			if s.SessionID() == after {
				startIncluding = true
			}
			continue
		}

		result = append(result, s)
		if len(result) >= limit {
			break
		}
	}

	return result, nil
}

// UpdateSession modifies an existing session.
func (r *InMemoryChatRepository) UpdateSession(ctx context.Context, session *conversation.ChatSession) error {
	if session == nil {
		return conversation.ErrInvalidSessionID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.sessions[session.SessionID()]; !exists {
		return conversation.ErrSessionNotFound
	}

	r.sessions[session.SessionID()] = session
	return nil
}

// CreateTurn saves a new chat turn.
func (r *InMemoryChatRepository) CreateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	if turn == nil {
		return conversation.ErrInvalidTurnID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	// Verify session exists
	if _, exists := r.sessions[turn.SessionID()]; !exists {
		return conversation.ErrInvalidSessionID
	}

	r.turns[turn.TurnID()] = turn
	r.turnsBySession[turn.SessionID()] = append(r.turnsBySession[turn.SessionID()], turn)

	// Index by client request ID for idempotency checks
	// Format: subjectId:sessionId:clientRequestId -> turnId
	// We need to get the subjectId from the session
	session := r.sessions[turn.SessionID()]
	indexKey := fmt.Sprintf("%s:%s:%s", session.SubjectID(), turn.SessionID(), turn.ClientRequestID())
	r.clientRequestIndex[indexKey] = turn.TurnID()

	return nil
}

// GetTurn retrieves a turn by ID.
func (r *InMemoryChatRepository) GetTurn(ctx context.Context, turnId string) (*conversation.ChatTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	turn, exists := r.turns[turnId]
	if !exists {
		return nil, conversation.ErrTurnNotFound
	}
	return turn, nil
}

// ListTurns retrieves turns for a session.
// Returns turns ordered by createdAt ascending (oldest first).
func (r *InMemoryChatRepository) ListTurns(ctx context.Context, sessionId string, limit int) ([]*conversation.ChatTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	turns, exists := r.turnsBySession[sessionId]
	if !exists {
		return []*conversation.ChatTurn{}, nil
	}

	// Sort by createdAt ascending (oldest first)
	sorted := make([]*conversation.ChatTurn, len(turns))
	copy(sorted, turns)
	for i := 0; i < len(sorted)-1; i++ {
		for j := 0; j < len(sorted)-i-1; j++ {
			if sorted[j].CreatedAt().After(sorted[j+1].CreatedAt()) {
				sorted[j], sorted[j+1] = sorted[j+1], sorted[j]
			}
		}
	}

	// Apply limit
	if limit > 0 && len(sorted) > limit {
		sorted = sorted[:limit]
	}

	return sorted, nil
}

// UpdateTurn modifies an existing turn.
func (r *InMemoryChatRepository) UpdateTurn(ctx context.Context, turn *conversation.ChatTurn) error {
	if turn == nil {
		return conversation.ErrInvalidTurnID
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.turns[turn.TurnID()]; !exists {
		return conversation.ErrTurnNotFound
	}

	r.turns[turn.TurnID()] = turn

	// Update in session list
	for i, t := range r.turnsBySession[turn.SessionID()] {
		if t.TurnID() == turn.TurnID() {
			r.turnsBySession[turn.SessionID()][i] = turn
			break
		}
	}

	return nil
}

// GetTurnByClientRequestID finds a turn by its client request ID within a session.
func (r *InMemoryChatRepository) GetTurnByClientRequestID(ctx context.Context, subjectId string, sessionId string, clientRequestId string) (*conversation.ChatTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	indexKey := fmt.Sprintf("%s:%s:%s", subjectId, sessionId, clientRequestId)
	turnId, exists := r.clientRequestIndex[indexKey]
	if !exists {
		return nil, conversation.ErrTurnNotFound
	}

	turn, exists := r.turns[turnId]
	if !exists {
		return nil, conversation.ErrTurnNotFound
	}

	return turn, nil
}

// Verify that InMemoryChatRepository implements ChatRepository interface
var _ conversation.ChatRepository = (*InMemoryChatRepository)(nil)

// GenerateSessionID generates a unique session ID.
func GenerateSessionID() string {
	return SessionIDPrefix + randomString(16)
}

// GenerateTurnID generates a unique turn ID.
func GenerateTurnID() string {
	return TurnIDPrefix + randomString(16)
}

// randomString generates a random string of the given length.
// This is a simple implementation for development - not cryptographically secure.
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[i%len(charset)]
	}
	return string(b)
}

// Simple unique ID generator using a counter (for deterministic tests)
var (
	sessionCounter int
	turnCounter    int
	counterMu      sync.Mutex
)

// NextSessionID generates a deterministic session ID for testing.
func NextSessionID() string {
	counterMu.Lock()
	defer counterMu.Unlock()
	sessionCounter++
	return fmt.Sprintf("%s%04d", SessionIDPrefix, sessionCounter)
}

// NextTurnID generates a deterministic turn ID for testing.
func NextTurnID() string {
	counterMu.Lock()
	defer counterMu.Unlock()
	turnCounter++
	return fmt.Sprintf("%s%04d", TurnIDPrefix, turnCounter)
}

// ResetCounters resets the ID generation counters (for testing).
func ResetCounters() {
	counterMu.Lock()
	defer counterMu.Unlock()
	sessionCounter = 0
	turnCounter = 0
}

// SessionIDFrom turns a string into a session ID if it looks like one.
func SessionIDFrom(id string) string {
	if strings.HasPrefix(id, SessionIDPrefix) {
		return id
	}
	return SessionIDPrefix + id
}
