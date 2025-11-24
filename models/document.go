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
