package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/ports"
	"context"
	"errors"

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
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return apperr.NotFound
	}
	return nil
}

// ListUsers implements [ports.UserRepository].
func (u *UserRepository) ListUsers(ctx context.Context, req ports.UserListFilter) ([]models.User, int, error) {
	limit := req.Limit
	page := req.Page
	offset := (page - 1) * limit

	// Whitelist of sortable fields
	sortColumns := map[string]string{
		"id":         "id",
		"name":       "name",
		"email":      "email",
		"role":       "role",
		"created_at": "created_at",
	}

	sortCol := sortColumns[req.SortBy]
	if req.SortBy == "" {
		sortCol = "created_at"
	}

	order := "DESC"
	if req.SortOrder == "asc" {
		order = "ASC"
	}

	query := u.db.WithContext(ctx).Model(&models.User{}).
		Select("id", "name", "email", "role", "avatar_url")

	// SEARCH
	if req.Search != "" {
		like := "%" + req.Search + "%"
		query = query.Where("name ILIKE ? OR email ILIKE ?", like, like)
	}

	// Get total count
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Get paginated
	var users []models.User

	if err := query.Order(sortCol + " " + order).Limit(limit).Offset(offset).Find(&users).Error; err != nil {
		return nil, 0, err
	}

	return users, int(total), nil
}
