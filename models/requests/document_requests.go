package requests

import "github.com/google/uuid"

type UpdateDocumentRequest struct {
	Name string `json:"name" binding:"required"`
}

// SaveDocumentContentRequest carries the extracted text the AI layer produced
// during ingestion. Citation offsets are relative to this exact string.
type SaveDocumentContentRequest struct {
	DocumentID string `json:"document_id" binding:"required"`
	Content    string `json:"content"`
}

type CreateProcessedDocumentRequest struct {
	DocumentID uuid.UUID `json:"document_id" binding:"required"`
	SessionID  uuid.UUID `json:"session_id" binding:"required"`
}
