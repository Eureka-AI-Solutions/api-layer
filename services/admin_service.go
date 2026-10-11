package services

import (
	"context"
	"errors"

	"github.com/dimmig/api/models"
	"github.com/dimmig/api/models/responses"
	"github.com/dimmig/api/repo"
)

var ErrInvalidRole = errors.New("role must be 'user' or 'admin'")

type AdminService struct {
	repo *repo.AdminRepo
}

func NewAdminService(repo *repo.AdminRepo) *AdminService {
	return &AdminService{repo: repo}
}

func (s *AdminService) ListUsers(ctx context.Context) ([]responses.AdminUserRow, error) {
	return s.repo.ListUsers(ctx)
}

func (s *AdminService) Stats(ctx context.Context) (*responses.AdminStats, error) {
	return s.repo.Stats(ctx)
}

func (s *AdminService) UserDetail(ctx context.Context, id string) (*responses.AdminUserDetail, error) {
	return s.repo.UserDetail(ctx, id)
}

func (s *AdminService) SetRole(ctx context.Context, id, role string) error {
	if role != string(models.RoleUser) && role != string(models.RoleAdmin) {
		return ErrInvalidRole
	}
	return s.repo.SetRole(ctx, id, models.UserRole(role))
}

func (s *AdminService) SetBlocked(ctx context.Context, id string, blocked bool) error {
	return s.repo.SetBlocked(ctx, id, blocked)
}
