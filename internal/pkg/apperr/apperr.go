package apperr

import "net/http"

type AppError struct {
	Status  int    `json:"-"`
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Err     error  `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func New(status int, code string, message string, err error) *AppError {
	return &AppError{
		Status:  status,
		Success: false,
		Code:    code,
		Message: message,
		Err:     err,
	}
}

var (
	BadRequest         = New(http.StatusBadRequest, "BAD_REQUEST", "The request was invalid or cannot be served.", nil)
	Unauthorized       = New(http.StatusUnauthorized, "UNAUTHORIZED", "You are not authorized to access this resource.", nil)
	Forbidden          = New(http.StatusForbidden, "FORBIDDEN", "You do not have permission to access this resource.", nil)
	NotFound           = New(http.StatusNotFound, "NOT_FOUND", "The requested resource was not found.", nil)
	Conflict           = New(http.StatusConflict, "CONFLICT", "The request could not be completed due to a conflict with the current state of the resource.", nil)
	InternalServer     = New(http.StatusInternalServerError, "INTERNAL_SERVER_ERROR", "An internal server error occurred.", nil)
	EmailExists        = New(http.StatusConflict, "EMAIL_EXISTS", "The email address is already in use by another account.", nil)
	InvalidCredentials = New(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Invalid email or password.", nil)
)
