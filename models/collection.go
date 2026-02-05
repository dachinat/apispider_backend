package models

import (
	"time"

	"gorm.io/gorm"
)

type Collection struct {
	ID          uint           `gorm:"primaryKey" json:"id"`
	UserID      uint           `gorm:"not null;index" json:"user_id"`
	WorkspaceID *uint          `gorm:"index" json:"workspace_id"`
	Name        string         `gorm:"not null" json:"name"`
	Description string         `json:"description"`
	Requests    []Request      `gorm:"foreignKey:CollectionID" json:"requests,omitempty"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`
}

// CollectionInput is used for creating/updating collections (no nested validation)
type CollectionInput struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	WorkspaceID *uint  `json:"workspace_id"`
}
