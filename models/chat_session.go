package models

import "github.com/google/uuid"

type ChatSession struct {
	Base
	ID     uuid.UUID `json:"id" bun:"id,pk,autoincrement"`
	UserID uuid.UUID `json:"userId" bun:"user_id,notnull"`
	Title  string    `json:"title" bun:"title,notnull"`
}
