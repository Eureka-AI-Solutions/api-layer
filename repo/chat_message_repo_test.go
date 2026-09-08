package repo

import (
	"context"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func seedMessage(t *testing.T, sessionID uuid.UUID, m *models.Message) *models.Message {
	t.Helper()
	now := time.Now()
	m.Base = models.Base{CreatedAt: now, UpdatedAt: now}
	m.ID = uuid.New()
	m.SessionID = sessionID
	if m.Sender == "" {
		m.Sender = models.SenderUser
	}
	if m.Content == "" {
		m.Content = "hello"
	}
	if _, err := testDB.NewInsert().Model(m).Exec(context.Background()); err != nil {
		t.Fatalf("seed message: %v", err)
	}
	return m
}

func TestMessageAnswerControlsRoundTrip(t *testing.T) {
	truncate(t, "messages", "chat_sessions", "users")
	user := seedUser(t, "answer-controls-roundtrip@example.com")
	cs := seedChatSession(t, user.ID, false)

	seedMessage(t, cs.ID, &models.Message{
		Content:        "pin this",
		RetrievalFocus: "pinpoint",
		AnswerStyle:    "brief",
	})

	got, err := NewChatMessageRepo(testDB).GetByChatSessionID(context.Background(), cs.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 message, got %d", len(got))
	}
	if got[0].RetrievalFocus != "pinpoint" || got[0].AnswerStyle != "brief" {
		t.Fatalf("want pinpoint/brief, got %q/%q", got[0].RetrievalFocus, got[0].AnswerStyle)
	}
}

func TestMessageAnswerControlsDefault(t *testing.T) {
	truncate(t, "messages", "chat_sessions", "users")
	user := seedUser(t, "answer-controls-default@example.com")
	cs := seedChatSession(t, user.ID, false)
	ctx := context.Background()

	id := uuid.New()
	if _, err := testDB.ExecContext(ctx,
		"INSERT INTO messages (id, session_id, sender, content, created_at, updated_at) VALUES (?, ?, ?, ?, now(), now())",
		id, cs.ID, models.SenderUser, "no controls",
	); err != nil {
		t.Fatalf("insert without answer controls: %v", err)
	}

	got, err := NewChatMessageRepo(testDB).GetByChatSessionID(ctx, cs.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("want 1 message, got %d", len(got))
	}
	if got[0].RetrievalFocus != "auto" || got[0].AnswerStyle != "standard" {
		t.Fatalf("existing rows must default to auto/standard, got %q/%q", got[0].RetrievalFocus, got[0].AnswerStyle)
	}
}
