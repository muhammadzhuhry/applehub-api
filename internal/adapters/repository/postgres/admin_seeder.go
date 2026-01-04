package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"

	"github.com/gofiber/fiber/v2/log"
	"gorm.io/gorm"
)

func SeedAdmin(db *gorm.DB) {
	bytes, err := conv.HashPassword("admin123")
	if err != nil {
		log.Fatalf("%s : %v", err.Error(), err)
	}

	// Mapping admin
	admin := models.User{
		Email:        "admin@email.com",
		Name:         "superadmin",
		PasswordHash: bytes,
		Role:         "admin",
	}

	if err := db.FirstOrCreate(&admin, models.User{Email: "admin@email.com"}).Error; err != nil {
		log.Fatalf("%s : %v", err.Error(), err)
	} else {
		log.Infof("Admin %s user created", admin.Name)
	}
}
