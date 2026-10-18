package repo

import (
	"context"
	"encoding/json"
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

func TestMessageTraceAndSettingsRoundTrip(t *testing.T) {
	truncate(t, "messages", "chat_sessions", "users")
	user := seedUser(t, "trace-roundtrip@example.com")
	cs := seedChatSession(t, user.ID, false)
	ctx := context.Background()

	candidates := 40
	userMsg := seedMessage(t, cs.ID, &models.Message{RetrievalSettings: models.RetrievalSettings{Candidates: &candidates}})
	asst := seedMessage(t, cs.ID, &models.Message{Sender: models.SenderAssistant})

	citations := NewSourceCitationRepo(testDB)
	if err := citations.SetAssistantTrace(ctx, asst.ID.String(), []byte(`{"v":1,"route":"factual"}`)); err != nil {
		t.Fatalf("set trace: %v", err)
	}
	if err := citations.SetAssistantTrace(ctx, userMsg.ID.String(), []byte(`{"v":1}`)); err != nil {
		t.Fatalf("set trace on user row: %v", err)
	}

	got, err := NewChatMessageRepo(testDB).GetByChatSessionID(ctx, cs.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("want 2 messages, got %d", len(got))
	}

	user0, _ := json.Marshal(got[0])
	asst0, _ := json.Marshal(got[1])
	var u, a map[string]json.RawMessage
	_ = json.Unmarshal(user0, &u)
	_ = json.Unmarshal(asst0, &a)

	if string(u["trace"]) != "{}" {
		t.Errorf("user row must not take a trace, got %s", u["trace"])
	}
	if string(u["retrievalSettings"]) != `{"candidates":40}` {
		t.Errorf("user retrievalSettings = %s", u["retrievalSettings"])
	}
	if string(a["retrievalSettings"]) != "{}" {
		t.Errorf("assistant retrievalSettings = %s, want {}", a["retrievalSettings"])
	}
	var tr map[string]any
	if err := json.Unmarshal(a["trace"], &tr); err != nil || tr["route"] != "factual" {
		t.Errorf("assistant trace = %s", a["trace"])
	}
}
