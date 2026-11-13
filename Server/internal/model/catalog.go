package model

import "time"

type ModelCatalog struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	CivitaiModelID   int       `gorm:"uniqueIndex;not null" json:"civitai_model_id"`
	CivitaiVersionID int64     `json:"civitai_version_id"`
	CivitaiFileID    int64     `json:"civitai_file_id"`
	Name             string    `gorm:"index;size:512;not null" json:"name"`
	Type             string    `gorm:"index;size:64" json:"type"`
	Description      string    `gorm:"type:text" json:"description"`
	BaseModel        string    `gorm:"index;size:64" json:"base_model"`
	Tags             string    `gorm:"type:text" json:"tags"`
	TriggerWords     string    `gorm:"type:text" json:"trigger_words"`
	DownloadCount    int       `gorm:"default:0" json:"download_count"`
	ThumbsUp         int       `gorm:"default:0" json:"thumbs_up"`
	ThumbsDown       int       `gorm:"default:0" json:"thumbs_down"`
	CommentCount     int       `gorm:"default:0" json:"comment_count"`
	NSFW             bool      `gorm:"default:false" json:"nsfw"`
	FileName         string    `gorm:"index;size:512" json:"file_name"`
	DownloadURL      string    `gorm:"type:text" json:"download_url"`
	SummaryZh        string    `gorm:"type:longtext" json:"summary_zh,omitempty"`
	SummaryEn        string    `gorm:"type:longtext" json:"summary_en,omitempty"`
	SummaryStatus    string    `gorm:"size:32" json:"summary_status,omitempty"`
	SummaryUpdatedAt time.Time `json:"summary_updated_at,omitempty"`
	UpdatedAt        time.Time `json:"updated_at"`
	CreatedAt        time.Time `json:"created_at"`
}

func (ModelCatalog) TableName() string { return "model_catalog" }

type ModelEmbedding struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	CivitaiModelID int       `gorm:"uniqueIndex;not null" json:"civitai_model_id"`
	EmbeddingModel string    `gorm:"size:128" json:"embedding_model"`
	Vector         string    `gorm:"type:longtext" json:"-"`
	ContentHash    string    `gorm:"size:64" json:"content_hash"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (ModelEmbedding) TableName() string { return "model_embeddings" }
