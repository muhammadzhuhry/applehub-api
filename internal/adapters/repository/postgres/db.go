package postgres

import (
	"applehub-api/internal/config"
	"applehub-api/internal/models"
	"fmt"
	logg "log"
	"os"
	"time"

	"github.com/rs/zerolog/log"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Postgres struct {
	DB *gorm.DB
}

func ConnectionPostgres(cfg config.Config) (*Postgres, error) {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", cfg.SqlDB.User, cfg.SqlDB.Password, cfg.SqlDB.Host, cfg.SqlDB.Port, cfg.SqlDB.DBName)

	newLogger := gormlogger.New(
		logg.New(os.Stdout, "\r\n", logg.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Error,
			IgnoreRecordNotFoundError: true,
			Colorful:                  false,
		},
	)

	db, err := gorm.Open(postgres.Open(connString), &gorm.Config{
		TranslateError: true,
		Logger:         newLogger,
	})
	if err != nil {
		log.Error().Err(err).Msg("failed to connect postgres")
		return nil, err
	}

	// Auto migrate = create tables if not exist
	db.AutoMigrate(&models.User{}, &models.Article{}, &models.Category{})
	sqlDB, err := db.DB()
	if err != nil {
		log.Error().Err(err).Msg("failed to get sql db from gorm")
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
