package ports

import (
	"applehub-api/internal/models"
	"context"
)

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, user models.User) error
	FindByID(ctx context.Context, id uint64) (*models.User, error)
	UpdateUser(ctx context.Context, user models.User) error
	Delete(ctx context.Context, id uint64) error
	ListUsers(ctx context.Context, page, limit int) ([]models.User, int, error)
}
