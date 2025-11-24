package models

import "github.com/google/uuid"

type User struct {
	Base
	ID       uuid.UUID `json:"id" bun:"id,pk,autoincrement"`
	FullName string    `json:"fullName" bun:"full_name,notnull"`
	Email    string    `json:"email" bun:"email,unique,notnull"`
	Password string    `json:"password" bun:"password,notnull"`
}
