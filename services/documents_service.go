package services

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/dimmig/api/clients/gcs_client"
	"github.com/dimmig/api/clients/rabbitmq_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/uptrace/bun"
)

type DocumentsService struct {
	db                     *bun.DB
	documentsRepo          repo_interfaces.DocumentsInterface
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface
	gcsClient              *gcs_client.GCSClient
	rabbitMQClient         *rabbitmq_client.RabbitMQClient
}

func NewDocumentsService(
	db *bun.DB,
	documentsRepo repo_interfaces.DocumentsInterface,
	messageDocumentRelRepo repo_interfaces.MessageDocumentRelInterface,
	gcsClient *gcs_client.GCSClient,
	rabbitMQClient *rabbitmq_client.RabbitMQClient,
) *DocumentsService {
	return &DocumentsService{
		documentsRepo:          documentsRepo,
		messageDocumentRelRepo: messageDocumentRelRepo,
		gcsClient:              gcsClient,
		rabbitMQClient:         rabbitMQClient,
		db:                     db,
	}
}

func (s *DocumentsService) UploadDocument(ctx context.Context, formData *multipart.FileHeader, userID uuid.UUID) error {
	file, err := formData.Open()
	if err != nil {
		return err
	}
	defer file.Close()

	bytesData, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	// upload to GCS
	id, mimeType, err := s.gcsClient.UploadFile(ctx, bytesData, formData.Filename)
	if err != nil || id == nil || mimeType == nil {
		fmt.Println("Error uploading file to GCS:", err)
		return err
	}

	parsedUUID, err := uuid.Parse(*id)
	if err != nil {
		return err
	}

	documentToSave := models.Document{
		Base: models.Base{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		ID:       parsedUUID,
		UserID:   userID,
		Name:     formData.Filename,
		Size:     formData.Size,
		Ext:      *mimeType,
		Status:   models.DocumentStatusPending,
		Progress: 0,
	}

	// save to DB
	err = s.documentsRepo.Create(ctx, &documentToSave)
	if err != nil {
		return err
	}

	documentURL, err := s.gcsClient.GenerateSignedURL(documentToSave.ID.String(), documentToSave.Ext)
	if err != nil {
		return err
	}

	err = s.rabbitMQClient.PublishMessage(ctx, rabbitmq_client.DocumentCreated, rabbitmq_client.CreateDocumentEvent{
		BaseEvent: rabbitmq_client.BaseEvent{
			EventType: rabbitmq_client.DocumentCreated,
		},
		DocumentID: documentToSave.ID.String(),
		Name:       documentToSave.Name,
		Ext:        documentToSave.Ext,
		Url:        documentURL,
	})
	if err != nil {
		log.Err(err).Msg("Failed to publish document created event")
	}

	return nil
}

func (s *DocumentsService) TriggerDocumentProcessing(ctx context.Context, documentID string) error {
	document, err := s.documentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return err
	}

	documentURL, err := s.gcsClient.GenerateSignedURL(document.ID.String(), document.Ext)
	if err != nil {
		return err
	}

	ext := strings.ToLower(filepath.Ext(document.Name))
	if ext != "" {
		ext = ext[1:]
	}

	err = s.rabbitMQClient.PublishMessage(ctx, rabbitmq_client.DocumentCreated, rabbitmq_client.CreateDocumentEvent{
		BaseEvent: rabbitmq_client.BaseEvent{
			EventType: rabbitmq_client.DocumentCreated,
		},
		DocumentID: document.ID.String(),
		Name:       document.Name,
		Ext:        ext,
		Url:        documentURL,
	})
	if err != nil {
		log.Err(err).Msg("Failed to publish document created event")
	}
	return nil
}

func (s *DocumentsService) UpdateDocument(ctx context.Context, id string, req *requests.UpdateDocumentRequest) error {
	document, err := s.documentsRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	document.Name = req.Name
	document.UpdatedAt = time.Now()

	return s.documentsRepo.Update(ctx, document)
}

func (s *DocumentsService) UpdateDocumentStatus(ctx context.Context, id string, status models.DocumentStatus, progress int) error {
	document, err := s.documentsRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	document.Status = status
	document.Progress = progress
	document.UpdatedAt = time.Now()

	return s.documentsRepo.Update(ctx, document)
}

func (s *DocumentsService) DeleteDocument(ctx context.Context, documentID string) error {
	document, err := s.documentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return err
	}

	// delete from DB
	err = s.db.RunInTx(ctx, &sql.TxOptions{}, func(ctx context.Context, tx bun.Tx) error {
		err = s.documentsRepo.DeleteInTx(ctx, tx, documentID)
		if err != nil {
			return err
		}

		return s.messageDocumentRelRepo.DeleteByDocumentIdInTx(ctx, tx, documentID)
	})
	if err != nil {
		return err
	}

	// delete from GCS
	err = s.gcsClient.DeleteFile(ctx, document.ID.String())
	if err != nil {
		return err
	}

	// delete embeddings
	err = s.rabbitMQClient.PublishMessage(ctx, rabbitmq_client.DocumentDeleted, rabbitmq_client.DeleteDocumentEvent{
		BaseEvent: rabbitmq_client.BaseEvent{
			EventType: rabbitmq_client.DocumentDeleted,
		},
		DocumentID: document.ID.String(),
	})
	if err != nil {
		log.Err(err).Msg("Failed to publish document deleted event")
	}

	return nil
}

func (s *DocumentsService) GetDocumentsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Document, error) {
	return s.documentsRepo.GetByUserID(ctx, userID.String())
}

func (s *DocumentsService) GetDocumentSignedURL(ctx context.Context, documentID string) (*string, error) {
	document, err := s.documentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	url, err := s.gcsClient.GenerateSignedURL(document.ID.String(), document.Ext)
	if err != nil {
		return nil, err
	}

	return &url, nil
}

func (s *DocumentsService) GetDocumentDetails(ctx context.Context, documentID string) (*models.Document, error) {
	return s.documentsRepo.GetByID(ctx, documentID)
}
