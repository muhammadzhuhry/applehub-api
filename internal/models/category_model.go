package models

import (
	"time"

	"gorm.io/gorm"
)

type Category struct {
	ID          uint64         `gorm:"primaryKey;autoIncrement"`
	Name        string         `gorm:"type:varchar(100);unique;not null;size:100"`
	Slug        string         `gorm:"type:varchar(100);uniqueIndex:idx_categories_slug;not null;size:100"`
	Description *string        `gorm:"type:text"`
	Color       string         `gorm:"type:varchar(7);not_null;default:'#000000';size:7"`
	CreatedAt   time.Time      `gorm:"type:timestamptz;default:current_timestamp"`
	UpdatedAt   time.Time      `gorm:"type:timestamptz;default:current_timestamp"`
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// TableName sets the insert table name for this struct type
func (Category) TableName() string {
	return "categories"
}

// BeforeSave is a GORM hook that is called before saving a Category entity.
func (c *Category) BeforeSave(tx *gorm.DB) error {
	c.UpdatedAt = time.Now()
	return nil
}
