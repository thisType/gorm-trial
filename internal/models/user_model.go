package models

import (
	"time"
	"uuid"
)

type User struct {
	ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"  json:"id"`
	Username  string    `gorm:"unique;not null"  json:"username"`
	Email     string    `gorm:"unique;not null" json:"email"`
	Password  string    `gorm:"not null" json:"-" `
	CreatedAt time.Time `gorm:"autoCreateTime"  json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
