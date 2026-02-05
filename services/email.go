package services

import (
	"apispider-backend/config"
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"log"
	"time"

	"github.com/wneessen/go-mail"
)

//go:embed templates/emails/*.html templates/emails/*.txt
var templateFS embed.FS

// EmailService handles sending emails
type EmailService struct {
	client    *mail.Client
	from      string
	fromName  string
	enabled   bool
	templates *template.Template
}

// EmailData contains common fields for all email templates
type EmailData struct {
	Year    int
	Email   string
	LogoURL string
}

// ConfirmationEmailData for account confirmation emails
type ConfirmationEmailData struct {
	EmailData
	ConfirmationLink string
}

// PasswordResetEmailData for password reset emails
type PasswordResetEmailData struct {
	EmailData
	ResetLink string
}

// WorkspaceInviteEmailData for workspace invitation emails
type WorkspaceInviteEmailData struct {
	EmailData
	InviteLink    string
	WorkspaceName string
	InviterName   string
	Role          string
}

var emailService *EmailService

// InitEmailService initializes the email service
func InitEmailService() error {
	cfg := config.AppConfig

	// Parse templates from embedded filesystem
	tmpl, err := template.ParseFS(templateFS, "templates/emails/*.html", "templates/emails/*.txt")
	if err != nil {
		return fmt.Errorf("failed to parse email templates: %w", err)
	}

	emailService = &EmailService{
		from:      cfg.SMTPFrom,
		fromName:  cfg.SMTPFromName,
		enabled:   cfg.SMTPEnabled,
		templates: tmpl,
	}

	if !cfg.SMTPEnabled {
		log.Println("📧 Email service initialized in LOG-ONLY mode (SMTP_ENABLED=false)")
		return nil
	}

	// Create mail client
	client, err := mail.NewClient(cfg.SMTPHost,
		mail.WithPort(cfg.SMTPPort),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername(cfg.SMTPUser),
		mail.WithPassword(cfg.SMTPPassword),
		mail.WithTLSPortPolicy(mail.TLSMandatory),
	)
	if err != nil {
		return fmt.Errorf("failed to create mail client: %w", err)
	}

	emailService.client = client
	log.Printf("📧 Email service initialized with SMTP server: %s:%d", cfg.SMTPHost, cfg.SMTPPort)

	return nil
}

// GetEmailService returns the email service instance
func GetEmailService() *EmailService {
	return emailService
}

// sendEmail sends an email with both HTML and plain text versions
func (s *EmailService) sendEmail(to, subject, htmlTemplate, textTemplate string, data interface{}) error {
	// Render HTML template
	var htmlBody bytes.Buffer
	if err := s.templates.ExecuteTemplate(&htmlBody, htmlTemplate, data); err != nil {
		return fmt.Errorf("failed to render HTML template: %w", err)
	}

	// Render text template
	var textBody bytes.Buffer
	if err := s.templates.ExecuteTemplate(&textBody, textTemplate, data); err != nil {
		return fmt.Errorf("failed to render text template: %w", err)
	}

	// If SMTP is not enabled, just log the email
	if !s.enabled {
		log.Printf("📧 [LOG-ONLY] Email to: %s", to)
		log.Printf("📧 [LOG-ONLY] Subject: %s", subject)
		log.Printf("📧 [LOG-ONLY] Text Body:\n%s", textBody.String())
		log.Println("📧 [LOG-ONLY] ----------------------------------------")
		return nil
	}

	// Create message
	msg := mail.NewMsg()

	if err := msg.FromFormat(s.fromName, s.from); err != nil {
		return fmt.Errorf("failed to set from address: %w", err)
	}

	if err := msg.To(to); err != nil {
		return fmt.Errorf("failed to set to address: %w", err)
	}

	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextPlain, textBody.String())
	msg.AddAlternativeString(mail.TypeTextHTML, htmlBody.String())

	// Send email
	if err := s.client.DialAndSend(msg); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	log.Printf("📧 Email sent successfully to: %s (Subject: %s)", to, subject)
	return nil
}

// SendConfirmationEmail sends an account confirmation email
func (s *EmailService) SendConfirmationEmail(email, confirmationLink string) error {
	data := ConfirmationEmailData{
		EmailData: EmailData{
			Year:  time.Now().Year(),
			Email: email,
			LogoURL: fmt.Sprintf("%s/logo.png",
				config.AppConfig.FrontendBaseURL),
		},
		ConfirmationLink: confirmationLink,
	}

	return s.sendEmail(
		email,
		"Confirm Your Email - APISpider",
		"confirmation.html",
		"confirmation.txt",
		data,
	)
}

// SendPasswordResetEmail sends a password reset email
func (s *EmailService) SendPasswordResetEmail(email, resetLink string) error {
	data := PasswordResetEmailData{
		EmailData: EmailData{
			Year:  time.Now().Year(),
			Email: email,
			LogoURL: fmt.Sprintf("%s/logo.png",
				config.AppConfig.FrontendBaseURL),
		},
		ResetLink: resetLink,
	}

	return s.sendEmail(
		email,
		"Reset Your Password - APISpider",
		"password_reset.html",
		"password_reset.txt",
		data,
	)
}

// SendWorkspaceInviteEmail sends a workspace invitation email
func (s *EmailService) SendWorkspaceInviteEmail(email, inviteLink, workspaceName, inviterName, role string) error {
	data := WorkspaceInviteEmailData{
		EmailData: EmailData{
			Year:  time.Now().Year(),
			Email: email,
			LogoURL: fmt.Sprintf("%s/logo.png",
				config.AppConfig.FrontendBaseURL),
		},
		InviteLink:    inviteLink,
		WorkspaceName: workspaceName,
		InviterName:   inviterName,
		Role:          role,
	}

	return s.sendEmail(
		email,
		fmt.Sprintf("You're Invited to %s - APISpider", workspaceName),
		"workspace_invite.html",
		"workspace_invite.txt",
		data,
	)
}
