package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement"`
	Email        string         `gorm:"type:varchar(255);uniqueIndex:idx_users_email,expression:LOWER(email);not null;size:255"`
	PasswordHash string         `gorm:"type:varchar(255);not null;size:255"`
	Name         string         `gorm:"type:varchar(255);not null;size:255"`
	Role         string         `gorm:"type:varchar(20);default:reader;size:20;check:role IN ('reader','editor','admin')"`
	AvatarURL    *string        `gorm:"type:text;column:avatar_url"`
	IsActive     bool           `gorm:"default:true"`
	CreatedAt    time.Time      `gorm:"type:timestamptz;default:current_timestamp"`
	UpdatedAt    time.Time      `gorm:"type:timestamptz;default:current_timestamp"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

// TableName sets the insert table name for this struct type
func (User) TableName() string {
	return "users"
}

// BeforeSave is a GORM hook that is called before saving a User entity.
func (u *User) BeforeSave(tx *gorm.DB) error {
	u.UpdatedAt = time.Now()
	return nil
}
