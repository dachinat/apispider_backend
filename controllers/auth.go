package controllers

import (
	"apispider-backend/config"
	"apispider-backend/models"
	"apispider-backend/utils"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func Signup(c *gin.Context) {
	var input models.SignupRequest

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Check if user already exists
	var existingUser models.User
	if err := config.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusConflict, gin.H{"error": "User with this email already exists"})
		return
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	invitedAutoConfirm := false
	var invitation models.WorkspaceInvitation
	invErr := config.DB.
		Where("email = ? AND status = ?", input.Email, models.WorkspaceInvitationStatusPending).
		Order("created_at DESC").
		First(&invitation).Error
	if invErr != nil && invErr != gorm.ErrRecordNotFound {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to validate invitations"})
		return
	}
	if invErr == nil {
		if IsInvitationExpired(invitation) {
			_ = config.DB.Model(&invitation).Update("status", models.WorkspaceInvitationStatusExpired).Error
		} else {
			invitedAutoConfirm = true
		}
	}

	// Generate confirmation token
	confirmationToken := utils.GenerateRandomToken()

	// Create user
	user := models.User{
		Name:              input.Name,
		Email:             input.Email,
		Password:          hashedPassword,
		IsConfirmed:       invitedAutoConfirm,
		ConfirmationToken: confirmationToken,
	}
	if invitedAutoConfirm {
		user.ConfirmationToken = ""
	}

	// Generate avatar once during signup using first name
	firstName := strings.Split(strings.TrimSpace(input.Name), " ")[0]
	user.Avatar = user.GenerateAvatar(firstName)

	if err := config.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user"})
		return
	}

	if !invitedAutoConfirm {
		// Send confirmation email
		if err := utils.SendConfirmationEmail(user.Email, confirmationToken); err != nil {
			log.Printf("Failed to send confirmation email: %v", err)
		}
	}

	message := "Registration successful. Please check your email to confirm your account."
	if invitedAutoConfirm {
		message = "Registration successful. You can now log in."
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": message,
		"user":    user.ToResponse(),
	})
}

func Login(c *gin.Context) {
	var loginReq models.LoginRequest

	if err := c.ShouldBindJSON(&loginReq); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Find user
	var user models.User
	if err := config.DB.Where("email = ?", loginReq.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Check password
	if !utils.CheckPassword(loginReq.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	// Check if email is confirmed
	if !user.IsConfirmed {
		var invitation models.WorkspaceInvitation
		invErr := config.DB.
			Where("email = ? AND status = ?", user.Email, models.WorkspaceInvitationStatusPending).
			Order("created_at DESC").
			First(&invitation).Error
		if invErr == nil && !IsInvitationExpired(invitation) {
			user.IsConfirmed = true
			user.ConfirmationToken = ""
			if err := config.DB.Save(&user).Error; err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to confirm invited user"})
				return
			}
		} else {
			c.JSON(http.StatusForbidden, gin.H{"error": "Please confirm your email before logging in"})
			return
		}
	}

	// Generate token
	token, err := utils.GenerateToken(user.ID, user.Email)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate token"})
		return
	}

	isFirstLogin := user.Theme == ""

	c.JSON(http.StatusOK, models.AuthResponse{
		User:         user.ToResponse(),
		Token:        token,
		IsFirstLogin: isFirstLogin,
	})
}

func ConfirmEmail(c *gin.Context) {
	token := c.Param("token")

	var user models.User
	if err := config.DB.Where("confirmation_token = ?", token).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired confirmation token"})
		return
	}

	user.IsConfirmed = true
	user.ConfirmationToken = ""

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to confirm email"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Email confirmed successfully. You can now log in.",
		"email":   user.Email,
	})
}

func ResendConfirmation(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	if user.IsConfirmed {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email is already confirmed"})
		return
	}

	// Generate new confirmation token
	user.ConfirmationToken = utils.GenerateRandomToken()

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update confirmation token"})
		return
	}

	// Send confirmation email
	if err := utils.SendConfirmationEmail(user.Email, user.ConfirmationToken); err != nil {
		log.Printf("Failed to send confirmation email: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "Confirmation email has been resent."})
}

func ForgotPassword(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required,email"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		// We return OK even if user not found for security reasons
		c.JSON(http.StatusOK, gin.H{"message": "If an account exists with this email, a reset link has been sent."})
		return
	}

	// Generate reset token
	token := utils.GenerateRandomToken()
	expiry := time.Now().Add(1 * time.Hour)

	user.ResetToken = token
	user.ResetTokenExpiry = &expiry

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate reset token"})
		return
	}

	// Send reset email
	if err := utils.SendPasswordResetEmail(user.Email, token); err != nil {
		log.Printf("Failed to send reset email: %v", err)
	}

	c.JSON(http.StatusOK, gin.H{"message": "If an account exists with this email, a reset link has been sent."})
}

func ResetPassword(c *gin.Context) {
	var input struct {
		Token    string `json:"token" binding:"required"`
		Password string `json:"password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.Where("reset_token = ?", input.Token).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid or expired reset token"})
		return
	}

	// Check if expired
	if user.ResetTokenExpiry == nil || time.Now().After(*user.ResetTokenExpiry) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Reset token has expired"})
		return
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user.Password = hashedPassword
	user.ResetToken = ""
	user.ResetTokenExpiry = nil

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Password has been reset successfully. You can now log in.",
		"email":   user.Email,
	})
}

func GetMe(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user.ToResponse())
}

func UpdateName(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input struct {
		Name string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Update name and regenerate avatar only if using letter-based avatar
	user.Name = input.Name
	// Only regenerate avatar if not using a custom image avatar
	if !user.IsCustomAvatar {
		user.Avatar = user.GenerateAvatar(user.GetFirstName())
		user.IsCustomAvatar = false
	}

	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		return
	}

	c.JSON(http.StatusOK, user.ToResponse())
}

func UpdatePassword(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input struct {
		CurrentPassword string `json:"current_password" binding:"required"`
		NewPassword     string `json:"new_password" binding:"required,min=6"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Check current password
	if !utils.CheckPassword(input.CurrentPassword, user.Password) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid current password"})
		return
	}

	// Ensure new password is different from current
	if input.CurrentPassword == input.NewPassword {
		c.JSON(http.StatusBadRequest, gin.H{"error": "New password must be different from the current password"})
		return
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(input.NewPassword)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user.Password = hashedPassword
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Password updated successfully"})
}

func UpdateTheme(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var input struct {
		Theme string `json:"theme" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Theme = input.Theme
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update name"})
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update theme"})
		return
	}

	c.JSON(http.StatusOK, user.ToResponse())
}

func UpdateAvatar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	// Limit request body size to 3MB (base64 of 2MB image is ~2.7MB + JSON overhead)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 3*1024*1024)

	var input struct {
		Avatar string `json:"avatar" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		// Check if it's a size limit error
		if err.Error() == "http: request body too large" {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Avatar image too large. Maximum size is 2MB"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate that it's a valid base64 data URL
	if len(input.Avatar) < 22 || input.Avatar[:5] != "data:" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid avatar format. Expected base64 data URL"})
		return
	}

	// Additional size check (2MB file = ~2.7MB base64)
	if len(input.Avatar) > 2800000 {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "Avatar image too large. Maximum size is 2MB"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	user.Avatar = input.Avatar
	user.IsCustomAvatar = true
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update avatar"})
		return
	}

	c.JSON(http.StatusOK, user.ToResponse())
}

func RemoveAvatar(c *gin.Context) {
	userID, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	// Reset to letter-based avatar
	user.Avatar = user.GenerateAvatar(user.GetFirstName())
	user.IsCustomAvatar = false
	if err := config.DB.Save(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to remove avatar"})
		return
	}

	c.JSON(http.StatusOK, user.ToResponse())
}
