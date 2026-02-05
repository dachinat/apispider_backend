package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
	"gorm.io/gorm"
)

// VariablesMap is a custom type for handling JSON variables
type VariablesMap map[string]string

// Value implements the driver.Valuer interface for database storage
func (v VariablesMap) Value() (driver.Value, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}

// Scan implements the sql.Scanner interface for database retrieval
func (v *VariablesMap) Scan(value interface{}) error {
	if value == nil {
		*v = make(map[string]string)
		return nil
	}

	var bytes []byte
	switch s := value.(type) {
	case []byte:
		bytes = s
	case string:
		bytes = []byte(s)
	default:
		return errors.New("cannot scan non-string into VariablesMap")
	}

	if len(bytes) == 0 {
		*v = make(map[string]string)
		return nil
	}

	return json.Unmarshal(bytes, v)
}

type Environment struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	UserID      uint           `json:"user_id" gorm:"not null;index"`
	WorkspaceID *uint          `json:"workspace_id" gorm:"index"`
	Name        string         `json:"name" gorm:"not null"`
	BaseURL     string         `json:"base_url"`
	Variables   VariablesMap   `json:"variables" gorm:"type:jsonb"`
	IsActive    bool           `json:"is_active" gorm:"default:false"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Associations
	User      User       `json:"-" gorm:"foreignKey:UserID"`
	Workspace *Workspace `json:"-" gorm:"foreignKey:WorkspaceID"`
}

type GlobalVariable struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	UserID    uint           `json:"user_id" gorm:"not null;index"`
	Key       string         `json:"key" gorm:"not null"`
	Value     string         `json:"value"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
	
	// Association
	User User `json:"-" gorm:"foreignKey:UserID"`
}

// TableName specifies the table name for Environment
func (Environment) TableName() string {
	return "environments"
}

// TableName specifies the table name for GlobalVariable
func (GlobalVariable) TableName() string {
	return "global_variables"
}