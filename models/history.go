package models

import (
	"time"

	"gorm.io/gorm"
)

// History represents a request history entry
type History struct {
	ID              uint           `gorm:"primaryKey" json:"id"`
	UserID          uint           `gorm:"not null;index:idx_history_user_created" json:"user_id"`
	WorkspaceID     *uint          `gorm:"index" json:"workspace_id"`
	RequestType     string         `gorm:"type:varchar(50);default:'http'" json:"request_type"`
	Method          string         `gorm:"type:varchar(50);not null" json:"method"`
	URL             string         `gorm:"type:text;not null;index:idx_history_url" json:"url"`
	Headers         string         `gorm:"type:text" json:"headers"`
	Params          string         `gorm:"type:text" json:"params"`
	AuthType        string         `gorm:"type:varchar(50)" json:"auth_type"`
	AuthData        string         `gorm:"type:text" json:"auth_data"`
	BodyType        string         `gorm:"type:varchar(50)" json:"body_type"`
	BodyMeta        string         `gorm:"type:text" json:"body_meta"`
	Body            string         `gorm:"type:text" json:"body"`
	Status          int            `gorm:"index:idx_history_user_status" json:"status"`
	StatusText      string         `gorm:"type:varchar(50)" json:"status_text"`
	ResponseHeaders string         `gorm:"type:text" json:"response_headers"`
	ResponseCookies string         `gorm:"type:text" json:"response_cookies"`
	ResponseBody    string         `gorm:"type:text" json:"response_body"`
	ResponseTime    int            `json:"response_time"` // milliseconds
	ResponseSize    int            `json:"response_size"` // bytes
	Error           string         `gorm:"type:text" json:"error"`
	CreatedAt       time.Time      `gorm:"index:idx_history_user_created" json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	DeletedAt       gorm.DeletedAt `gorm:"index" json:"-"`
}

// HistoryInput is used for creating history entries
type HistoryInput struct {
	WorkspaceID     *uint  `json:"workspace_id"`
	RequestType     string `json:"request_type"`
	Method          string `json:"method" binding:"required"`
	URL             string `json:"url" binding:"required"`
	Headers         string `json:"headers"`
	Params          string `json:"params"`
	AuthType        string `json:"auth_type"`
	AuthData        string `json:"auth_data"`
	BodyType        string `json:"body_type"`
	BodyMeta        string `json:"body_meta"`
	Body            string `json:"body"`
	Status          int    `json:"status"`
	StatusText      string `json:"status_text"`
	ResponseHeaders string `json:"response_headers"`
	ResponseCookies string `json:"response_cookies"`
	ResponseBody    string `json:"response_body"`
	ResponseTime    int    `json:"response_time"`
	ResponseSize    int    `json:"response_size"`
	Error           string `json:"error"`
}

// BeforeCreate hook to truncate response body if too large (max 100KB)
func (h *History) BeforeCreate(tx *gorm.DB) error {
	const maxResponseBodySize = 100 * 1024 // 100KB
	if len(h.ResponseBody) > maxResponseBodySize {
		h.ResponseBody = h.ResponseBody[:maxResponseBodySize] + "\n... (truncated)"
	}
	return nil
}
