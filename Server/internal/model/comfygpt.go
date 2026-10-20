package model

import "time"

type ComfyGPTSettings struct {
	ID         uint      `gorm:"primaryKey" json:"-"`
	Enabled    bool      `json:"enabled"`
	ConfigID   string    `gorm:"size:256" json:"config_id"`
	ConfigName string    `gorm:"size:256" json:"config_name"`
	PersonaID  string    `gorm:"size:256" json:"persona_id"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (ComfyGPTSettings) TableName() string { return "comfygpt_settings" }
