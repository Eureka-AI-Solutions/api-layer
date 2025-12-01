package services

import (
	"context"
	"fmt"
	"github.com/dimmig/api/clients/gcs_client"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/requests"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
	"io"
	"mime/multipart"
	"time"
)

type DocumentsService struct {
	documentsRepo repo_interfaces.DocumentsInterface
	gcsClient     *gcs_client.GCSClient
}

func NewDocumentsService(documentsRepo repo_interfaces.DocumentsInterface, gcsClient *gcs_client.GCSClient) *DocumentsService {
	return &DocumentsService{documentsRepo: documentsRepo, gcsClient: gcsClient}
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

	id, mimeType, err := s.gcsClient.UploadFile(ctx, bytesData, formData.Filename)
	if err != nil || id == nil || mimeType == nil {
		fmt.Println("Error uploading file to GCS:", err)
		return err
	}

	documentToSave := models.Document{
		Base: models.Base{
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		ID:     *id,
		UserID: userID,
		Name:   formData.Filename,
		Size:   formData.Size,
		Ext:    *mimeType,
	}

	return s.documentsRepo.Create(ctx, &documentToSave)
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

func (s *DocumentsService) DeleteDocument(ctx context.Context, documentID string) error {
	document, err := s.documentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return err
	}

	err = s.gcsClient.DeleteFile(ctx, document.ID)
	if err != nil {
		return err
	}

	return s.documentsRepo.Delete(ctx, documentID)
}

func (s *DocumentsService) GetDocumentsByUserID(ctx context.Context, userID uuid.UUID) ([]*models.Document, error) {
	return s.documentsRepo.GetByUserID(ctx, userID.String())
}

func (s *DocumentsService) GetDocumentSignedURL(ctx context.Context, documentID string) (*string, error) {
	document, err := s.documentsRepo.GetByID(ctx, documentID)
	if err != nil {
		return nil, err
	}

	url, err := s.gcsClient.GenerateSignedURL(document.ID, document.Ext)
	if err != nil {
		return nil, err
	}

	return &url, nil
}

func (s *DocumentsService) GetDocumentDetails(ctx context.Context, documentID string) (*models.Document, error) {
	return s.documentsRepo.GetByID(ctx, documentID)
}
