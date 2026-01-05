package user

import (
	"applehub-api/internal/domain/user"
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/pkg/validator"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
)

type UserHandler struct {
	service user.UserService
}

func NewUserHandler(service user.UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

// Register new user with role "reader"
func (h *UserHandler) RegisterUser(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.RegisterInput{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserHandler] RegisterUser - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err,
		})
	}

	if err := validator.Validate(&req); err != nil {
		log.Errorf("[UserHandler] RegisterUser - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "reader",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		log.Errorf("[UserHandler] RegisterUser - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to register user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User registered successfully",
	})
}

// Register new user with role "editor"
func (h *UserHandler) RegisterEditor(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.RegisterInput{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserHandler] RegisterEditor - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err,
		})
	}

	if err := validator.Validate(&req); err != nil {
		log.Errorf("[UserHandler] RegisterEditor - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "editor",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		log.Errorf("[UserHandler] RegisterEditor - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to register user",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Editor registered successfully",
	})
}

// Register new user with role "admin"
func (h *UserHandler) RegisterAdmin(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.RegisterInput{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserHandler] RegisterAdmin - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err,
		})
	}

	if err := validator.Validate(&req); err != nil {
		log.Errorf("[UserHandler] RegisterAdmin - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "admin",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		log.Errorf("[UserHandler] RegisterAdmin - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to register user: " + err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "Admin registered successfully",
	})
}

func (h *UserHandler) GetUserByEmail(c *fiber.Ctx) error {
	ctx := c.Context()
	email := c.Params("email")

	if email == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "Email parameter is required",
		})
	}

	data, err := h.service.GetByEmail(ctx, email)
	if err != nil {
		log.Errorf("[UserHandler] GetUserByEmail - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get user by email",
		})
	}

	resp := user.UserResponse{
		ID:    data.ID,
		Email: data.Email,
		Name:  data.Name,
		Role:  data.Role,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":    resp,
		"message": "User fetched successfully",
	})
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ID parameter is required",
		})
	}

	id := conv.StringToUint64(param)

	data, err := h.service.GetByID(ctx, id)
	if err != nil {
		log.Errorf("[UserHandler] GetUserByID - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to get user by ID",
		})
	}

	resp := user.UserResponse{
		ID:    data.ID,
		Email: data.Email,
		Name:  data.Name,
		Role:  data.Role,
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data":    resp,
		"message": "User fetched successfully",
	})
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ID parameter is required",
		})
	}

	id := conv.StringToUint64(param)

	req := user.UpdateUserInput{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserHandler] UpdateUser - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err,
		})
	}

	if err := validator.Validate(&req); err != nil {
		log.Errorf("[UserHandler] UpdateUser - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         req.Role,
	}

	if err := h.service.UpdateUser(ctx, id, userModel); err != nil {
		log.Errorf("[UserHandler] UpdateUser - 3: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to update user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User updated successfully",
	})
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "ID parameter is required",
		})
	}

	id := conv.StringToUint64(param)

	if err := h.service.DeleteUser(ctx, id); err != nil {
		log.Errorf("[UserHandler] DeleteUser - 1: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to delete user",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "User deleted successfully",
	})
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.LoginInput{}
	if err := c.BodyParser(&req); err != nil {
		log.Errorf("[UserHandler] Login - 1: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err,
		})
	}

	if err := validator.Validate(&req); err != nil {
		log.Errorf("[UserHandler] Login - 2: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	token, err := h.service.Login(ctx, req.Email, req.Password)
	if err != nil {
		log.Errorf("[UserHandler] Login - 3: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"message": "Invalid email or password",
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"token":   token,
		"message": "Login successful",
	})
}
