package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// BaseModel provides common fields for all domain entities.
// DATABASE.md: id INTEGER PRIMARY KEY, uuid TEXT UNIQUE, created_at, updated_at
type BaseModel struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UUID      string    `gorm:"type:text;uniqueIndex;not null" json:"uuid"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// BeforeCreate will automatically generate a UUID if it hasn't been set.
func (base *BaseModel) BeforeCreate(tx *gorm.DB) (err error) {
	if base.UUID == "" {
		base.UUID = uuid.New().String()
	}
	return
}
