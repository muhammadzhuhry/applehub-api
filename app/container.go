package app

import (
	"applehub-api/internal/adapters/repository/postgres"
	"applehub-api/internal/config"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
}

func BuildContainer() *Container {
	config := config.NewConfig()

	// Initialize postgres database connection
	_, err := postgres.ConnectionPostgres(*config)
	if err != nil {
		log.Fatalf("Failed to connect postgres db: %v", err)
	}

	return &Container{}
}
