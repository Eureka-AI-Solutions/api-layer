package services

import (
	"context"
	"encoding/json"
	"errors"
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

func TestCreateChatMessageForwardsRetrievalSettings(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "retrieval-settings-svc@example.com")
	session := seedServiceSession(t, user.ID, false)

	pub := &fakePublisher{}
	svc := newChatMessageService(pub)

	candidates, rerank := 40, false
	resp, err := svc.CreateChatMessage(context.Background(), &requests.AddChatMessageRequest{
		Sender:            models.SenderUser,
		Content:           "q",
		SessionID:         session.ID.String(),
		UserID:            user.ID.String(),
		RetrievalSettings: &models.RetrievalSettings{Candidates: &candidates, Rerank: &rerank},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	raw, err := json.Marshal(lastChatEvent(t, pub))
	if err != nil {
		t.Fatal(err)
	}
	var evt struct {
		RetrievalSettings json.RawMessage `json:"retrieval_settings"`
	}
	if err := json.Unmarshal(raw, &evt); err != nil {
		t.Fatal(err)
	}
	want := `{"candidates":40,"top_n":null,"rerank":false,"relevance_check":null,"temperature":null,"generation_model":null}`
	if string(evt.RetrievalSettings) != want {
		t.Fatalf("event settings = %s, want %s", evt.RetrievalSettings, want)
	}

	var stored string
	if err := testDB.NewRaw("SELECT retrieval_settings::text FROM messages WHERE id = ?", resp.Message.ID).Scan(context.Background(), &stored); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(stored), &m); err != nil || len(m) != 2 || m["candidates"] != float64(40) || m["rerank"] != false {
		t.Fatalf("stored settings = %s (%v)", stored, err)
	}
}

func TestCreateChatMessageStoresEmptySettingsAndNullEventFields(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "retrieval-settings-empty@example.com")
	session := seedServiceSession(t, user.ID, false)

	pub := &fakePublisher{}
	svc := newChatMessageService(pub)

	resp, err := svc.CreateChatMessage(context.Background(), &requests.AddChatMessageRequest{
		Sender: models.SenderUser, Content: "q", SessionID: session.ID.String(), UserID: user.ID.String(),
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	raw, _ := json.Marshal(lastChatEvent(t, pub).RetrievalSettings)
	want := `{"candidates":null,"top_n":null,"rerank":null,"relevance_check":null,"temperature":null,"generation_model":null}`
	if string(raw) != want {
		t.Fatalf("event settings = %s, want %s", raw, want)
	}

	var stored string
	if err := testDB.NewRaw("SELECT retrieval_settings::text FROM messages WHERE id = ?", resp.Message.ID).Scan(context.Background(), &stored); err != nil {
		t.Fatal(err)
	}
	if stored != "{}" {
		t.Fatalf("stored settings = %s, want {}", stored)
	}
}

func TestGetMessagesByChatSessionIDOnlyForTheOwner(t *testing.T) {
	truncateServiceTables(t)
	owner := seedServiceUser(t, "list-owner@example.com")
	stranger := seedServiceUser(t, "list-stranger@example.com")
	session := seedServiceSession(t, owner.ID, false)
	svc := newChatMessageService(&fakePublisher{})
	ctx := context.Background()

	if _, err := svc.CreateChatMessage(ctx, &requests.AddChatMessageRequest{
		Sender: models.SenderUser, Content: "private", SessionID: session.ID.String(), UserID: owner.ID.String(),
	}); err != nil {
		t.Fatalf("seed message: %v", err)
	}

	got, err := svc.GetMessagesByChatSessionID(ctx, session.ID.String(), owner.ID.String())
	if err != nil || len(got) != 1 || got[0].Content != "private" {
		t.Fatalf("owner: got %v, err %v", got, err)
	}

	for name, tt := range map[string]struct{ id, user string }{
		"other user":  {session.ID.String(), stranger.ID.String()},
		"nonexistent": {uuid.NewString(), owner.ID.String()},
		"malformed":   {"not-a-uuid", owner.ID.String()},
	} {
		got, err := svc.GetMessagesByChatSessionID(ctx, tt.id, tt.user)
		if !errors.Is(err, ErrChatSessionNotFound) || got != nil {
			t.Errorf("%s: want ErrChatSessionNotFound with no messages, got %v, %v", name, got, err)
		}
	}
}

func seedServiceDocument(t *testing.T, userID uuid.UUID) *models.Document {
	t.Helper()
	d := &models.Document{
		Base:   models.Base{CreatedAt: time.Now(), UpdatedAt: time.Now()},
		ID:     uuid.New(),
		UserID: userID,
		Name:   "Notes.pdf",
		Ext:    "application/pdf",
		Status: models.DocumentStatusReady,
	}
	if _, err := testDB.NewInsert().Model(d).Exec(context.Background()); err != nil {
		t.Fatalf("seed document: %v", err)
	}
	return d
}

func newUserChatMessageService(pub messagePublisher) *ChatMessageService {
	svc := newChatMessageService(pub)
	svc.documentsService = NewDocumentsService(testDB, repo.NewDocumentsRepo(testDB), nil, nil, nil, nil)
	return svc
}

func countRows(t *testing.T, table string) int {
	t.Helper()
	n, err := testDB.NewSelect().TableExpr(table).Count(context.Background())
	if err != nil {
		t.Fatalf("count %s: %v", table, err)
	}
	return n
}

func TestCreateUserChatMessageAcceptsOwnSessionAndDocuments(t *testing.T) {
	truncateServiceTables(t)
	user := seedServiceUser(t, "usermsg-owner@example.com")
	session := seedServiceSession(t, user.ID, false)
	doc := seedServiceDocument(t, user.ID)
	pub := &fakePublisher{}

	resp, err := newUserChatMessageService(pub).CreateUserChatMessage(context.Background(), user.ID.String(), &requests.AddChatMessageRequest{
		Sender: models.SenderUser, Content: "hello", SessionID: session.ID.String(), DocumentIDs: []*uuid.UUID{&doc.ID},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Message.SessionID != session.ID {
		t.Errorf("message stored on %s, want %s", resp.Message.SessionID, session.ID)
	}
	if evt := lastChatEvent(t, pub); evt.UserID != user.ID.String() || len(evt.DocumentIDs) != 1 {
		t.Errorf("unexpected event: %+v", evt)
	}
}

func TestCreateUserChatMessageRejectsForeignOrMissingResourcesBeforeAnySideEffect(t *testing.T) {
	truncateServiceTables(t)
	owner := seedServiceUser(t, "usermsg-victim@example.com")
	attacker := seedServiceUser(t, "usermsg-attacker@example.com")
	victimSession := seedServiceSession(t, owner.ID, false)
	victimDoc := seedServiceDocument(t, owner.ID)
	attackerSession := seedServiceSession(t, attacker.ID, false)
	attackerDoc := seedServiceDocument(t, attacker.ID)
	missing := uuid.New()

	cases := []struct {
		name    string
		session string
		docs    []*uuid.UUID
		wantErr error
	}{
		{"another user's session", victimSession.ID.String(), nil, ErrChatSessionNotFound},
		{"nonexistent session", uuid.NewString(), nil, ErrChatSessionNotFound},
		{"malformed session", "not-a-uuid", nil, ErrChatSessionNotFound},
		{"another user's document in own session", attackerSession.ID.String(), []*uuid.UUID{&attackerDoc.ID, &victimDoc.ID}, ErrDocumentNotFound},
		{"another user's document in a new session", "", []*uuid.UUID{&victimDoc.ID}, ErrDocumentNotFound},
		{"nonexistent document", attackerSession.ID.String(), []*uuid.UUID{&missing}, ErrDocumentNotFound},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			pub := &fakePublisher{}
			sessionsBefore := countRows(t, "chat_sessions")

			resp, err := newUserChatMessageService(pub).CreateUserChatMessage(context.Background(), attacker.ID.String(), &requests.AddChatMessageRequest{
				Sender: models.SenderUser, Content: "leak", SessionID: tt.session, DocumentIDs: tt.docs,
			})

			if !errors.Is(err, tt.wantErr) || resp != nil {
				t.Fatalf("want %v, got %v (resp %v)", tt.wantErr, err, resp)
			}
			if n := countRows(t, "messages"); n != 0 {
				t.Errorf("%d messages stored, want none", n)
			}
			if n := countRows(t, "message_document_rels"); n != 0 {
				t.Errorf("%d document links stored, want none", n)
			}
			if n := countRows(t, "chat_sessions"); n != sessionsBefore {
				t.Error("a rejected request must not create a session")
			}
			if len(pub.published) != 0 {
				t.Error("a rejected request must not publish to the broker")
			}
		})
	}
}

func TestCreateUserChatMessageForcesTheCallerAsAuthor(t *testing.T) {
	truncateServiceTables(t)
	caller := seedServiceUser(t, "usermsg-caller@example.com")
	other := seedServiceUser(t, "usermsg-other@example.com")
	pub := &fakePublisher{}

	_, err := newUserChatMessageService(pub).CreateUserChatMessage(context.Background(), caller.ID.String(), &requests.AddChatMessageRequest{
		Sender: models.SenderUser, Content: "hi", UserID: other.ID.String(),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if evt := lastChatEvent(t, pub); evt.UserID != caller.ID.String() {
		t.Errorf("event attributed to %s, want the caller %s", evt.UserID, caller.ID)
	}
}
