package repo

import (
	"context"
	"strings"

	"github.com/dimmig/api/models"
	"github.com/uptrace/bun"
)

type ChatSessionRepo struct {
	db *bun.DB
}

func NewChatSessionRepo(db *bun.DB) *ChatSessionRepo {
	return &ChatSessionRepo{db: db}
}

func (r *ChatSessionRepo) Create(ctx context.Context, chat *models.ChatSession) error {
	_, err := r.db.NewInsert().
		Model(chat).
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (r *ChatSessionRepo) GetByID(ctx context.Context, id string) (*models.ChatSession, error) {
	var chat models.ChatSession
	err := r.db.NewSelect().
		Model(&chat).
		Where("id = ?", id).
		Relation("Messages").
		Scan(ctx)
	if err != nil {
		return nil, err
	}
	return &chat, nil
}

func (r *ChatSessionRepo) Update(ctx context.Context, chat *models.ChatSession) error {
	_, err := r.db.NewUpdate().
		Model(chat).
		WherePK().
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (r *ChatSessionRepo) DeleteInTx(ctx context.Context, tx bun.Tx, id string) error {
	_, err := tx.NewDelete().
		Model(&models.ChatSession{}).
		Where("id = ?", id).
		Exec(ctx)
	if err != nil {
		return err
	}
	return nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *ChatSessionRepo) GetByUserID(ctx context.Context, userID string, opts models.ChatSessionListOptions) ([]*models.ChatSession, error) {
	var chats []*models.ChatSession
	q := r.db.NewSelect().
		Model(&chats).
		Where("user_id = ?", userID).
		Order("created_at DESC", "id DESC")

	if title := strings.TrimSpace(opts.Query); title != "" {
		q = q.Where(`title ILIKE ? ESCAPE '\'`, "%"+likeEscaper.Replace(title)+"%")
	}
	if opts.Before != nil && opts.BeforeID != nil {
		q = q.Where("(created_at, id) < (?, ?)", *opts.Before, *opts.BeforeID)
	} else if opts.Before != nil {
		q = q.Where("created_at < ?", *opts.Before)
	}
	if opts.Limit > 0 {
		q = q.Limit(opts.Limit)
	}

	err := q.Scan(ctx)
	if err != nil {
		return nil, err
	}
	return chats, nil
}
