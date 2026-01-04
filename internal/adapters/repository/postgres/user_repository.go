package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/ports"
	"context"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(postgres *Postgres) ports.UserRepository {
	return &UserRepository{
		db: postgres.DB,
	}
}

// CreateUser implements [ports.UserRepository].
func (u *UserRepository) CreateUser(ctx context.Context, user models.User) error {
	return u.db.WithContext(ctx).Create(&user).Error
}

// FindByEmail implements [ports.UserRepository].
func (u *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user := models.User{}
	err := u.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		log.Errorf("[UserRepository] FindByEmail - 1: %v", err)
		return nil, err
	}
	return &user, nil
}

// FindByID implements [ports.UserRepository].
func (u *UserRepository) FindByID(ctx context.Context, id uint64) (*models.User, error) {
	user := models.User{}
	err := u.db.WithContext(ctx).Where("id = ?", id).
		// Preload("Articles").
		First(&user).Error
	if err != nil {
		log.Errorf("[UserRepository] FindByID - 1: %v", err)
		return nil, err
	}
	return &user, nil
}

// UpdateUser implements [ports.UserRepository].
func (u *UserRepository) UpdateUser(ctx context.Context, user models.User) error {
	return u.db.WithContext(ctx).Where("id = ?", user.ID).Updates(&user).Error
}

// Delete implements [ports.UserRepository].
func (u *UserRepository) Delete(ctx context.Context, id uint64) error {
	return u.db.WithContext(ctx).Where("id = ?", id).Delete(&models.User{}).Error
}
