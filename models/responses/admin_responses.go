package responses

import (
	"time"

	"github.com/google/uuid"
)

type AdminUserRow struct {
	ID        uuid.UUID `json:"id"`
	FullName  string    `json:"fullName"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	Blocked   bool      `json:"blocked"`
	CreatedAt time.Time `json:"createdAt"`
	Documents int       `json:"documents"`
	Sessions  int       `json:"sessions"`
	Messages  int       `json:"messages"`
	Quizzes   int       `json:"quizzes"`
}

type AdminStats struct {
	Users        int            `json:"users"`
	Admins       int            `json:"admins"`
	Blocked      int            `json:"blocked"`
	Documents    int            `json:"documents"`
	Sessions     int            `json:"sessions"`
	Messages     int            `json:"messages"`
	Quizzes      int            `json:"quizzes"`
	Attempts     int            `json:"attempts"`
	DocsByStatus map[string]int `json:"docsByStatus"`

	ActiveUsers7 int `json:"activeUsers7"`
	NewUsers7    int `json:"newUsers7"`
	NewUsers30   int `json:"newUsers30"`
	Messages7    int `json:"messages7"`
	Messages30   int `json:"messages30"`
}

type AdminUserDocument struct {
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	Ext       string    `json:"ext"`
	Size      int64     `json:"size"`
	CreatedAt time.Time `json:"createdAt"`
}

type AdminUserDetail struct {
	ID           uuid.UUID           `json:"id"`
	FullName     string              `json:"fullName"`
	Email        string              `json:"email"`
	Role         string              `json:"role"`
	Blocked      bool                `json:"blocked"`
	CreatedAt    time.Time           `json:"createdAt"`
	UpdatedAt    time.Time           `json:"updatedAt"`
	Sessions     int                 `json:"sessions"`
	Messages     int                 `json:"messages"`
	Quizzes      int                 `json:"quizzes"`
	Attempts     int                 `json:"attempts"`
	AvgScore     float64             `json:"avgScore"`
	LastActiveAt *time.Time          `json:"lastActiveAt"`
	DocsByStatus map[string]int      `json:"docsByStatus"`
	Documents    []AdminUserDocument `json:"documents"`
}
