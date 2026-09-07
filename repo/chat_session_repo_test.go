package repo

import (
	"context"
	"testing"
	"time"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

func seedChatSession(t *testing.T, userID uuid.UUID, socratic bool) *models.ChatSession {
	t.Helper()
	now := time.Now()
	cs := &models.ChatSession{
		Base:         models.Base{CreatedAt: now, UpdatedAt: now},
		ID:           uuid.New(),
		UserID:       userID,
		Title:        "Session",
		SocraticMode: socratic,
	}
	if _, err := testDB.NewInsert().Model(cs).Exec(context.Background()); err != nil {
		t.Fatalf("seed chat session: %v", err)
	}
	return cs
}

func TestChatSessionSocraticModeRoundTrips(t *testing.T) {
	truncate(t, "messages", "chat_sessions", "users")
	user := seedUser(t, "socratic-roundtrip@example.com")

	r := NewChatSessionRepo(testDB)
	ctx := context.Background()

	cs := seedChatSession(t, user.ID, true)

	got, err := r.GetByID(ctx, cs.ID.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if !got.SocraticMode {
		t.Fatal("want socratic_mode true after insert")
	}

	got.SocraticMode = false
	if err := r.Update(ctx, got); err != nil {
		t.Fatalf("update: %v", err)
	}

	got2, err := r.GetByID(ctx, cs.ID.String())
	if err != nil {
		t.Fatalf("get after update: %v", err)
	}
	if got2.SocraticMode {
		t.Fatal("want socratic_mode false after update")
	}
}

func TestChatSessionSocraticModeDefaultsFalse(t *testing.T) {
	truncate(t, "messages", "chat_sessions", "users")
	user := seedUser(t, "socratic-default@example.com")
	ctx := context.Background()

	id := uuid.New()
	if _, err := testDB.ExecContext(ctx,
		"INSERT INTO chat_sessions (id, user_id, title, created_at, updated_at) VALUES (?, ?, ?, now(), now())",
		id, user.ID, "no-mode",
	); err != nil {
		t.Fatalf("insert without socratic_mode: %v", err)
	}

	got, err := NewChatSessionRepo(testDB).GetByID(ctx, id.String())
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.SocraticMode {
		t.Fatal("existing rows must default to non-Socratic")
	}
}
