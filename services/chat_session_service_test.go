package services

import (
	"context"
	"errors"
	"testing"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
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
	if !errors.Is(err, ErrChatSessionForbidden) {
		t.Fatalf("want ErrChatSessionForbidden, got %v", err)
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
