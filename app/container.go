package app

import (
	handlerUser "applehub-api/internal/adapters/handler/user"
	"applehub-api/internal/adapters/repository/postgres"
	"applehub-api/internal/config"
	domainUser "applehub-api/internal/domain/user"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	UserHandler handlerUser.UserHandler
}

func BuildContainer() *Container {
	config := config.NewConfig()

	// Initialize postgres database connection
	db, err := postgres.ConnectionPostgres(*config)
	if err != nil {
		log.Fatalf("Failed to connect postgres db: %v", err)
	}

	userRepo := postgres.NewUserRepository(db)
	userService := domainUser.NewUserService(userRepo)
	userHandler := handlerUser.NewUserHandler(*userService)

	return &Container{
		UserHandler: *userHandler,
	}
}
