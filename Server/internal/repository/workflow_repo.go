package repository

import (
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type WorkflowRepo struct {
	db *gorm.DB
}

func NewWorkflowRepo(db *gorm.DB) *WorkflowRepo {
	return &WorkflowRepo{db: db}
}

func (r *WorkflowRepo) Create(w *model.Workflow) error {
	return r.db.Create(w).Error
}

func (r *WorkflowRepo) FindByID(id uint) (*model.Workflow, error) {
	var w model.Workflow
	err := r.db.Preload("User").First(&w, id).Error
	if err != nil {
		return nil, err
	}
	return &w, nil
}

func (r *WorkflowRepo) Update(w *model.Workflow) error {
	return r.db.Save(w).Error
}

func (r *WorkflowRepo) Delete(id uint) error {
	return r.db.Delete(&model.Workflow{}, id).Error
}

type WorkflowListParams struct {
	Page      int
	PageSize  int
	Category  string
	Search    string
	UserID    uint
	Sort      string
	IsPublic  *bool
}

func (r *WorkflowRepo) List(params WorkflowListParams) ([]model.Workflow, int64, error) {
	query := r.db.Model(&model.Workflow{}).Preload("User")

	if params.IsPublic != nil {
		query = query.Where("is_public = ?", *params.IsPublic)
	}
	if params.UserID > 0 {
		query = query.Where("user_id = ?", params.UserID)
	}
	if params.Category != "" {
		query = query.Where("category = ?", params.Category)
	}
	if params.Search != "" {
		search := "%" + params.Search + "%"
		query = query.Where("title ILIKE ? OR description ILIKE ?", search, search)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "created_at DESC"
	switch params.Sort {
	case "popular":
		order = "view_count DESC"
	case "liked":
		order = "like_count DESC"
	case "newest":
		order = "created_at DESC"
	}

	offset := (params.Page - 1) * params.PageSize
	var workflows []model.Workflow
	err := query.Order(order).Offset(offset).Limit(params.PageSize).Find(&workflows).Error
	return workflows, total, err
}
