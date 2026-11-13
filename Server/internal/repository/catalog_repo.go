package repository

import (
	"strings"
	"time"

	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ModelCatalogRepo struct{ db *gorm.DB }

func NewModelCatalogRepo(db *gorm.DB) *ModelCatalogRepo { return &ModelCatalogRepo{db: db} }

func (r *ModelCatalogRepo) Upsert(entry *model.ModelCatalog) error {
	var existing model.ModelCatalog
	err := r.db.Where("civitai_model_id = ?", entry.CivitaiModelID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(entry).Error
	}
	if err != nil {
		return err
	}
	entry.ID = existing.ID
	return r.db.Model(&existing).Updates(map[string]any{
		"civitai_version_id": entry.CivitaiVersionID,
		"civitai_file_id":    entry.CivitaiFileID,
		"name":               entry.Name,
		"type":               entry.Type,
		"description":        entry.Description,
		"base_model":         entry.BaseModel,
		"tags":               entry.Tags,
		"trigger_words":      entry.TriggerWords,
		"download_count":     entry.DownloadCount,
		"thumbs_up":          entry.ThumbsUp,
		"thumbs_down":        entry.ThumbsDown,
		"comment_count":      entry.CommentCount,
		"nsfw":               entry.NSFW,
		"file_name":          entry.FileName,
		"download_url":       entry.DownloadURL,
	}).Error
}

func (r *ModelCatalogRepo) SaveSummary(modelID int, summary, status string) error {
	return r.db.Model(&model.ModelCatalog{}).Where("civitai_model_id = ?", modelID).Updates(map[string]any{
		"summary_zh":         summary,
		"summary_status":     status,
		"summary_updated_at": time.Now(),
	}).Error
}

func (r *ModelCatalogRepo) Get(modelID int) (*model.ModelCatalog, error) {
	var entry model.ModelCatalog
	err := r.db.Where("civitai_model_id = ?", modelID).First(&entry).Error
	return &entry, err
}

func (r *ModelCatalogRepo) Search(query, modelType, baseModel string, limit int) ([]model.ModelCatalog, error) {
	if limit <= 0 {
		limit = 20
	}
	var entries []model.ModelCatalog
	tx := r.db.Model(&model.ModelCatalog{})
	if query != "" {
		term := "%" + strings.TrimSpace(query) + "%"
		tx = tx.Where("(name LIKE ? OR description LIKE ? OR tags LIKE ? OR trigger_words LIKE ?)", term, term, term, term)
	}
	if modelType != "" {
		tx = tx.Where("type = ?", modelType)
	}
	if baseModel != "" {
		tx = tx.Where("base_model = ?", baseModel)
	}
	err := tx.Order("download_count DESC").Limit(limit).Find(&entries).Error
	return entries, err
}
