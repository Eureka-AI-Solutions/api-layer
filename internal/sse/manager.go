package sse

import (
	"sync"
	"time"
)

const pendingTTL = 30 * time.Minute

// pending is what has been emitted for an answer that is still being generated,
// so a browser that (re)connects mid-answer can catch up.
type pending struct {
	sessionID string
	started   time.Time
	steps     []StreamMessage
	chunks    []StreamMessage
}

type ConnectionManager struct {
	connections map[string][]chan StreamMessage
	pending     map[string]*pending
	mu          sync.RWMutex
}

type StreamMessage struct {
	Type    string `json:"type"` // "chunk", "done", "error", "step"
	Content string `json:"content"`
}

var Manager = &ConnectionManager{
	connections: make(map[string][]chan StreamMessage),
	pending:     make(map[string]*pending),
}

// Track records msg against an in-flight answer; done/error ends tracking.
func (m *ConnectionManager) Track(sessionID, messageID string, msg StreamMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pending == nil {
		m.pending = make(map[string]*pending)
	}
	now := time.Now()
	for id, p := range m.pending {
		if now.Sub(p.started) > pendingTTL {
			delete(m.pending, id)
		}
	}
	switch msg.Type {
	case "done", "error":
		delete(m.pending, messageID)
	case "step", "chunk":
		p := m.pending[messageID]
		if p == nil {
			p = &pending{sessionID: sessionID, started: now}
			m.pending[messageID] = p
		}
		if msg.Type == "step" {
			p.steps = append(p.steps, msg)
		} else {
			p.chunks = append(p.chunks, msg)
		}
	}
}

// PendingMessage reports the answer still being generated for a session, if any.
func (m *ConnectionManager) PendingMessage(sessionID string) (string, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for id, p := range m.pending {
		if p.sessionID == sessionID {
			return id, true
		}
	}
	return "", false
}

// AddConnectionWithReplay subscribes ch and returns everything already emitted
// for id, in order, so the caller can write it before live messages arrive.
func (m *ConnectionManager) AddConnectionWithReplay(id string, ch chan StreamMessage) []StreamMessage {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.connections[id] == nil {
		m.connections[id] = []chan StreamMessage{}
	}
	m.connections[id] = append(m.connections[id], ch)
	p := m.pending[id]
	if p == nil {
		return nil
	}
	out := make([]StreamMessage, 0, len(p.steps)+len(p.chunks))
	out = append(out, p.steps...)
	out = append(out, p.chunks...)
	return out
}

func (m *ConnectionManager) AddConnection(id string, ch chan StreamMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.connections[id] == nil {
		m.connections[id] = []chan StreamMessage{}
	}
	m.connections[id] = append(m.connections[id], ch)
}

func (m *ConnectionManager) RemoveConnection(id string, ch chan StreamMessage) {
	m.mu.Lock()
	defer m.mu.Unlock()

	conns := m.connections[id]
	for i, c := range conns {
		if c == ch {
			m.connections[id] = append(conns[:i], conns[i+1:]...)
			break
		}
	}

	if len(m.connections[id]) == 0 {
		delete(m.connections, id)
	}
}

// Broadcast delivers msg to every connection subscribed to id. Subscribers that
// are not reading are skipped rather than blocking the sender, so one stalled
// browser cannot hold up generation.
func (m *ConnectionManager) Broadcast(id string, msg StreamMessage) {
	// Copy the contents, not just the slice header: RemoveConnection rewrites the
	// backing array in place, so iterating the shared array after releasing the
	// lock is a data race against any concurrent add or remove.
	m.mu.RLock()
	subscribers := make([]chan StreamMessage, len(m.connections[id]))
	copy(subscribers, m.connections[id])
	m.mu.RUnlock()

	for _, ch := range subscribers {
		select {
		case ch <- msg:
		default:
		}
	}
}
