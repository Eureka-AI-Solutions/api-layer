package models

import (
	"time"

	"github.com/google/uuid"
)

type ChatSession struct {
	Base
	ID     uuid.UUID `json:"id" bun:"id,pk,autoincrement"`
	UserID uuid.UUID `json:"userId" bun:"user_id,notnull"`
	Title  string    `json:"title" bun:"title,notnull"`

	// default:false is load-bearing: the migrator emits ADD COLUMN ... NOT NULL, which Postgres rejects on a non-empty table without a DEFAULT.
	SocraticMode bool `json:"socraticMode" bun:"socratic_mode,notnull,default:false"`

	Messages []Message `json:"messages" bun:"rel:has-many,join:id=session_id"`
}

type ChatSessionListOptions struct {
	Limit    int
	Before   *time.Time
	BeforeID *uuid.UUID
	Query    string
}
