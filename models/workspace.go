package models

import (
	"time"

	"gorm.io/gorm"
)

type Workspace struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	Name        string         `json:"name" gorm:"not null"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User         User          `json:"-" gorm:"foreignKey:UserID"`
	Collections  []Collection  `json:"-" gorm:"foreignKey:WorkspaceID"`
	Environments []Environment `json:"-" gorm:"foreignKey:WorkspaceID"`
	History      []History     `json:"-" gorm:"foreignKey:WorkspaceID"`
}

// TableName specifies the table name for Workspace
func (Workspace) TableName() string {
	return "workspaces"
}
