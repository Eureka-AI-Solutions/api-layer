package models

import "time"

type Base struct {
	CreatedAt time.Time  `json:"createdAt" bun:"created_at,notnull,default:current_timestamp"`
	UpdatedAt time.Time  `json:"updatedAt" bun:"updated_at,notnull,default:current_timestamp"`
	DeletedAt *time.Time `json:"deletedAt" bun:"deleted_at"`
}
