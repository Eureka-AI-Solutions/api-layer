package services

import (
	"context"
	"errors"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo"
	"github.com/google/uuid"
)

func TestCreateChatSessionCarriesSocraticMode(t *testing.T) {
	repo := newFakeChatSessionRepo()
	svc := NewChatSessionService(nil, repo, nil, nil)

	owner := uuid.New()
	err := svc.CreateChatSession(context.Background(), &requests.CreateChatSessionRequest{
		UserID:       owner.String(),
		Title:        "t",
		SocraticMode: true,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var created *models.ChatSession
	for _, s := range repo.sessions {
		created = s
	}
	if created == nil || !created.SocraticMode {
		t.Fatal("new session was not created in Socratic mode")
	}
}

func TestSetSocraticModeUpdatesTheSession(t *testing.T) {
	owner := uuid.New()
	session := &models.ChatSession{ID: uuid.New(), UserID: owner, Title: "t"}
	repo := newFakeChatSessionRepo(session)
	svc := NewChatSessionService(nil, repo, nil, nil)

	if err := svc.SetSocraticMode(context.Background(), session.ID.String(), owner.String(), true); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !repo.sessions[session.ID.String()].SocraticMode {
		t.Fatal("session was not switched to Socratic mode")
	}

	if err := svc.SetSocraticMode(context.Background(), session.ID.String(), owner.String(), false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if repo.sessions[session.ID.String()].SocraticMode {
		t.Fatal("session was not switched back")
	}
}

func TestSetSocraticModeRejectsNonOwner(t *testing.T) {
	session := &models.ChatSession{ID: uuid.New(), UserID: uuid.New(), Title: "t"}
	repo := newFakeChatSessionRepo(session)
	svc := NewChatSessionService(nil, repo, nil, nil)

	err := svc.SetSocraticMode(context.Background(), session.ID.String(), uuid.New().String(), true)
	if !errors.Is(err, ErrChatSessionNotFound) {
		t.Fatalf("want ErrChatSessionNotFound, got %v", err)
	}
	if len(repo.updated) != 0 {
		t.Error("a rejected update must not be persisted")
	}
}

func TestSetSocraticModeMissingSession(t *testing.T) {
	repo := newFakeChatSessionRepo()
	svc := NewChatSessionService(nil, repo, nil, nil)

	err := svc.SetSocraticMode(context.Background(), uuid.New().String(), uuid.New().String(), true)
	if !errors.Is(err, ErrChatSessionNotFound) {
		t.Fatalf("want ErrChatSessionNotFound, got %v", err)
	}
}

func newDBChatSessionService() *ChatSessionService {
	return NewChatSessionService(
		testDB,
		repo.NewChatSessionRepo(testDB),
		repo.NewChatMessageRepo(testDB),
		repo.NewMessageDocumentRelRepo(testDB),
	)
}

func TestGetOwnedChatSessionHidesOtherUsersAndMissingSessions(t *testing.T) {
	owner := seedServiceUser(t, "session-get-owner@example.com")
	stranger := seedServiceUser(t, "session-get-stranger@example.com")
	session := seedServiceSession(t, owner.ID, false)
	svc := newDBChatSessionService()

	got, err := svc.GetOwnedChatSession(context.Background(), session.ID.String(), owner.ID.String())
	if err != nil || got.ID != session.ID {
		t.Fatalf("owner: got %v, err %v", got, err)
	}

	for name, tt := range map[string]struct{ id, user string }{
		"other user":  {session.ID.String(), stranger.ID.String()},
		"nonexistent": {uuid.NewString(), owner.ID.String()},
		"malformed":   {"not-a-uuid", owner.ID.String()},
	} {
		got, err := svc.GetOwnedChatSession(context.Background(), tt.id, tt.user)
		if !errors.Is(err, ErrChatSessionNotFound) || got != nil {
			t.Errorf("%s: want ErrChatSessionNotFound, got %v, %v", name, got, err)
		}
	}
}

func TestDeleteChatSessionOnlyForTheOwner(t *testing.T) {
	owner := seedServiceUser(t, "session-del-owner@example.com")
	stranger := seedServiceUser(t, "session-del-stranger@example.com")
	session := seedServiceSession(t, owner.ID, false)
	svc := newDBChatSessionService()
	ctx := context.Background()

	for name, tt := range map[string]struct{ id, user string }{
		"other user":  {session.ID.String(), stranger.ID.String()},
		"nonexistent": {uuid.NewString(), owner.ID.String()},
		"malformed":   {"not-a-uuid", owner.ID.String()},
	} {
		if err := svc.DeleteChatSessionAndMessages(ctx, tt.id, tt.user); !errors.Is(err, ErrChatSessionNotFound) {
			t.Errorf("%s: want ErrChatSessionNotFound, got %v", name, err)
		}
	}
	if _, err := svc.GetOwnedChatSession(ctx, session.ID.String(), owner.ID.String()); err != nil {
		t.Fatalf("session must survive a non-owner delete: %v", err)
	}

	if err := svc.DeleteChatSessionAndMessages(ctx, session.ID.String(), owner.ID.String()); err != nil {
		t.Fatalf("owner delete: %v", err)
	}
	if _, err := svc.GetOwnedChatSession(ctx, session.ID.String(), owner.ID.String()); !errors.Is(err, ErrChatSessionNotFound) {
		t.Errorf("want the session gone, got %v", err)
	}
}

func TestSetSocraticModeHidesMalformedSessionID(t *testing.T) {
	svc := NewChatSessionService(nil, newFakeChatSessionRepo(), nil, nil)

	err := svc.SetSocraticMode(context.Background(), "not-a-uuid", uuid.NewString(), true)
	if !errors.Is(err, ErrChatSessionNotFound) {
		t.Fatalf("want ErrChatSessionNotFound, got %v", err)
	}
}
