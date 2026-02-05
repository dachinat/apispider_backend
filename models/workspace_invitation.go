package models

import (
	"time"

	"gorm.io/gorm"
)

type WorkspaceInvitationStatus string

const (
	WorkspaceInvitationStatusPending  WorkspaceInvitationStatus = "pending"
	WorkspaceInvitationStatusAccepted WorkspaceInvitationStatus = "accepted"
	WorkspaceInvitationStatusRevoked  WorkspaceInvitationStatus = "revoked"
	WorkspaceInvitationStatusExpired  WorkspaceInvitationStatus = "expired"
)

type WorkspaceInvitation struct {
	ID              uint                      `json:"id" gorm:"primaryKey"`
	WorkspaceID     uint                      `json:"workspace_id" gorm:"not null;index"`
	Email           string                    `json:"email" gorm:"not null;index"`
	Role            WorkspaceRole             `json:"role" gorm:"type:varchar(20);not null"`
	Token           string                    `json:"token" gorm:"not null;uniqueIndex"`
	InvitedByUserID uint                      `json:"invited_by_user_id" gorm:"not null;index"`
	Status          WorkspaceInvitationStatus `json:"status" gorm:"type:varchar(20);not null"`
	ExpiresAt       time.Time                 `json:"expires_at" gorm:"index"`
	CreatedAt       time.Time                 `json:"created_at"`
	UpdatedAt       time.Time                 `json:"updated_at"`
	DeletedAt       gorm.DeletedAt            `json:"-" gorm:"index"`
}

func (WorkspaceInvitation) TableName() string {
	return "workspace_invitations"
}
