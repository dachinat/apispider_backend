package models

import (
	"time"

	"gorm.io/gorm"
)

type Request struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	CollectionID uint           `gorm:"index" json:"collection_id"`
	UserID       uint           `gorm:"not null;index" json:"user_id"`
	Name         string         `gorm:"not null" json:"name"`
	Method       string         `gorm:"not null" json:"method"`
	URL          string         `gorm:"not null" json:"url"`
	RequestType  string         `gorm:"type:varchar(20);default:'http'" json:"request_type"`
	Headers      string         `gorm:"type:jsonb" json:"headers"`
	Params       string         `gorm:"type:jsonb" json:"params"`
	AuthType     string         `gorm:"type:varchar(50)" json:"auth_type"`
	AuthData     string         `gorm:"type:jsonb" json:"auth_data"`
	BodyType     string         `gorm:"type:varchar(50)" json:"body_type"`
	BodyJson     string         `gorm:"type:text" json:"body_json"`
	BodyXml      string         `gorm:"type:text" json:"body_xml"`
	BodyText              string         `gorm:"type:text" json:"body_text"`
	BodyGraphQLQuery      string         `gorm:"type:text" json:"body_graphql_query"`
	BodyGraphQLVariables  string         `gorm:"type:text" json:"body_graphql_variables"`
	FormData              string         `gorm:"type:jsonb" json:"form_data"`
	URLEncoded   string         `gorm:"type:jsonb" json:"url_encoded"`
	Body         string         `gorm:"type:text" json:"body"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// RequestInput is used for creating/updating requests
type RequestInput struct {
	CollectionID uint   `json:"collection_id"`
	Name         string `json:"name" binding:"required"`
	Method       string `json:"method" binding:"required"`
	URL          string `json:"url" binding:"required"`
	RequestType  string `json:"request_type"`
	Headers      string `json:"headers"`
	Params       string `json:"params"`
	AuthType     string `json:"auth_type"`
	AuthData     string `json:"auth_data"`
	BodyType     string `json:"body_type"`
	BodyJson     string `json:"body_json"`
	BodyXml      string `json:"body_xml"`
	BodyText              string `json:"body_text"`
	BodyGraphQLQuery      string `json:"body_graphql_query"`
	BodyGraphQLVariables  string `json:"body_graphql_variables"`
	FormData              string `json:"form_data"`
	URLEncoded   string `json:"url_encoded"`
	Body         string `json:"body"`
}

type RequestExecution struct {
	Method      string                 `json:"method" binding:"required"`
	URL         string                 `json:"url" binding:"required"`
	Headers     map[string]string      `json:"headers"`
	Body        string                 `json:"body"`
	AuthType    string                 `json:"authType"`
	AuthData    map[string]interface{} `json:"authData"`
	FormData    []interface{}          `json:"formData"`
	WorkspaceID *uint                  `json:"workspace_id"`
}

type RequestResponse struct {
	Status     int               `json:"status"`
	StatusText string            `json:"status_text"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
	Duration   int64             `json:"duration"`
}
