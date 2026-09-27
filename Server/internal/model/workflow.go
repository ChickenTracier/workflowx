package model

import (
	"time"

	"gorm.io/gorm"
)

type Workflow struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	UserID       uint           `gorm:"index;not null" json:"user_id"`
	User         *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Title        string         `gorm:"size:256;not null" json:"title"`
	Description  string         `gorm:"type:text" json:"description,omitempty"`
	WorkflowJSON string         `gorm:"type:text" json:"workflow_json,omitempty"`
	CoverURL     string         `gorm:"type:text" json:"cover_url,omitempty"`
	Category     string         `gorm:"size:64" json:"category,omitempty"`
	Tags         string         `gorm:"type:text" json:"tags,omitempty"`
	IsPublic     bool           `gorm:"default:true" json:"is_public"`
	IsHidden     bool           `gorm:"default:false" json:"is_hidden"`
	HiddenAt     *time.Time     `json:"hidden_at,omitempty"`
	HiddenBy     *uint          `json:"hidden_by,omitempty"`
	HiddenByUser *User          `gorm:"foreignKey:HiddenBy" json:"hidden_by_user,omitempty"`
	HiddenReason string         `gorm:"type:text" json:"hidden_reason,omitempty"`
	ViewCount    int64          `gorm:"default:0" json:"view_count"`
	LikeCount    int64          `gorm:"default:0" json:"like_count"`
	StarCount    int64          `gorm:"default:0" json:"star_count"`
	CommentCount int64          `gorm:"default:0" json:"comment_count"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Workflow) TableName() string {
	return "workflows"
}

type ModelRef struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	WorkflowID        uint      `gorm:"index;not null" json:"workflow_id"`
	CivitaiModelID    int64     `json:"civitai_model_id"`
	CivitaiVersionID  int64     `json:"civitai_version_id"`
	CivitaiFileID     int64     `json:"civitai_file_id"`
	FileName          string    `gorm:"size:512" json:"file_name"`
	WorkflowModelPath string    `gorm:"size:1024" json:"workflow_model_path"`
	FolderKey         string    `gorm:"size:64" json:"folder_key"`
	SHA256            string    `gorm:"size:64" json:"sha256"`
	ExpectedSizeBytes int64     `json:"expected_size_bytes"`
	ModelName         string    `gorm:"size:256" json:"model_name"`
	ModelType         string    `gorm:"size:64" json:"model_type"`
	DownloadURL       string    `gorm:"type:text" json:"download_url"`
	PreviewURL        string    `gorm:"type:text" json:"preview_url"`
	NodeID            string    `gorm:"size:64" json:"node_id"`
	CreatedAt         time.Time `json:"created_at"`
}

func (ModelRef) TableName() string {
	return "model_refs"
}

type Comment struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	WorkflowID uint           `gorm:"index;not null" json:"workflow_id"`
	UserID     uint           `gorm:"index;not null" json:"user_id"`
	User       *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Content    string         `gorm:"type:text;not null" json:"content"`
	ParentID   *uint          `gorm:"index" json:"parent_id,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Comment) TableName() string {
	return "comments"
}

type Like struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"uniqueIndex:idx_user_workflow;not null" json:"user_id"`
	WorkflowID uint      `gorm:"uniqueIndex:idx_user_workflow;not null" json:"workflow_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Like) TableName() string {
	return "likes"
}

type Star struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	UserID     uint      `gorm:"uniqueIndex:idx_star_user_workflow;not null" json:"user_id"`
	WorkflowID uint      `gorm:"uniqueIndex:idx_star_user_workflow;not null" json:"workflow_id"`
	CreatedAt  time.Time `json:"created_at"`
}

func (Star) TableName() string {
	return "stars"
}

type CivitaiFavorite struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	UserID         uint      `gorm:"uniqueIndex:idx_fav_user_model;not null" json:"user_id"`
	CivitaiModelID int       `gorm:"uniqueIndex:idx_fav_user_model;not null" json:"civitai_model_id"`
	CreatedAt      time.Time `json:"created_at"`
}

func (CivitaiFavorite) TableName() string {
	return "civitai_favorites"
}

type ModelBlock struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	CivitaiModelID int       `gorm:"uniqueIndex;not null" json:"civitai_model_id"`
	ModelName      string    `gorm:"size:256" json:"model_name,omitempty"`
	ModelType      string    `gorm:"size:64" json:"model_type,omitempty"`
	BlockedBy      uint      `gorm:"index;not null" json:"blocked_by"`
	BlockedByUser  *User     `gorm:"foreignKey:BlockedBy" json:"blocked_by_user,omitempty"`
	Reason         string    `gorm:"type:text" json:"reason,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
}

func (ModelBlock) TableName() string {
	return "model_blocks"
}

type ModelSummary struct {
	ID               uint       `gorm:"primaryKey" json:"id"`
	CivitaiModelID   int        `gorm:"uniqueIndex;not null" json:"civitai_model_id"`
	SummaryText      string     `gorm:"type:text;not null" json:"summary_text"`
	SummaryTextEn    string     `gorm:"type:text" json:"summary_text_en,omitempty"`
	PersonaID        string     `gorm:"size:64" json:"persona_id,omitempty"`
	IsHidden         bool       `gorm:"default:false" json:"is_hidden"`
	HiddenAt         *time.Time `json:"hidden_at,omitempty"`
	Status           string     `gorm:"size:32;default:pending" json:"status"`
	SummarizedBy     uint       `gorm:"index;not null" json:"summarized_by"`
	SummarizedByUser *User      `gorm:"foreignKey:SummarizedBy" json:"summarized_by_user,omitempty"`
	SummarizedAt     time.Time  `json:"summarized_at"`
}

func (ModelSummary) TableName() string {
	return "model_summaries"
}
