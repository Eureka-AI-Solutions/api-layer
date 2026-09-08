package services

import (
	"context"
	"testing"
	"time"

	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo"
	"github.com/google/uuid"
)

func newChatMessageService(pub messagePublisher) *ChatMessageService {
	return NewChatMessageService(
		testDB,
		repo.NewChatMessageRepo(testDB),
		repo.NewChatSessionRepo(testDB),
		nil,
		nil,
		repo.NewMessageDocumentRelRepo(testDB),
		pub,
	)
}

func seedServiceUser(t *testing.T, email string) *models.User {
	t.Helper()
	u := &models.User{
		Base:     models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:       uuid.New(),
		FullName: "Test User",
		Email:    email,
		Password: "hashed",
	}
	if _, err := testDB.NewInsert().Model(u).Exec(context.Background()); err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return u
}

func seedServiceSession(t *testing.T, userID uuid.UUID, socratic bool) *models.ChatSession {
	t.Helper()
	cs := &models.ChatSession{
		Base:         models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:           uuid.New(),
		UserID:       userID,
		Title:        "Session",
		SocraticMode: socratic,
	}
	if _, err := testDB.NewInsert().Model(cs).Exec(context.Background()); err != nil {
		t.Fatalf("seed session: %v", err)
	}
	return cs
}

func lastChatEvent(t *testing.T, pub *fakePublisher) rabbitmq_client.CreateChatMessageEvent {
	t.Helper()
	if len(pub.published) == 0 {
		t.Fatal("no event was published")
	}
	evt, ok := pub.published[len(pub.published)-1].data.(rabbitmq_client.CreateChatMessageEvent)
	if !ok {
		t.Fatalf("published payload was %T, want CreateChatMessageEvent", pub.published[len(pub.published)-1].data)
	}
	return evt
}

func TestCreateChatMessageCopiesAnswerControlsToEvent(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "answer-controls-svc@example.com")
	session := seedServiceSession(t, user.ID, false)

	pub := &fakePublisher{}
	svc := newChatMessageService(pub)

	resp, err := svc.CreateChatMessage(context.Background(), &requests.AddChatMessageRequest{
		Sender:         models.SenderUser,
		Content:        "compare these",
		SessionID:      session.ID.String(),
		UserID:         user.ID.String(),
		RetrievalFocus: "compare",
		AnswerStyle:    "deep",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	evt := lastChatEvent(t, pub)
	if evt.RetrievalFocus != "compare" || evt.AnswerStyle != "deep" {
		t.Fatalf("event carried %q/%q, want compare/deep", evt.RetrievalFocus, evt.AnswerStyle)
	}
	if resp.Message.RetrievalFocus != "compare" || resp.Message.AnswerStyle != "deep" {
		t.Fatalf("persisted message has %q/%q, want compare/deep", resp.Message.RetrievalFocus, resp.Message.AnswerStyle)
	}
}

func TestCreateChatMessageDefaultsAnswerControls(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "answer-controls-svc-default@example.com")
	session := seedServiceSession(t, user.ID, false)

	pub := &fakePublisher{}
	svc := newChatMessageService(pub)

	resp, err := svc.CreateChatMessage(context.Background(), &requests.AddChatMessageRequest{
		Sender:    models.SenderUser,
		Content:   "hi",
		SessionID: session.ID.String(),
		UserID:    user.ID.String(),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	evt := lastChatEvent(t, pub)
	if evt.RetrievalFocus != "" || evt.AnswerStyle != "" {
		t.Fatalf("event should carry the raw empty values, got %q/%q", evt.RetrievalFocus, evt.AnswerStyle)
	}
	if resp.Message.RetrievalFocus != "auto" || resp.Message.AnswerStyle != "standard" {
		t.Fatalf("persisted message should default to auto/standard, got %q/%q", resp.Message.RetrievalFocus, resp.Message.AnswerStyle)
	}
}

func TestCreateChatMessageKeepsSocraticModeWhenStyleIsEmpty(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "answer-controls-svc-socratic@example.com")
	session := seedServiceSession(t, user.ID, true)

	pub := &fakePublisher{}
	svc := newChatMessageService(pub)

	_, err := svc.CreateChatMessage(context.Background(), &requests.AddChatMessageRequest{
		Sender:      models.SenderUser,
		Content:     "teach me",
		SessionID:   session.ID.String(),
		UserID:      user.ID.String(),
		AnswerStyle: "",
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	evt := lastChatEvent(t, pub)
	if !evt.SocraticMode {
		t.Fatal("socratic_mode:true must still be sent when answerStyle is empty")
	}
	if evt.AnswerStyle != "" {
		t.Fatalf("answer_style must be left untouched for the worker to resolve, got %q", evt.AnswerStyle)
	}
}

func truncateServiceTables(t *testing.T) {
	t.Helper()
	if _, err := testDB.ExecContext(context.Background(),
		"TRUNCATE TABLE message_document_rels, messages, chat_sessions, users CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
