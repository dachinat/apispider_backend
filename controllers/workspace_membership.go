package controllers

import (
	"net/http"
	"strings"
	"time"

	"apispider-backend/config"
	"apispider-backend/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func EnsureOwnerWorkspaceMemberships(userID uint) error {
	var owned []models.Workspace
	if err := config.DB.Where("user_id = ?", userID).Find(&owned).Error; err != nil {
		return err
	}

	for _, ws := range owned {
		var member models.WorkspaceMember
		err := config.DB.Unscoped().Where("workspace_id = ? AND user_id = ?", ws.ID, userID).First(&member).Error
		if err == nil {
			// If membership exists but was soft-deleted, restore it.
			// This prevents unique constraint violations on (workspace_id, user_id).
			updates := map[string]interface{}{
				"role": models.WorkspaceRoleAdmin,
			}
			if member.DeletedAt.Valid {
				updates["deleted_at"] = nil
			}
			if err := config.DB.Unscoped().Model(&member).Updates(updates).Error; err != nil {
				return err
			}
			continue
		}
		if err != gorm.ErrRecordNotFound {
			return err
		}

		create := models.WorkspaceMember{
			WorkspaceID: ws.ID,
			UserID:      userID,
			Role:        models.WorkspaceRoleAdmin,
		}

		if err := config.DB.Create(&create).Error; err != nil {
			return err
		}
	}

	return nil
}

func GetWorkspaceMember(userID uint, workspaceID uint) (models.WorkspaceMember, error) {
	var member models.WorkspaceMember
	err := config.DB.Where("workspace_id = ? AND user_id = ?", workspaceID, userID).First(&member).Error
	return member, err
}

func RequireWorkspaceRoles(c *gin.Context, workspaceID uint, roles ...models.WorkspaceRole) (models.WorkspaceMember, bool) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return models.WorkspaceMember{}, false
	}

	if err := EnsureOwnerWorkspaceMemberships(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
		return models.WorkspaceMember{}, false
	}

	member, err := GetWorkspaceMember(userID, workspaceID)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			return models.WorkspaceMember{}, false
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
		return models.WorkspaceMember{}, false
	}

	if len(roles) == 0 {
		return member, true
	}

	for _, r := range roles {
		if member.Role == r {
			return member, true
		}
	}

	c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
	return models.WorkspaceMember{}, false
}

func InvitationEmailMatchesUser(invitedEmail string, userEmail string) bool {
	return strings.EqualFold(strings.TrimSpace(invitedEmail), strings.TrimSpace(userEmail))
}

func IsInvitationExpired(inv models.WorkspaceInvitation) bool {
	return !inv.ExpiresAt.IsZero() && time.Now().After(inv.ExpiresAt)
}
