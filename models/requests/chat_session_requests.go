package requests

import (
	"encoding/json"

	"github.com/dimmig/api/models"
	"github.com/google/uuid"
)

type CreateChatSessionRequest struct {
	UserID       string `json:"userId" binding:"required,uuid4"`
	Title        string `json:"title" binding:"required"`
	SocraticMode bool   `json:"socraticMode"`
}

type AddChatMessageRequest struct {
	Sender       models.Sender `json:"sender" binding:"required"`
	Content      string        `json:"content" binding:"required"`
	Title        string        `json:"title"`
	SessionID    string        `json:"sessionId"`
	MessageID    string        `json:"messageId"`
	UserID       string        `json:"userId"`
	DocumentIDs  []*uuid.UUID  `json:"documentIds"`
	SocraticMode bool          `json:"socraticMode"`

	RetrievalFocus string `json:"retrievalFocus"` // "" means the default ("auto")
	AnswerStyle    string `json:"answerStyle"`    // "" means the default; precedence with socraticMode is resolved by the worker

	RetrievalSettings *models.RetrievalSettings `json:"retrievalSettings"`
}

type UpdateChatSessionModeRequest struct {
	SocraticMode bool `json:"socraticMode"`
}

type StreamChunkPayload struct {
	MessageID string `json:"message_id"`
	SessionID string `json:"session_id"`
	Chunk     string `json:"chunk"`
	Done      bool   `json:"done"`
	Error     string `json:"error,omitempty"`
	Step      string `json:"step,omitempty"`
}

type UpdateChatSessionTitleRequest struct {
	Title string `json:"title" binding:"required"`
}

type CitationPayload struct {
	DocumentID     string  `json:"document_id"`
	DocumentName   string  `json:"document_name"`
	ChunkContent   string  `json:"chunk_content"`
	ChunkIndex     int     `json:"chunk_index"`
	TotalChunks    int     `json:"total_chunks"`
	RelevanceScore float64 `json:"relevance_score"`
	Position       int     `json:"position"`

	ChunkID     string `json:"chunk_id"`
	StartChar   *int   `json:"start_char"`
	EndChar     *int   `json:"end_char"`
	Page        int    `json:"page"`
	SectionPath string `json:"section_path"`
}

type CreateCitationsRequest struct {
	MessageID string            `json:"message_id" binding:"required"`
	Citations []CitationPayload `json:"citations" binding:"required"`
	Trace     json.RawMessage   `json:"trace"`
}

type UpdateDocumentStatusRequest struct {
	DocumentID string `json:"document_id" binding:"required"`
	Status     string `json:"status" binding:"required"`
	Progress   int    `json:"progress"`
}
