package sse

import (
	"sync"
)

type ConnectionManager struct {
	connections map[string][]chan StreamMessage
	mu          sync.RWMutex
}

type StreamMessage struct {
	Type    string `json:"type"` // "chunk", "done", "error", "step"
	Content string `json:"content"`
}

var Manager = &ConnectionManager{
	connections: make(map[string][]chan StreamMessage),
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
