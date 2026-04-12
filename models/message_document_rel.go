package models

import (
	"github.com/google/uuid"
)

type MessageDocumentRel struct {
	Base
	MessageID  uuid.UUID `json:"messageId" bun:"message_id,pk"`
	DocumentID uuid.UUID `json:"documentId" bun:"document_id,pk"`
	SessionID  uuid.UUID `json:"sessionId" bun:"session_id,notnull"`

	Message  *Message  `bun:"rel:belongs-to,join:message_id=id"`
	Document *Document `bun:"rel:belongs-to,join:document_id=id"`
}
