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

	ChunkID     string `json:"chunkId" bun:"chunk_id,default:''"`
	StartChar   int    `json:"startChar" bun:"start_char,notnull"`
	EndChar     int    `json:"endChar" bun:"end_char,notnull"`
	Page        int    `json:"page" bun:"page,default:0"`
	SectionPath string `json:"sectionPath" bun:"section_path,default:''"`
}
