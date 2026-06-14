package model

import "time"

type VerificationCode struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Email     string    `gorm:"size:128;not null;index:idx_email_type" json:"email"`
	Code      string    `gorm:"size:6;not null" json:"-"`
	Type      string    `gorm:"size:32;default:register;index:idx_email_type" json:"type"`
	ExpiresAt time.Time `gorm:"not null" json:"expires_at"`
	Used      bool      `gorm:"default:false" json:"used"`
	CreatedAt time.Time `json:"created_at"`
}

func (VerificationCode) TableName() string {
	return "verification_codes"
}
