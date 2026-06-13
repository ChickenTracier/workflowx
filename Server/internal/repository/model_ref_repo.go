package repository

import (
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ModelRefRepo struct {
	db *gorm.DB
}

func NewModelRefRepo(db *gorm.DB) *ModelRefRepo {
	return &ModelRefRepo{db: db}
}

func (r *ModelRefRepo) Create(ref *model.ModelRef) error {
	return r.db.Create(ref).Error
}

func (r *ModelRefRepo) BatchCreate(refs []model.ModelRef) error {
	if len(refs) == 0 {
		return nil
	}
	return r.db.Create(&refs).Error
}

func (r *ModelRefRepo) ListByWorkflow(workflowID uint) ([]model.ModelRef, error) {
	var refs []model.ModelRef
	err := r.db.Where("workflow_id = ?", workflowID).Find(&refs).Error
	return refs, err
}

func (r *ModelRefRepo) DeleteByWorkflow(workflowID uint) error {
	return r.db.Where("workflow_id = ?", workflowID).Delete(&model.ModelRef{}).Error
}
