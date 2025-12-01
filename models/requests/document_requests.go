package requests

import "github.com/google/uuid"

type UpdateDocumentRequest struct {
	Name string `json:"name" binding:"required"`
}

type CreateProcessedDocumentRequest struct {
	DocumentID uuid.UUID `json:"document_id" binding:"required"`
	SessionID  uuid.UUID `json:"session_id" binding:"required"`
}
