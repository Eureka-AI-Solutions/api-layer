package models

import "github.com/google/uuid"

type DocumentStatus string

const (
	DocumentStatusPending     DocumentStatus = "pending"
	DocumentStatusProcessing  DocumentStatus = "processing"
	DocumentStatusReady       DocumentStatus = "ready"
	DocumentStatusSummarizing DocumentStatus = "summarizing"
	DocumentStatusFailed      DocumentStatus = "failed"
)

type Document struct {
	Base
	ID       uuid.UUID      `json:"id" bun:"id,pk,autoincrement"` // string because GCS file name
	UserID   uuid.UUID      `json:"userId" bun:"user_id,notnull"`
	Name     string         `json:"name" bun:"title,notnull"`
	Size     int64          `json:"size" bun:"size,notnull"`
	Ext      string         `json:"ext" bun:"ext,notnull"`
	Status   DocumentStatus `json:"status" bun:"status,notnull,default:'pending'"`
	Progress int            `json:"progress" bun:"progress,notnull,default:0"`
}
