package user

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/ports"
	"context"
	"fmt"
)

type UserService struct {
	repo  ports.UserRepository
	token ports.TokenProvider
}

func NewUserService(repo ports.UserRepository, token ports.TokenProvider) *UserService {
	return &UserService{
		repo:  repo,
		token: token,
	}
}

func (s *UserService) Register(ctx context.Context, user models.User) error {
	password, err := conv.HashPassword(user.PasswordHash)
	if err != nil {
		return fmt.Errorf("register: hash password: %w", err)
	}

	user.PasswordHash = password

	err = s.repo.CreateUser(ctx, user)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	if user == nil {
		return nil, apperr.NotFound
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uint64) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	if user == nil {
		return nil, apperr.NotFound
	}
	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id uint64, user models.User) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("update user: find existing: %w", err)
	}
	if existing == nil {
		return apperr.NotFound
	}

	// Apply patch
	if user.Name != "" {
		existing.Name = user.Name
	}

	if user.Email != "" {
		existing.Email = user.Email
	}

	if user.PasswordHash != "" {
		password, err := conv.HashPassword(user.PasswordHash)
		if err != nil {
			return fmt.Errorf("update user: hash password: %w", err)
		}
		existing.PasswordHash = password
	}

	err = s.repo.UpdateUser(ctx, *existing)
	if err != nil {
		return err
	}

	return nil
}

func (s *UserService) DeleteUser(ctx context.Context, id uint64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return err
	}
	return nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (*models.User, string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		return nil, "", fmt.Errorf("login: find user: %w", err)
	}

	if user == nil {
		return nil, "", apperr.InvalidCredentials
	}

	if !conv.CheckPasswordHash(password, user.PasswordHash) {
		return nil, "", apperr.InvalidCredentials
	}

	token, err := s.token.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, "", fmt.Errorf("login: generate token: %w", err)
	}

	return user, token, nil
}

func (s *UserService) ListUsers(ctx context.Context, page int, limit int) ([]models.User, int, error) {
	if page < 1 {
		page = 1
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	users, total, err := s.repo.ListUsers(ctx, page, limit)
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}
