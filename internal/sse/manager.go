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

func (m *ConnectionManager) Broadcast(id string, msg StreamMessage) {
	m.mu.RLock()
	connections := m.connections[id]
	m.mu.RUnlock()

	for _, ch := range connections {
		select {
		case ch <- msg:
		default:
		}
	}
}
