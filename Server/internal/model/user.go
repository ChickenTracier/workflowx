package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID               uint           `gorm:"primaryKey" json:"id"`
	Username         string         `gorm:"uniqueIndex;size:64;not null" json:"username"`
	Email            string         `gorm:"uniqueIndex;size:128;not null" json:"email"`
	PasswordHash     string         `gorm:"size:256;not null" json:"-"`
	EmailVerified    bool           `gorm:"default:false" json:"email_verified"`
	AvatarURL        string         `gorm:"type:text" json:"avatar_url,omitempty"`
	Bio              string         `gorm:"type:text" json:"bio,omitempty"`
	Role             string         `gorm:"size:16;default:user" json:"role"`
	IsBanned         bool           `gorm:"default:false" json:"is_banned"`
	BannedAt         *time.Time     `json:"banned_at,omitempty"`
	BannedReason     string         `gorm:"type:text" json:"banned_reason,omitempty"`
	PrivateFavorites  bool           `gorm:"default:false" json:"private_favorites"`
	PreferredLanguage string         `gorm:"size:8;default:en" json:"preferred_language"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
