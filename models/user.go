package models

import "github.com/google/uuid"

type UserRole string

const (
	RoleUser  UserRole = "user"
	RoleAdmin UserRole = "admin"
)

type User struct {
	Base
	ID       uuid.UUID `json:"id" bun:"id,pk,autoincrement"`
	FullName string    `json:"fullName" bun:"full_name,notnull"`
	Email    string    `json:"email" bun:"email,unique,notnull"`
	Password string    `json:"password" bun:"password,notnull"`
	Role     UserRole  `json:"role" bun:"role,notnull,default:'user'"`
	Blocked  bool      `json:"blocked" bun:"blocked,notnull,default:false"`
}
