package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"strings"

	"apispider-backend/config"
	"apispider-backend/services"
)

func GenerateRandomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return ""
	}
	return hex.EncodeToString(b)
}

func frontendBaseURL() string {
	if config.AppConfig == nil {
		return "https://apispider.com"
	}
	base := strings.TrimSpace(config.AppConfig.FrontendBaseURL)
	if base == "" {
		return "https://apispider.com"
	}
	return strings.TrimRight(base, "/")
}

func BuildWorkspaceInviteLink(token string) string {
	return fmt.Sprintf("%s/accept-invite?token=%s", frontendBaseURL(), token)
}

func SendConfirmationEmail(email, token string) error {
	confirmationLink := fmt.Sprintf("%s/confirm-email?token=%s", frontendBaseURL(), token)

	emailSvc := services.GetEmailService()
	if emailSvc != nil {
		emailSvc.SendConfirmationEmail(email, confirmationLink)
	}

	// Fallback to log if service not initialized
	log.Printf("📧 [FALLBACK] Confirmation email to %s: %s", email, confirmationLink)
	return nil
}

func SendWorkspaceInviteEmail(email, token string) error {
	inviteLink := BuildWorkspaceInviteLink(token)

	emailSvc := services.GetEmailService()
	if emailSvc != nil {
		// Use empty strings for optional fields (workspaceName, inviterName, role)
		// These can be enhanced later when more context is available
		emailSvc.SendWorkspaceInviteEmail(email, inviteLink, "", "", "")
	}

	// Fallback to log if service not initialized
	log.Printf("📧 [FALLBACK] Workspace invite email to %s: %s", email, inviteLink)
	return nil
}

// SendWorkspaceInviteEmailWithDetails sends a workspace invitation email with full details
func SendWorkspaceInviteEmailWithDetails(email, token, workspaceName, inviterName, role string) error {
	inviteLink := BuildWorkspaceInviteLink(token)

	emailSvc := services.GetEmailService()
	if emailSvc != nil {
		emailSvc.SendWorkspaceInviteEmail(email, inviteLink, workspaceName, inviterName, role)
	}

	// Fallback to log if service not initialized
	log.Printf("📧 [FALLBACK] Workspace invite email to %s for workspace '%s': %s", email, workspaceName, inviteLink)
	return nil
}

func SendPasswordResetEmail(email, token string) error {
	resetLink := fmt.Sprintf("%s/reset-password?token=%s", frontendBaseURL(), token)

	emailSvc := services.GetEmailService()
	if emailSvc != nil {
		emailSvc.SendPasswordResetEmail(email, resetLink)
	}

	// Fallback to log if service not initialized
	log.Printf("📧 [FALLBACK] Password reset email to %s: %s", email, resetLink)
	return nil
}
