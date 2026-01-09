package user

import (
	"applehub-api/internal/adapters/handler/response"
	"applehub-api/internal/domain/user"
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/pkg/validator"
	"applehub-api/internal/ports"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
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

	req := user.RegisterRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "reader",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		return err
	}

	return response.Created(c, nil, "User registered successfully")
}

// Register new user with role "editor"
func (h *UserHandler) RegisterEditor(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.RegisterRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "editor",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		return err
	}

	return response.Created(c, nil, "Editor registered successfully")
}

// Register new user with role "admin"
func (h *UserHandler) RegisterAdmin(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.RegisterRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         "admin",
	}

	if err := h.service.Register(ctx, userModel); err != nil {
		return err
	}

	return response.Created(c, nil, "Admin registered successfully")
}

func (h *UserHandler) GetUserByEmail(c *fiber.Ctx) error {
	ctx := c.Context()
	email := c.Params("email")

	if email == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Email parameter is required")
	}

	data, err := h.service.GetByEmail(ctx, email)
	if err != nil {
		return err
	}

	resp := user.UserResponse{
		ID:    data.ID,
		Email: data.Email,
		Name:  data.Name,
		Role:  data.Role,
	}

	return response.Success(c, resp, "User fetched successfully")
}

func (h *UserHandler) GetUserByID(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID parameter is required")
	}

	id := conv.StringToUint64(param)

	data, err := h.service.GetByID(ctx, id)
	if err != nil {
		return err
	}

	resp := user.UserResponse{
		ID:    data.ID,
		Email: data.Email,
		Name:  data.Name,
		Role:  data.Role,
	}

	return response.Success(c, resp, "User fetched successfully")
}

func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID parameter is required")
	}

	id := conv.StringToUint64(param)

	req := user.UpdateUserRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userModel := models.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: req.Password,
		Role:         req.Role,
	}

	if err := h.service.UpdateUser(ctx, id, userModel); err != nil {
		return err
	}

	return response.Success(c, nil, "User updated successfully")
}

func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID parameter is required")
	}

	id := conv.StringToUint64(param)

	if err := h.service.DeleteUser(ctx, id); err != nil {
		return err
	}

	return response.Success(c, nil, "User deleted successfully")
}

func (h *UserHandler) Login(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.LoginRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	userData, token, err := h.service.Login(ctx, req.Email, req.Password)
	if err != nil {
		return err
	}

	resp := user.LoginResponse{
		User: user.UserResponse{
			ID:    userData.ID,
			Email: userData.Email,
			Name:  userData.Name,
			Role:  userData.Role,
		},
		Token: token,
	}

	return response.Success(c, resp, "Login successfully")
}

func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
	ctx := c.Context()

	req := user.GetListRequest{}
	if err := c.QueryParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid query parameters")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	payload := ports.UserListFilter{
		Page:      req.Page,
		Limit:     req.Limit,
		Search:    req.Search,
		SortBy:    req.SortBy,
		SortOrder: req.SortOrder,
	}

	users, total, err := h.service.ListUsers(ctx, payload)
	if err != nil {
		return err
	}

	var resp []user.UserResponse
	for _, u := range users {
		resp = append(resp, user.UserResponse{
			ID:    u.ID,
			Email: u.Email,
			Name:  u.Name,
			Role:  u.Role,
		})
	}

	return response.Paginated(c, resp, total, req.Page, req.Limit, "Users fetched successfully")
}

func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	ctx := c.Context()

	raw := c.Locals("user")
	token, ok := raw.(*jwt.Token)
	if !ok || token == nil {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	fmt.Println(claims)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	userID, ok := claims["id"]
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	idFloat, ok := userID.(float64)
	if !ok {
		return fiber.NewError(fiber.StatusUnauthorized, "Unauthorized")
	}

	id := uint64(idFloat)

	data, err := h.service.GetByID(ctx, id)
	if err != nil {
		return err
	}

	resp := user.UserResponse{
		ID:    data.ID,
		Email: data.Email,
		Name:  data.Name,
		Role:  data.Role,
	}

	return response.Success(c, resp, "Profile fetched successfully")
}
