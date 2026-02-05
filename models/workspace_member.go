package models

import (
	"time"

	"gorm.io/gorm"
)

type WorkspaceRole string

const (
	WorkspaceRoleAdmin  WorkspaceRole = "admin"
	WorkspaceRoleEditor WorkspaceRole = "editor"
	WorkspaceRoleViewer WorkspaceRole = "viewer"
)

type WorkspaceMember struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	WorkspaceID uint           `json:"workspace_id" gorm:"not null;index;uniqueIndex:idx_workspace_members_workspace_user"`
	UserID      uint           `json:"user_id" gorm:"not null;index;uniqueIndex:idx_workspace_members_workspace_user"`
	Role        WorkspaceRole  `json:"role" gorm:"type:varchar(20);not null"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

func (WorkspaceMember) TableName() string {
	return "workspace_members"
}
