package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/ports"
	"context"
	"errors"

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
	err := u.db.WithContext(ctx).Create(&user).Error
	if err != nil {
		log.Errorf("[UserRepository] CreateUser - 1: %v", err)
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return apperr.EmailExists
		}
		return err
	}
	return nil
}

// FindByEmail implements [ports.UserRepository].
func (u *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	user := models.User{}
	err := u.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		log.Errorf("[UserRepository] FindByEmail - 1: %v", err)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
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
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

// UpdateUser implements [ports.UserRepository].
func (u *UserRepository) UpdateUser(ctx context.Context, user models.User) error {
	tx := u.db.WithContext(ctx).Where("id = ?", user.ID).Updates(&user)
	if tx.Error != nil {
		log.Errorf("[UserRepository] UpdateUser - 1: %v", tx.Error)
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return apperr.NotFound
	}

	if errors.Is(tx.Error, gorm.ErrDuplicatedKey) {
		return apperr.EmailExists
	}
	return nil
}

// Delete implements [ports.UserRepository].
func (u *UserRepository) Delete(ctx context.Context, id uint64) error {
	tx := u.db.WithContext(ctx).Where("id = ?", id).Delete(&models.User{})
	if tx.Error != nil {
		log.Errorf("[UserRepository] Delete - 1: %v", tx.Error)
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return apperr.NotFound
	}
	return nil
}
