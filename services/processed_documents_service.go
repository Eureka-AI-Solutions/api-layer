package services

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

type ProcessedDocumentsService struct {
	repo repo_interfaces.ProcessedDocumentsInterface
}

func NewProcessedDocumentsService(repo repo_interfaces.ProcessedDocumentsInterface) *ProcessedDocumentsService {
	return &ProcessedDocumentsService{repo: repo}
}

func (s *ProcessedDocumentsService) CreateProcessedDocument(ctx context.Context, payload *requests.CreateProcessedDocumentRequest) error {
	processedDocument := &models.ProcessedDocument{
		ID:         uuid.New(),
		DocumentID: payload.DocumentID,
		SessionID:  payload.SessionID,
	}
	return s.repo.Create(ctx, processedDocument)
}

func (s *ProcessedDocumentsService) GetProcessedDocument(ctx context.Context, documentID string, sessionID string) ([]*models.ProcessedDocument, error) {
	return s.repo.Get(ctx, documentID, sessionID)
}
