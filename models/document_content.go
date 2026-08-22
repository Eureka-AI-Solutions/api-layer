package models

import "github.com/google/uuid"

// DocumentContent holds the plain-text/markdown rendering the AI layer produced
// while ingesting a document. Citations carry character offsets into exactly this
// string, so the dashboard can highlight the cited passage.
type DocumentContent struct {
	Base
	ID         uuid.UUID `json:"id" bun:"id,pk"`
	DocumentID uuid.UUID `json:"documentId" bun:"document_id,unique,notnull"`
	Content    string    `json:"content" bun:"content,type:text,notnull"`
}
