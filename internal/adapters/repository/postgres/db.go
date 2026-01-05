package postgres

import (
	"applehub-api/internal/config"
	"applehub-api/internal/models"
	"fmt"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Postgres struct {
	DB *gorm.DB
}

func ConnectionPostgres(cfg config.Config) (*Postgres, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.SqlDB.User, cfg.SqlDB.Password, cfg.SqlDB.Host, cfg.SqlDB.Port, cfg.SqlDB.DBName)

	db, err := gorm.Open(postgres.Open(connString), &gorm.Config{
		TranslateError: true,
	})
	if err != nil {
		log.Errorf("[Postgres] ConnectionPostgres - 1: %v", err)
		return nil, err
	}

	// Auto migrate = create tables if not exist
	db.AutoMigrate(&models.User{}, &models.Article{}, &models.Category{})
	sqlDB, err := db.DB()
	if err != nil {
		log.Errorf("[Postgres] ConnectionPostgres - 2: %v", err)
		return nil, err
	}

	// Seeder admin user
	SeedAdmin(db)

	sqlDB.SetMaxIdleConns(cfg.SqlDB.DBMaxIdleConns)
	sqlDB.SetMaxOpenConns(cfg.SqlDB.DBMaxOpenConns)

	return &Postgres{
		DB: db,
	}, nil
}
