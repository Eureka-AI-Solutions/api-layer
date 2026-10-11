package repo

import (
	"context"
	"time"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/responses"
	"github.com/uptrace/bun"
)

type AdminRepo struct {
	db *bun.DB
}

func NewAdminRepo(db *bun.DB) *AdminRepo {
	return &AdminRepo{db: db}
}

func (r *AdminRepo) ListUsers(ctx context.Context) ([]responses.AdminUserRow, error) {
	var rows []responses.AdminUserRow
	err := r.db.NewRaw(`
		SELECT u.id, u.full_name, u.email, u.role, u.blocked, u.created_at,
			(SELECT count(*) FROM documents d WHERE d.user_id = u.id AND d.deleted_at IS NULL) AS documents,
			(SELECT count(*) FROM chat_sessions s WHERE s.user_id = u.id AND s.deleted_at IS NULL) AS sessions,
			(SELECT count(*) FROM messages m JOIN chat_sessions s ON s.id = m.session_id
				WHERE s.user_id = u.id AND m.deleted_at IS NULL) AS messages,
			(SELECT count(*) FROM quizzes q WHERE q.user_id = u.id AND q.deleted_at IS NULL) AS quizzes
		FROM users u
		WHERE u.deleted_at IS NULL
		ORDER BY u.created_at`).Scan(ctx, &rows)
	return rows, err
}

func (r *AdminRepo) Stats(ctx context.Context) (*responses.AdminStats, error) {
	stats := &responses.AdminStats{DocsByStatus: map[string]int{}}
	count := func(table string, extra ...string) (int, error) {
		q := r.db.NewSelect().Table(table).Where("deleted_at IS NULL")
		for _, e := range extra {
			q = q.Where(e)
		}
		return q.Count(ctx)
	}

	for field, call := range map[string]func() (int, error){
		"users":     func() (int, error) { return count("users") },
		"admins":    func() (int, error) { return count("users", "role = 'admin'") },
		"blocked":   func() (int, error) { return count("users", "blocked = true") },
		"documents": func() (int, error) { return count("documents") },
		"sessions":  func() (int, error) { return count("chat_sessions") },
		"messages":  func() (int, error) { return count("messages") },
		"quizzes":   func() (int, error) { return count("quizzes") },
		"attempts":  func() (int, error) { return count("quiz_attempts") },
	} {
		n, err := call()
		if err != nil {
			return nil, err
		}
		switch field {
		case "users":
			stats.Users = n
		case "admins":
			stats.Admins = n
		case "blocked":
			stats.Blocked = n
		case "documents":
			stats.Documents = n
		case "sessions":
			stats.Sessions = n
		case "messages":
			stats.Messages = n
		case "quizzes":
			stats.Quizzes = n
		case "attempts":
			stats.Attempts = n
		}
	}

	var byStatus []struct {
		Status string
		Count  int
	}
	err := r.db.NewSelect().Table("documents").
		Column("status").ColumnExpr("count(*) AS count").
		Where("deleted_at IS NULL").Group("status").Scan(ctx, &byStatus)
	if err != nil {
		return nil, err
	}
	for _, s := range byStatus {
		stats.DocsByStatus[s.Status] = s.Count
	}

	since := func(table, interval string) (int, error) {
		return r.db.NewSelect().Table(table).
			Where("deleted_at IS NULL").
			Where("created_at >= now() - interval ?", interval).Count(ctx)
	}
	for field, call := range map[string]func() (int, error){
		"newUsers7":  func() (int, error) { return since("users", "7 days") },
		"newUsers30": func() (int, error) { return since("users", "30 days") },
		"messages7":  func() (int, error) { return since("messages", "7 days") },
		"messages30": func() (int, error) { return since("messages", "30 days") },
	} {
		n, err := call()
		if err != nil {
			return nil, err
		}
		switch field {
		case "newUsers7":
			stats.NewUsers7 = n
		case "newUsers30":
			stats.NewUsers30 = n
		case "messages7":
			stats.Messages7 = n
		case "messages30":
			stats.Messages30 = n
		}
	}

	active, err := r.db.NewSelect().
		TableExpr("messages m").Join("JOIN chat_sessions s ON s.id = m.session_id").
		ColumnExpr("count(DISTINCT s.user_id)").
		Where("m.deleted_at IS NULL").Where("m.created_at >= now() - interval '7 days'").Count(ctx)
	if err != nil {
		return nil, err
	}
	stats.ActiveUsers7 = active
	return stats, nil
}

func (r *AdminRepo) UserDetail(ctx context.Context, id string) (*responses.AdminUserDetail, error) {
	var user models.User
	if err := r.db.NewSelect().Model(&user).Where("id = ?", id).Scan(ctx); err != nil {
		return nil, err
	}

	detail := &responses.AdminUserDetail{
		ID: user.ID, FullName: user.FullName, Email: user.Email, Role: string(user.Role),
		Blocked: user.Blocked, CreatedAt: user.CreatedAt, UpdatedAt: user.UpdatedAt,
		DocsByStatus: map[string]int{}, Documents: []responses.AdminUserDocument{},
	}

	var err error
	if detail.Sessions, err = r.db.NewSelect().Table("chat_sessions").
		Where("user_id = ?", id).Where("deleted_at IS NULL").Count(ctx); err != nil {
		return nil, err
	}
	if detail.Messages, err = r.db.NewSelect().TableExpr("messages m").
		Join("JOIN chat_sessions s ON s.id = m.session_id").
		Where("s.user_id = ?", id).Where("m.deleted_at IS NULL").Count(ctx); err != nil {
		return nil, err
	}
	if detail.Quizzes, err = r.db.NewSelect().Table("quizzes").
		Where("user_id = ?", id).Where("deleted_at IS NULL").Count(ctx); err != nil {
		return nil, err
	}
	if detail.Attempts, err = r.db.NewSelect().Table("quiz_attempts").
		Where("user_id = ?", id).Where("deleted_at IS NULL").Count(ctx); err != nil {
		return nil, err
	}

	var agg struct {
		Avg      float64
		LastSeen *time.Time
	}
	if err = r.db.NewSelect().TableExpr("quiz_attempts").
		ColumnExpr("coalesce(avg(score::float / nullif(total, 0)) * 100, 0) AS avg").
		Where("user_id = ?", id).Where("deleted_at IS NULL").Scan(ctx, &agg.Avg); err != nil {
		return nil, err
	}
	detail.AvgScore = agg.Avg

	_ = r.db.NewSelect().TableExpr("messages m").
		Join("JOIN chat_sessions s ON s.id = m.session_id").
		ColumnExpr("max(m.created_at)").
		Where("s.user_id = ?", id).Where("m.deleted_at IS NULL").Scan(ctx, &detail.LastActiveAt)

	var docs []struct {
		Title     string
		Status    string
		Ext       string
		Size      int64
		CreatedAt time.Time
	}
	if err = r.db.NewSelect().Table("documents").
		Column("title", "status", "ext", "size", "created_at").
		Where("user_id = ?", id).Where("deleted_at IS NULL").
		OrderExpr("created_at DESC").Limit(10).Scan(ctx, &docs); err != nil {
		return nil, err
	}
	for _, doc := range docs {
		detail.DocsByStatus[doc.Status]++
		detail.Documents = append(detail.Documents, responses.AdminUserDocument{
			Name: doc.Title, Status: doc.Status, Ext: doc.Ext, Size: doc.Size, CreatedAt: doc.CreatedAt,
		})
	}
	return detail, nil
}

func (r *AdminRepo) SetRole(ctx context.Context, id string, role models.UserRole) error {
	_, err := r.db.NewUpdate().Model((*models.User)(nil)).
		Set("role = ?", role).Where("id = ?", id).Exec(ctx)
	return err
}

func (r *AdminRepo) SetBlocked(ctx context.Context, id string, blocked bool) error {
	_, err := r.db.NewUpdate().Model((*models.User)(nil)).
		Set("blocked = ?", blocked).Where("id = ?", id).Exec(ctx)
	return err
}
