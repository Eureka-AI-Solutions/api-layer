package services

import (
	"context"
	"github.com/dimmig/api/models"
	"github.com/dimmig/api/repo/repo_interfaces"
	"github.com/google/uuid"
)

type UserService struct {
	repo repo_interfaces.UserInterface
}

func NewUserService(repo repo_interfaces.UserInterface) *UserService {
	return &UserService{repo: repo}
}

func (u *UserService) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	return u.repo.GetUserByEmail(ctx, email)
}

func (u *UserService) GetUserByID(ctx context.Context, id uuid.UUID) (*models.User, error) {
	return u.repo.GetUserByID(ctx, id)
}
