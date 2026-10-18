package models

import (
	"github.com/google/uuid"
)

type Sender string

const (
	SenderUser      Sender = "user"
	SenderAssistant Sender = "assistant"
)

type Message struct {
	Base
	ID        uuid.UUID `json:"id" bun:"id,pk"`
	SessionID uuid.UUID `json:"sessionId" bun:"session_id,notnull"`
	Sender    Sender    `json:"sender" bun:"sender,notnull"` // "user" or "assistant"
	Content   string    `json:"content" bun:"content,notnull"`

	// Per-message answer controls. The defaults are required by the
	// auto-migrator (ADD COLUMN ... NOT NULL on a populated table).
	RetrievalFocus string `json:"retrievalFocus" bun:"retrieval_focus,default:'auto'"`
	AnswerStyle    string `json:"answerStyle" bun:"answer_style,default:'standard'"`

	// Sparse requested overrides on the user row; "{}" when nothing was set and on assistant rows.
	RetrievalSettings RetrievalSettings `json:"retrievalSettings" bun:"retrieval_settings,type:jsonb,default:'{}'"`

	// Per-answer trace written by the worker after the answer; "{}" when absent.
	Trace Trace `json:"trace" bun:"trace,type:jsonb,default:'{}'"`

	AttachedDocuments []*Document       `json:"attachedDocuments" bun:"m2m:message_document_rels,join:Message=Document"`
	Sources           []*SourceCitation `json:"sources,omitempty" bun:"rel:has-many,join:id=message_id"`
}
