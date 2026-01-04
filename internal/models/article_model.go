package models

import (
	"time"

	"gorm.io/gorm"
)

type Article struct {
	ID           uint64         `gorm:"primaryKey;autoIncrement"`
	Title        string         `gorm:"type:varchar(500);not null;size:500"`
	Slug         string         `gorm:"type:varchar(500);unique;not null;size:500"`
	Excerpt      *string        `gorm:"type:text;"`
	Content      string         `gorm:"type:text;not null"`
	ThumbnailURL *string        `gorm:"type:text;"`
	CategoryID   *uint64        `gorm:"column:category_id"`
	AuthorID     *uint64        `gorm:"column:author_id"`
	Views        int            `gorm:"default:0"`
	IsPublished  bool           `gorm:"default:false"`
	PublishedAt  *time.Time     `gorm:"type:timestamptz"`
	DeletedAt    gorm.DeletedAt `gorm:"index"`
	CreatedAt    time.Time      `gorm:"type:timestamptz;default:current_timestamp"`
	UpdatedAt    time.Time      `gorm:"type:timestamptz;default:current_timestamp"`

	// Relations (lazy loading)
	Category Category `gorm:"foreignKey:CategoryID;constraint:OnDelete:RESTRICT"`
	Author   User     `gorm:"foreignKey:AuthorID;constraint:OnDelete:SET NULL"`

	gorm.Model
}

// TableName sets the insert table name for this struct type
func (Article) TableName() string {
	return "articles"
}

func (a *Article) BeforeSave(tx *gorm.DB) error {
	a.UpdatedAt = time.Now()

	// Auto set published_at on publish
	if a.IsPublished && a.PublishedAt == nil {
		now := time.Now()
		a.PublishedAt = &now
	}
	return nil
}
