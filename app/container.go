package app

import (
	authAdapter "applehub-api/internal/adapters/auth"
	"applehub-api/internal/adapters/repository/postgres"
	"applehub-api/internal/config"
	"time"

	handlerUser "applehub-api/internal/adapters/handler/user"
	domainUser "applehub-api/internal/domain/user"

	handlerCategory "applehub-api/internal/adapters/handler/category"
	domainCategory "applehub-api/internal/domain/category"

	handlerArticle "applehub-api/internal/adapters/handler/article"
	domainArticle "applehub-api/internal/domain/article"

	"github.com/gofiber/fiber/v2/log"
)

type Container struct {
	UserHandler     handlerUser.UserHandler
	CategoryHandler handlerCategory.CategoryHandler
	ArticleHandler  handlerArticle.ArticleHandler
}

func BuildContainer() *Container {
	config := config.NewConfig()

	// Initialize postgres database connection
	db, err := postgres.ConnectionPostgres(*config)
	if err != nil {
		log.Fatalf("Failed to connect postgres db: %v", err)
	}

	// Initialize JWT Provider
	jwtProvider := authAdapter.NewJWTProvider(
		config.JWT.Secret,
		config.JWT.Issuer,
		time.Duration(config.JWT.ExpiresMinutes)*time.Minute,
	)

	userRepo := postgres.NewUserRepository(db)
	userService := domainUser.NewUserService(userRepo, jwtProvider)
	userHandler := handlerUser.NewUserHandler(*userService)

	categoryRepo := postgres.NewCategoryRepository(db)
	categoryService := domainCategory.NewCategoryService(categoryRepo)
	categoryHandler := handlerCategory.NewCategoryHandler(*categoryService)

	articleRepo := postgres.NewArticleRepository(db)
	articleService := domainArticle.NewArticleService(articleRepo, categoryRepo, userRepo)
	articleHandler := handlerArticle.NewArticleHandler(*articleService)

	return &Container{
		UserHandler:     *userHandler,
		CategoryHandler: *categoryHandler,
		ArticleHandler:  *articleHandler,
	}
}
