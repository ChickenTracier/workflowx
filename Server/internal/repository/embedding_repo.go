package repository

import (
	"encoding/json"

	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ModelEmbeddingRepo struct{ db *gorm.DB }

func NewModelEmbeddingRepo(db *gorm.DB) *ModelEmbeddingRepo { return &ModelEmbeddingRepo{db: db} }

func (r *ModelEmbeddingRepo) Upsert(entry *model.ModelEmbedding) error {
	var existing model.ModelEmbedding
	err := r.db.Where("civitai_model_id = ?", entry.CivitaiModelID).First(&existing).Error
	if err == gorm.ErrRecordNotFound {
		return r.db.Create(entry).Error
	}
	if err != nil {
		return err
	}
	return r.db.Model(&existing).Updates(map[string]any{
		"embedding_model": entry.EmbeddingModel,
		"vector":          entry.Vector,
		"content_hash":    entry.ContentHash,
	}).Error
}

func (r *ModelEmbeddingRepo) GetMany(modelIDs []int) (map[int][]float64, error) {
	result := make(map[int][]float64, len(modelIDs))
	if len(modelIDs) == 0 {
		return result, nil
	}
	var entries []model.ModelEmbedding
	if err := r.db.Where("civitai_model_id IN ?", modelIDs).Find(&entries).Error; err != nil {
		return nil, err
	}
	for _, entry := range entries {
		var vector []float64
		if json.Unmarshal([]byte(entry.Vector), &vector) == nil && len(vector) > 0 {
			result[entry.CivitaiModelID] = vector
		}
	}
	return result, nil
}
