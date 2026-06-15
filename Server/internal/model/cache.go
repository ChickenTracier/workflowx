package model

import "time"

type CivitaiCache struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	CacheKey  string    `gorm:"uniqueIndex;size:64;not null" json:"cache_key"`
	Response  string    `gorm:"type:text;not null" json:"response"`
	HitCount  int       `gorm:"default:1" json:"hit_count"`
	ExpiresAt time.Time `gorm:"index;not null" json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (CivitaiCache) TableName() string {
	return "civitai_cache"
}
