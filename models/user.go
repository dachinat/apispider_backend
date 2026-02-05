package models

import (
	"strings"
	"time"

	"github.com/go-universal/avatar"
	"gorm.io/gorm"
)

type User struct {
	ID                uint           `gorm:"primaryKey" json:"id"`
	Email             string         `gorm:"uniqueIndex;not null" json:"email"`
	Password          string         `gorm:"not null" json:"-"` // Don't include password in JSON
	Name              string         `gorm:"not null" json:"name"`
	Avatar            string         `gorm:"type:text" json:"avatar"`
	IsCustomAvatar    bool           `gorm:"default:false" json:"is_custom_avatar"` // Store generated avatar
	IsConfirmed       bool           `gorm:"default:false" json:"is_confirmed"`
	ConfirmationToken string         `json:"-"`
	ResetToken        string         `json:"-"`
	ResetTokenExpiry  *time.Time     `json:"-"`
	Theme             string         `gorm:"default:null" json:"theme"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	DeletedAt         gorm.DeletedAt `gorm:"index" json:"-"`
}

// UserResponse is used for API responses (without password)
type UserResponse struct {
	ID             uint      `json:"id"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	Avatar         string    `json:"avatar"`
	IsCustomAvatar bool      `json:"is_custom_avatar"`
	IsConfirmed    bool      `json:"is_confirmed"`
	Theme          string    `json:"theme"`
	CreatedAt      time.Time `json:"created_at"`
}

func (u *User) ToResponse() UserResponse {
	// Use stored avatar if available, otherwise generate new one
	avatarBase64 := u.Avatar
	if avatarBase64 == "" {
		factory := avatar.
			New().
			DefaultPalettes().
			CircleShape().
			Build()
		textAvatar := factory.NewText(u.GetFirstName(), "")
		textAvatar.RandomizeShape().RandomizePalette()
		avatarBase64 = textAvatar.Base64()
	}

	return UserResponse{
		ID:             u.ID,
		Email:          u.Email,
		Name:           u.Name,
		Avatar:         avatarBase64,
		IsCustomAvatar: u.IsCustomAvatar,
		IsConfirmed:    u.IsConfirmed,
		Theme:          u.Theme,
		CreatedAt:      u.CreatedAt,
	}
}

// GenerateAvatar generates and stores a new avatar for the user
// GetFirstName extracts the first name from the full name
func (u *User) GetFirstName() string {
	parts := strings.Split(strings.TrimSpace(u.Name), " ")
	if len(parts) > 0 {
		return parts[0]
	}
	return u.Name
}

func (u *User) GenerateAvatar(name string) string {
	factory := avatar.
		New().
		DefaultPalettes().
		CircleShape().
		Build()
	textAvatar := factory.NewText(u.GetFirstName(), "")
	textAvatar.RandomizeShape().RandomizePalette()
	return textAvatar.Base64()
}

// LoginRequest for login endpoint
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// SignupRequest for signup endpoint
type SignupRequest struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type AuthResponse struct {
	User         UserResponse `json:"user"`
	Token        string       `json:"token"`
	IsFirstLogin bool         `json:"is_first_login"`
}
