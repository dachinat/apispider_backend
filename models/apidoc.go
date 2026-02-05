package models

import (
	"time"

	"gorm.io/gorm"
)

// APIDoc represents a published API documentation page
type APIDoc struct {
	ID          uint   `json:"id" gorm:"primaryKey"`
	UserID      uint   `json:"user_id" gorm:"not null;index"`
	WorkspaceID *uint  `json:"workspace_id" gorm:"index"`
	Name        string `json:"name" gorm:"not null"`
	Slug        string `json:"slug" gorm:"not null;uniqueIndex"`
	IsPublished bool   `json:"is_published" gorm:"default:false"`

	// Documentation content
	Summary string `json:"summary"`

	// Selected collections (stored as JSON array of IDs)
	CollectionIDs string `json:"collection_ids" gorm:"type:text"` // JSON array: [1,2,3]

	// Snapshot of collections and requests at publish time
	Snapshot string `json:"snapshot" gorm:"type:text"` // JSON snapshot of collections with requests

	// Appearance settings
	Theme        string `json:"theme" gorm:"default:'apispider-light'"` // apispider-light, apispider-dark
	LogoURLLight string `json:"logo_url_light" gorm:"type:text"`
	LogoURLDark  string `json:"logo_url_dark" gorm:"type:text"`

	// Branding
	FooterText string `json:"footer_text"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// Associations
	User      User       `json:"-" gorm:"foreignKey:UserID"`
	Workspace *Workspace `json:"-" gorm:"foreignKey:WorkspaceID"`
}

func (APIDoc) TableName() string {
	return "api_docs"
}

// APIDocInput is used for creating/updating API docs
type APIDocInput struct {
	Name          string `json:"name"`
	WorkspaceID   *uint  `json:"workspace_id"`
	IsPublished   bool   `json:"is_published"`
	Summary       string `json:"summary"`
	CollectionIDs string `json:"collection_ids"` // JSON array: [1,2,3]
	Theme         string `json:"theme"`
	LogoURLLight  string `json:"logo_url_light"`
	LogoURLDark   string `json:"logo_url_dark"`
	FooterText    string `json:"footer_text"`
}
