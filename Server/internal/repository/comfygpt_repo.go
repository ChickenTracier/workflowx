package repository

import (
	"errors"
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ComfyGPTRepo struct{ db *gorm.DB }

func NewComfyGPTRepo(db *gorm.DB) *ComfyGPTRepo { return &ComfyGPTRepo{db: db} }

func (r *ComfyGPTRepo) Get() (*model.ComfyGPTSettings, error) {
	settings := &model.ComfyGPTSettings{ID: 1}
	err := r.db.First(settings, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return settings, nil
	}
	return settings, err
}

func (r *ComfyGPTRepo) Save(settings *model.ComfyGPTSettings) error {
	settings.ID = 1
	return r.db.Save(settings).Error
}
