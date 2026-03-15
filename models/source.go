package models

import (
	"github.com/google/uuid"
)

type SourceCitation struct {
	Base
	ID              uuid.UUID `json:"id" bun:"id,pk"`
	MessageID       uuid.UUID `json:"messageId" bun:"message_id,notnull"`
	DocumentID      string    `json:"documentId" bun:"document_id,notnull"`
	DocumentName    string    `json:"documentName" bun:"document_name"`
	ChunkContent    string    `json:"chunkContent" bun:"chunk_content,type:text"`
	RelevanceScore  float64   `json:"relevanceScore" bun:"relevance_score"`
	ConfidenceScore float64   `json:"confidenceScore" bun:"confidence_score"`
	Position        int       `json:"position" bun:"position"`
}
