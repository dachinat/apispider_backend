package controllers

import (
	"net/http"
	"strconv"
	"time"

	"apispider-backend/config"
	"apispider-backend/models"
	"apispider-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type workspaceMemberResponse struct {
	ID          uint                 `json:"id"`
	WorkspaceID uint                 `json:"workspace_id"`
	UserID      uint                 `json:"user_id"`
	Email       string               `json:"email"`
	Name        string               `json:"name"`
	Avatar      string               `json:"avatar"`
	Role        models.WorkspaceRole `json:"role"`
}

func RemoveWorkspaceMember(c *gin.Context) {
	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	memberID64, err := strconv.ParseUint(c.Param("memberId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid member ID"})
		return
	}
	memberID := uint(memberID64)

	var member models.WorkspaceMember
	if err := config.DB.Where("id = ? AND workspace_id = ?", memberID, workspaceID).First(&member).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Backwards-compatible fallback: allow passing user_id instead of membership id.
			if err2 := config.DB.Where("workspace_id = ? AND user_id = ?", workspaceID, memberID).First(&member).Error; err2 != nil {
				if err2 == gorm.ErrRecordNotFound {
					c.JSON(http.StatusNotFound, gin.H{"error": "Member not found"})
					return
				}
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch member"})
				return
			}
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch member"})
			return
		}
	}

	requestingUserID := c.GetUint("userID")
	if requestingUserID != 0 && member.UserID == requestingUserID {
		c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot remove yourself"})
		return
	}

	var workspace models.Workspace
	if err := config.DB.Select("id, user_id").Where("id = ?", workspaceID).First(&workspace).Error; err == nil {
		if workspace.UserID == member.UserID {
			c.JSON(http.StatusBadRequest, gin.H{"error": "You cannot remove the workspace owner"})
			return
		}
	}

	if err := config.DB.Delete(&member).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove member"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Member removed"})
}

func GetWorkspaceMembers(c *gin.Context) {
	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID)
	if !ok {
		return
	}

	var members []workspaceMemberResponse
	if err := config.DB.
		Table("workspace_members wm").
		Select("wm.id, wm.workspace_id, wm.user_id, u.email, u.name, u.avatar, wm.role").
		Joins("JOIN users u ON u.id = wm.user_id").
		Where("wm.workspace_id = ? AND wm.deleted_at IS NULL", workspaceID).
		Order("u.email ASC").
		Scan(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace members"})
		return
	}

	c.JSON(http.StatusOK, members)
}

type workspaceInvitationResponse struct {
	ID          uint                             `json:"id"`
	WorkspaceID uint                             `json:"workspace_id"`
	Email       string                           `json:"email"`
	Role        models.WorkspaceRole             `json:"role"`
	Status      models.WorkspaceInvitationStatus `json:"status"`
	ExpiresAt   time.Time                        `json:"expires_at"`
	CreatedAt   time.Time                        `json:"created_at"`
	InvitedByID uint                             `json:"invited_by_user_id"`
	Token       string                           `json:"-"`
	InviteLink  string                           `json:"invite_link"`
}

func ResendWorkspaceInvitation(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	invitationID64, err := strconv.ParseUint(c.Param("invitationId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invitation ID"})
		return
	}
	invitationID := uint(invitationID64)

	var invitation models.WorkspaceInvitation
	if err := config.DB.Where("id = ? AND workspace_id = ?", invitationID, workspaceID).First(&invitation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitation"})
		return
	}

	if invitation.Status != models.WorkspaceInvitationStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only pending invitations can be resent"})
		return
	}

	token := utils.GenerateRandomToken()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	if err := config.DB.Model(&invitation).Updates(map[string]interface{}{
		"token":              token,
		"expires_at":         expiresAt,
		"invited_by_user_id": userID,
		"status":             models.WorkspaceInvitationStatusPending,
	}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resend invitation"})
		return
	}

	if err := utils.SendWorkspaceInviteEmail(invitation.Email, token); err != nil {
		// ignore send errors for now
	}

	c.JSON(http.StatusOK, gin.H{
		"message":     "Invitation resent",
		"invite_link": utils.BuildWorkspaceInviteLink(token),
	})
}

func RevokeWorkspaceInvitation(c *gin.Context) {
	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	invitationID64, err := strconv.ParseUint(c.Param("invitationId"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid invitation ID"})
		return
	}
	invitationID := uint(invitationID64)

	var invitation models.WorkspaceInvitation
	if err := config.DB.Where("id = ? AND workspace_id = ?", invitationID, workspaceID).First(&invitation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitation"})
		return
	}

	if invitation.Status == models.WorkspaceInvitationStatusRevoked {
		c.JSON(http.StatusOK, gin.H{"message": "Invitation revoked"})
		return
	}

	if invitation.Status != models.WorkspaceInvitationStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Only pending invitations can be revoked"})
		return
	}

	if err := config.DB.Model(&invitation).Update("status", models.WorkspaceInvitationStatusRevoked).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to revoke invitation"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Invitation revoked"})
}

func GetWorkspaceInvitations(c *gin.Context) {
	requestingUserID := c.GetUint("userID")
	if requestingUserID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	var invitations []workspaceInvitationResponse
	if err := config.DB.
		Table("workspace_invitations wi").
		Select("wi.id, wi.workspace_id, wi.email, wi.role, wi.status, wi.expires_at, wi.created_at, wi.invited_by_user_id as invited_by_id, wi.token as token").
		Where("wi.workspace_id = ?", workspaceID).
		Order("wi.created_at DESC").
		Scan(&invitations).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace invitations"})
		return
	}

	for i := range invitations {
		if invitations[i].Status == models.WorkspaceInvitationStatusPending && invitations[i].InvitedByID == requestingUserID {
			invitations[i].InviteLink = utils.BuildWorkspaceInviteLink(invitations[i].Token)
		}
	}

	c.JSON(http.StatusOK, invitations)
}

type createWorkspaceInvitationRequest struct {
	Email string               `json:"email" binding:"required,email"`
	Role  models.WorkspaceRole `json:"role" binding:"required"`
}

type inviterInfo struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

type workspaceInvitationLookupResponse struct {
	Email         string               `json:"email"`
	UserExists    bool                 `json:"user_exists"`
	Role          models.WorkspaceRole `json:"role"`
	WorkspaceID   uint                 `json:"workspace_id"`
	WorkspaceName string               `json:"workspace_name"`
	InvitedBy     inviterInfo          `json:"invited_by"`
}

func GetWorkspaceInvitation(c *gin.Context) {
	token := c.Param("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token"})
		return
	}

	var invitation models.WorkspaceInvitation
	if err := config.DB.Where("token = ?", token).First(&invitation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitation"})
		return
	}

	if invitation.Status != models.WorkspaceInvitationStatusPending {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invitation is not pending"})
		return
	}

	if IsInvitationExpired(invitation) {
		_ = config.DB.Model(&invitation).Update("status", models.WorkspaceInvitationStatusExpired).Error
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invitation has expired"})
		return
	}

	var user models.User
	userExists := config.DB.Where("email = ?", invitation.Email).First(&user).Error == nil

	var workspace models.Workspace
	_ = config.DB.Select("id, name").Where("id = ?", invitation.WorkspaceID).First(&workspace).Error

	var inviter models.User
	_ = config.DB.Select("id, name, email").Where("id = ?", invitation.InvitedByUserID).First(&inviter).Error

	c.JSON(http.StatusOK, workspaceInvitationLookupResponse{
		Email:         invitation.Email,
		UserExists:    userExists,
		Role:          invitation.Role,
		WorkspaceID:   invitation.WorkspaceID,
		WorkspaceName: workspace.Name,
		InvitedBy: inviterInfo{
			Name:  inviter.Name,
			Email: inviter.Email,
		},
	})
}

func CreateWorkspaceInvitation(c *gin.Context) {
	userID := c.GetUint("userID")
	if userID == 0 {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}

	workspaceID64, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid workspace ID"})
		return
	}
	workspaceID := uint(workspaceID64)

	_, ok := RequireWorkspaceRoles(c, workspaceID, models.WorkspaceRoleAdmin)
	if !ok {
		return
	}

	var req createWorkspaceInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Role != models.WorkspaceRoleAdmin && req.Role != models.WorkspaceRoleEditor && req.Role != models.WorkspaceRoleViewer {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid role"})
		return
	}

	var workspace models.Workspace
	if err := config.DB.Where("id = ?", workspaceID).First(&workspace).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Workspace not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch workspace"})
		return
	}

	var existingUser models.User
	userExists := config.DB.Where("email = ?", req.Email).First(&existingUser).Error == nil
	if userExists {
		var existingMember models.WorkspaceMember
		err := config.DB.Where("workspace_id = ? AND user_id = ?", workspaceID, existingUser.ID).First(&existingMember).Error
		if err == nil {
			c.JSON(http.StatusConflict, gin.H{"error": "User is already a member of this workspace"})
			return
		}
		if err != gorm.ErrRecordNotFound {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate membership"})
			return
		}
	}

	token := utils.GenerateRandomToken()
	expiresAt := time.Now().Add(7 * 24 * time.Hour)

	var invitation models.WorkspaceInvitation
	err = config.DB.Where("workspace_id = ? AND email = ? AND status = ?", workspaceID, req.Email, models.WorkspaceInvitationStatusPending).First(&invitation).Error
	if err != nil && err != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invitation"})
		return
	}

	if err == nil {
		invitation.Role = req.Role
		invitation.Token = token
		invitation.ExpiresAt = expiresAt
		invitation.InvitedByUserID = userID
		if err := config.DB.Save(&invitation).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invitation"})
			return
		}
	} else {
		invitation = models.WorkspaceInvitation{
			WorkspaceID:     workspaceID,
			Email:           req.Email,
			Role:            req.Role,
			Token:           token,
			InvitedByUserID: userID,
			Status:          models.WorkspaceInvitationStatusPending,
			ExpiresAt:       expiresAt,
		}
		if err := config.DB.Create(&invitation).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create invitation"})
			return
		}
	}

	if err := utils.SendWorkspaceInviteEmail(req.Email, invitation.Token); err != nil {
		// ignore send errors for now
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":     "Invitation sent",
		"invite_link": utils.BuildWorkspaceInviteLink(invitation.Token),
	})
}

type acceptInvitationResponse struct {
	WorkspaceID   uint                 `json:"workspace_id"`
	WorkspaceName string               `json:"workspace_name"`
	Role          models.WorkspaceRole `json:"role"`
	InvitedBy     inviterInfo          `json:"invited_by"`
}

func AcceptWorkspaceInvitation(c *gin.Context) {
	userID := c.GetUint("userID")
	userEmailAny, exists := c.Get("userEmail")
	if userID == 0 || !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
		return
	}
	userEmail := userEmailAny.(string)

	token := c.Param("token")
	if token == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid token"})
		return
	}

	var invitation models.WorkspaceInvitation
	if err := config.DB.Where("token = ?", token).First(&invitation).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Invitation not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch invitation"})
		return
	}

	if invitation.Status != models.WorkspaceInvitationStatusPending {
		if invitation.Status == models.WorkspaceInvitationStatusAccepted {
			if !InvitationEmailMatchesUser(invitation.Email, userEmail) {
				c.JSON(http.StatusForbidden, gin.H{"error": "This invitation is not for your account"})
				return
			}

			var existing models.WorkspaceMember
			err := config.DB.Where("workspace_id = ? AND user_id = ?", invitation.WorkspaceID, userID).First(&existing).Error
			if err == nil {
				var workspace models.Workspace
				_ = config.DB.Select("id, name").Where("id = ?", invitation.WorkspaceID).First(&workspace).Error

				var inviter models.User
				_ = config.DB.Select("id, name, email").Where("id = ?", invitation.InvitedByUserID).First(&inviter).Error

				c.JSON(http.StatusOK, acceptInvitationResponse{
					WorkspaceID:   invitation.WorkspaceID,
					WorkspaceName: workspace.Name,
					Role:          invitation.Role,
					InvitedBy: inviterInfo{
						Name:  inviter.Name,
						Email: inviter.Email,
					},
				})
				return
			}
			if err != gorm.ErrRecordNotFound {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
				return
			}
		}

		c.JSON(http.StatusBadRequest, gin.H{"error": "Invitation is not pending"})
		return
	}

	if IsInvitationExpired(invitation) {
		_ = config.DB.Model(&invitation).Update("status", models.WorkspaceInvitationStatusExpired).Error
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invitation has expired"})
		return
	}

	if !InvitationEmailMatchesUser(invitation.Email, userEmail) {
		c.JSON(http.StatusForbidden, gin.H{"error": "This invitation is not for your account"})
		return
	}

	var workspace models.Workspace
	_ = config.DB.Select("id, name").Where("id = ?", invitation.WorkspaceID).First(&workspace).Error

	var inviter models.User
	_ = config.DB.Select("id, name, email").Where("id = ?", invitation.InvitedByUserID).First(&inviter).Error

	if err := EnsureOwnerWorkspaceMemberships(userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate workspace membership"})
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		var existing models.WorkspaceMember
		err := tx.Unscoped().Where("workspace_id = ? AND user_id = ?", invitation.WorkspaceID, userID).First(&existing).Error
		if err != nil && err != gorm.ErrRecordNotFound {
			return err
		}

		if err == nil {
			// Membership already exists. If it was soft-deleted, restore it.
			if existing.DeletedAt.Valid {
				updates := map[string]interface{}{
					"deleted_at": nil,
					"role":       invitation.Role,
				}
				if err := tx.Unscoped().Model(&existing).Updates(updates).Error; err != nil {
					return err
				}
			} else {
				// Ensure role is up to date in case invite changed it.
				if err := tx.Model(&existing).Update("role", invitation.Role).Error; err != nil {
					return err
				}
			}
		} else {
			member := models.WorkspaceMember{
				WorkspaceID: invitation.WorkspaceID,
				UserID:      userID,
				Role:        invitation.Role,
			}
			if err := tx.Create(&member).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&invitation).Update("status", models.WorkspaceInvitationStatusAccepted).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to accept invitation"})
		return
	}

	c.JSON(http.StatusOK, acceptInvitationResponse{
		WorkspaceID:   invitation.WorkspaceID,
		WorkspaceName: workspace.Name,
		Role:          invitation.Role,
		InvitedBy: inviterInfo{
			Name:  inviter.Name,
			Email: inviter.Email,
		},
	})
}
