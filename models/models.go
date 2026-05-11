package models

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Username  string         `json:"username" gorm:"uniqueIndex;size:50;not null"`
	Password  string         `json:"-" gorm:"size:255;not null"`
	Role      string         `json:"role" gorm:"size:20;default:'developer'"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type Application struct {
	ID        uint           `json:"id" gorm:"primaryKey"`
	Name      string         `json:"name" gorm:"size:100;not null"`
	AppKey    string         `json:"app_key" gorm:"uniqueIndex;size:64;not null"`
	OwnerID   uint           `json:"owner_id" gorm:"not null"`
	Owner     User           `json:"owner,omitempty" gorm:"foreignKey:OwnerID"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`
}

type ConfigItem struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	ApplicationID uint           `json:"application_id" gorm:"not null"`
	Key           string         `json:"key" gorm:"size:100;not null"`
	ValueType     string         `json:"value_type" gorm:"size:20;not null"`
	Value         string         `json:"value" gorm:"type:text"`
	Status        string         `json:"status" gorm:"size:20;default:'draft'"`
	GrayRule      *string        `json:"gray_rule" gorm:"type:jsonb"`
	Description   string         `json:"description" gorm:"size:500"`
	CreatedBy     uint           `json:"created_by" gorm:"not null"`
	UpdatedBy     uint           `json:"updated_by"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type ConfigVersion struct {
	ID               uint      `json:"id" gorm:"primaryKey"`
	ApplicationID    uint      `json:"application_id" gorm:"not null"`
	Version          int       `json:"version" gorm:"not null"`
	ConfigSnapshot   string    `json:"config_snapshot" gorm:"type:jsonb;not null"`
	IsCurrent        bool      `json:"is_current" gorm:"default:false"`
	PublishedBy      uint      `json:"published_by" gorm:"not null"`
	PublishRequestID *uint     `json:"publish_request_id"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PublishRequest struct {
	ID            uint       `json:"id" gorm:"primaryKey"`
	ApplicationID uint       `json:"application_id" gorm:"not null"`
	Status        string     `json:"status" gorm:"size:20;default:'pending'"`
	Title         string     `json:"title" gorm:"size:200;not null"`
	Description   string     `json:"description" gorm:"size:1000"`
	CreatedBy     uint       `json:"created_by" gorm:"not null"`
	ApprovedBy    *uint      `json:"approved_by"`
	ApprovedAt    *time.Time `json:"approved_at"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type AuditLog struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UserID       uint      `json:"user_id" gorm:"not null"`
	Action       string    `json:"action" gorm:"size:50;not null"`
	ResourceType string    `json:"resource_type" gorm:"size:50;not null"`
	ResourceID   uint      `json:"resource_id" gorm:"not null"`
	Details      *string   `json:"details" gorm:"type:jsonb"`
	CreatedAt    time.Time `json:"created_at"`
}
