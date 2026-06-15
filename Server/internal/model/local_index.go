package model

import "time"

type CivitaiLocalIndex struct {
	ID            uint      `gorm:"primaryKey" json:"id"`
	ModelID       int       `gorm:"uniqueIndex;not null" json:"model_id"`
	Name          string    `gorm:"index;size:512;not null" json:"name"`
	Description   string    `gorm:"type:text" json:"description"`
	Type          string    `gorm:"index;size:64" json:"type"`
	ImageURL      string    `gorm:"type:text" json:"image_url"`
	FileCount     int       `json:"file_count"`
	VersionID     int       `json:"version_id"`
	DownloadCount int       `gorm:"default:0" json:"download_count"`
	IndexedAt     time.Time `json:"indexed_at"`
}

func (CivitaiLocalIndex) TableName() string {
	return "civitai_local_index"
}
