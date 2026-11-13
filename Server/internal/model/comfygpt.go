package model

import "time"

type ComfyGPTSettings struct {
	ID        uint      `gorm:"primaryKey" json:"-"`
	Enabled   bool      `json:"enabled"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ComfyGPTSettings) TableName() string { return "comfygpt_settings" }
