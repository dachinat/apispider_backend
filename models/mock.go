package models

import (
	"time"

	"gorm.io/gorm"
)

type MockServer struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	WorkspaceID *uint          `json:"workspace_id" gorm:"index"`
	Name        string         `json:"name" gorm:"not null"`
	Slug        string         `json:"slug" gorm:"not null;uniqueIndex"`
	IsPublished bool           `json:"is_published" gorm:"default:false"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	Endpoints []MockEndpoint `json:"endpoints" gorm:"foreignKey:MockServerID;constraint:OnDelete:CASCADE"`
	User      User           `json:"-" gorm:"foreignKey:UserID"`
	Workspace *Workspace     `json:"-" gorm:"foreignKey:WorkspaceID"`
}

type MockEndpoint struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	MockServerID uint      `json:"mock_server_id" gorm:"not null;index"`
	Method       string    `json:"method" gorm:"not null"`
	Path         string    `json:"path" gorm:"not null"`
	ResponseCode int       `json:"response_code" gorm:"default:200"`
	ResponseBody string    `json:"response_body"`
	Delay        int       `json:"delay" gorm:"default:0"` // in milliseconds
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (MockServer) TableName() string {
	return "mock_servers"
}

func (MockEndpoint) TableName() string {
	return "mock_endpoints"
}
