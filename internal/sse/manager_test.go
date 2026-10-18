package sse

import (
	"sync"
	"testing"
	"time"
)

func newManager() *ConnectionManager {
	return &ConnectionManager{connections: make(map[string][]chan StreamMessage)}
}

// recv reads one message, or fails the test if nothing arrives.
func recv(t *testing.T, ch chan StreamMessage) StreamMessage {
	t.Helper()
	select {
	case msg := <-ch:
		return msg
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for a broadcast")
		return StreamMessage{}
	}
}

func TestBroadcastReachesSubscriber(t *testing.T) {
	m := newManager()
	ch := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", ch)

	m.Broadcast("msg-1", StreamMessage{Type: "chunk", Content: "hello"})

	got := recv(t, ch)
	if got.Type != "chunk" || got.Content != "hello" {
		t.Errorf("want {chunk hello}, got %+v", got)
	}
}

func TestBroadcastReachesEverySubscriberOnTheSameChannel(t *testing.T) {
	// Two browser tabs streaming the same answer must both receive it.
	m := newManager()
	first := make(chan StreamMessage, 1)
	second := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", first)
	m.AddConnection("msg-1", second)

	m.Broadcast("msg-1", StreamMessage{Type: "chunk", Content: "x"})

	if recv(t, first).Content != "x" {
		t.Error("first subscriber missed the message")
	}
	if recv(t, second).Content != "x" {
		t.Error("second subscriber missed the message")
	}
}

func TestBroadcastIsScopedToItsChannel(t *testing.T) {
	// A token for one message must never leak into another conversation.
	m := newManager()
	mine := make(chan StreamMessage, 1)
	theirs := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", mine)
	m.AddConnection("msg-2", theirs)

	m.Broadcast("msg-1", StreamMessage{Type: "chunk", Content: "private"})

	if len(theirs) != 0 {
		t.Fatalf("message leaked to another channel: %+v", <-theirs)
	}
	if recv(t, mine).Content != "private" {
		t.Error("intended subscriber did not receive the message")
	}
}

func TestBroadcastToUnknownChannelIsANoop(t *testing.T) {
	m := newManager()
	m.Broadcast("nobody-is-listening", StreamMessage{Type: "chunk", Content: "x"})
}

func TestRemovedConnectionStopsReceiving(t *testing.T) {
	m := newManager()
	ch := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", ch)
	m.RemoveConnection("msg-1", ch)

	m.Broadcast("msg-1", StreamMessage{Type: "chunk", Content: "x"})

	if len(ch) != 0 {
		t.Error("a removed connection still received a broadcast")
	}
}

func TestRemovingOneConnectionLeavesTheOthers(t *testing.T) {
	m := newManager()
	stays := make(chan StreamMessage, 1)
	goes := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", stays)
	m.AddConnection("msg-1", goes)

	m.RemoveConnection("msg-1", goes)
	m.Broadcast("msg-1", StreamMessage{Type: "chunk", Content: "x"})

	if recv(t, stays).Content != "x" {
		t.Error("remaining subscriber stopped receiving")
	}
	if len(goes) != 0 {
		t.Error("removed subscriber still received")
	}
}

func TestChannelIsForgottenOnceEmpty(t *testing.T) {
	// Otherwise the map grows without bound, one entry per message ever streamed.
	m := newManager()
	ch := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", ch)
	m.RemoveConnection("msg-1", ch)

	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, exists := m.connections["msg-1"]; exists {
		t.Error("empty channel entry was not cleaned up")
	}
}

func TestRemovingAnUnknownConnectionIsSafe(t *testing.T) {
	m := newManager()
	registered := make(chan StreamMessage, 1)
	m.AddConnection("msg-1", registered)

	m.RemoveConnection("msg-1", make(chan StreamMessage, 1)) // never added
	m.RemoveConnection("no-such-channel", registered)

	m.Broadcast("msg-1", StreamMessage{Content: "still here"})
	if recv(t, registered).Content != "still here" {
		t.Error("a no-op removal disturbed the registry")
	}
}

func TestSlowSubscriberDoesNotBlockTheStream(t *testing.T) {
	// The generator must never stall because one browser stopped reading.
	m := newManager()
	full := make(chan StreamMessage, 1)
	full <- StreamMessage{Content: "already queued"}
	m.AddConnection("msg-1", full)

	done := make(chan struct{})
	go func() {
		m.Broadcast("msg-1", StreamMessage{Content: "dropped"})
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Broadcast blocked on a subscriber that was not reading")
	}
}

func TestConcurrentUseIsRaceFree(t *testing.T) {
	// Run with -race; SSE connections are added and removed from many goroutines.
	m := newManager()
	var wg sync.WaitGroup

	for i := 0; i < 40; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ch := make(chan StreamMessage, 4)
			m.AddConnection("shared", ch)
			m.Broadcast("shared", StreamMessage{Type: "chunk", Content: "x"})
			m.RemoveConnection("shared", ch)
		}()
	}
	wg.Wait()

	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(m.connections) != 0 {
		t.Errorf("connections leaked: %v", m.connections)
	}
}

func TestTrackAndReplayCatchesUpALateSubscriber(t *testing.T) {
	m := newManager()
	m.Track("s1", "msg-1", StreamMessage{Type: "step", Content: "Answering 3 questions"})
	m.Track("s1", "msg-1", StreamMessage{Type: "step", Content: "Answered 1 of 3"})
	m.Track("s1", "msg-1", StreamMessage{Type: "chunk", Content: "Hel"})

	if id, ok := m.PendingMessage("s1"); !ok || id != "msg-1" {
		t.Fatalf("pending = %q, %v", id, ok)
	}
	if _, ok := m.PendingMessage("other"); ok {
		t.Fatal("unrelated session must not report a pending answer")
	}

	ch := make(chan StreamMessage, 1)
	replay := m.AddConnectionWithReplay("msg-1", ch)
	want := []string{"Answering 3 questions", "Answered 1 of 3", "Hel"}
	if len(replay) != 3 {
		t.Fatalf("replay = %+v", replay)
	}
	for i, w := range want {
		if replay[i].Content != w {
			t.Errorf("replay[%d] = %+v, want %q", i, replay[i], w)
		}
	}

	m.Track("s1", "msg-1", StreamMessage{Type: "done", Content: "msg-1"})
	if _, ok := m.PendingMessage("s1"); ok {
		t.Fatal("done must end tracking")
	}
	if replay := m.AddConnectionWithReplay("msg-1", make(chan StreamMessage, 1)); replay != nil {
		t.Fatalf("nothing to replay after done, got %+v", replay)
	}
}

func TestStalePendingIsPruned(t *testing.T) {
	m := newManager()
	m.Track("s1", "old", StreamMessage{Type: "step", Content: "x"})
	m.pending["old"].started = time.Now().Add(-2 * pendingTTL)
	m.Track("s2", "new", StreamMessage{Type: "step", Content: "y"})
	if _, ok := m.PendingMessage("s1"); ok {
		t.Fatal("stale entry should have been pruned")
	}
}
