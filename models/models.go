package models

import (
	"time"
	"gorm.io/gorm"
)

type URL struct {
	ID         uint           `json:"id" gorm:"primaryKey"`
	ShortCode  string         `json:"short_code" gorm:"uniqueIndex;not null"`
	Original   string         `json:"original_url" gorm:"not null"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `json:"deleted_at" gorm:"index"`
	ClickCount int            `json:"click_count" gorm:"default:0"`
}