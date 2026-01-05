package user

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/ports"
	"context"
	"errors"

	"github.com/gofiber/fiber/v2/log"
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
	checkUser, err := s.repo.FindByEmail(ctx, user.Email)
	if err == nil && checkUser != nil {
		log.Errorf("[UserService] Register - 0: user with email %s already exists", user.Email)
		return errors.New("Email already in use")
	}

	password, err := conv.HashPassword(user.PasswordHash)
	if err != nil {
		log.Errorf("[UserService] Register - 1: %v", err)
		return err
	}

	user.PasswordHash = password

	err = s.repo.CreateUser(ctx, user)
	if err != nil {
		log.Errorf("[UserService] Register - 2: %v", err)
		return err
	}

	return nil
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		log.Errorf("[UserUsecase] GetByEmail - 1: %v", err)
		return nil, err
	}
	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uint64) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Errorf("[UserUsecase] GetByID - 1: %v", err)
		return nil, err
	}
	return user, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id uint64, user models.User) error {
	existing, err := s.repo.FindByID(ctx, id)
	if err != nil {
		log.Errorf("[UserService] UpdateUser - 1: %v", err)
		return err
	}

	if user.Name != "" {
		existing.Name = user.Name
	}

	if user.Email != "" {
		existing.Email = user.Email
	}

	if user.PasswordHash != "" {
		password, err := conv.HashPassword(user.PasswordHash)
		if err != nil {
			log.Errorf("[UserService] UpdateUser - 2: %v", err)
			return err
		}
		existing.PasswordHash = password
	}

	err = s.repo.UpdateUser(ctx, *existing)
	if err != nil {
		log.Errorf("[UserService] UpdateUser - 3: %v", err)
		return err
	}

	return nil
}

func (s *UserService) DeleteUser(ctx context.Context, id uint64) error {
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		log.Errorf("[UserService] Delete - 1: %v", err)
		return err
	}

	if err := s.repo.Delete(ctx, id); err != nil {
		log.Errorf("[UserService] Delete - 2: %v", err)
		return err
	}

	return nil
}

func (s *UserService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repo.FindByEmail(ctx, email)
	if err != nil {
		log.Errorf("[UserService] Login - 1: %v", err)
		return "", errors.New("Invalid email or password")
	}

	if !conv.CheckPasswordHash(password, user.PasswordHash) {
		return "", errors.New("Invalid email or password")
	}

	token, err := s.token.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		log.Errorf("[UserService] Login - 2: %v", err)
		return "", err
	}

	return token, nil
}
