package models

import "github.com/google/uuid"

type Document struct {
	Base
	ID     string    `json:"id" bun:"id,pk,autoincrement"` // string because GCS file name
	UserID uuid.UUID `json:"userId" bun:"user_id,notnull"`
	Name   string    `json:"name" bun:"title,notnull"`
	Size   int64     `json:"size" bun:"size,notnull"`
	Ext    string    `json:"ext" bun:"ext,notnull"`
}

type ProcessedDocument struct {
	Base
	ID         uuid.UUID `json:"id" bun:"id,pk"`
	DocumentID uuid.UUID `json:"documentId" bun:"document_id,notnull"`
	SessionID  uuid.UUID `json:"sessionId" bun:"session_id,notnull"`
}
