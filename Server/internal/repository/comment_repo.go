package repository

import (
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type CommentRepo struct {
	db *gorm.DB
}

func NewCommentRepo(db *gorm.DB) *CommentRepo {
	return &CommentRepo{db: db}
}

func (r *CommentRepo) Create(c *model.Comment) error {
	return r.db.Create(c).Error
}

func (r *CommentRepo) FindByID(id uint) (*model.Comment, error) {
	var c model.Comment
	err := r.db.Preload("User").First(&c, id).Error
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CommentRepo) ListByWorkflow(workflowID uint, page, pageSize int) ([]model.Comment, int64, error) {
	var comments []model.Comment
	var total int64

	query := r.db.Model(&model.Comment{}).Where("workflow_id = ? AND parent_id IS NULL", workflowID)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Preload("User").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&comments).Error

	return comments, total, err
}

func (r *CommentRepo) Delete(id uint) (int64, error) {
	result := r.db.Delete(&model.Comment{}, id)
	return result.RowsAffected, result.Error
}

type LikeRepo struct {
	db *gorm.DB
}

func NewLikeRepo(db *gorm.DB) *LikeRepo {
	return &LikeRepo{db: db}
}

func (r *LikeRepo) Create(like *model.Like) error {
	return r.db.Create(like).Error
}

func (r *LikeRepo) Delete(userID, workflowID uint) error {
	return r.db.Where("user_id = ? AND workflow_id = ?", userID, workflowID).Delete(&model.Like{}).Error
}

func (r *LikeRepo) Exists(userID, workflowID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Like{}).Where("user_id = ? AND workflow_id = ?", userID, workflowID).Count(&count).Error
	return count > 0, err
}

type StarRepo struct {
	db *gorm.DB
}

func NewStarRepo(db *gorm.DB) *StarRepo {
	return &StarRepo{db: db}
}

func (r *StarRepo) Create(star *model.Star) error {
	return r.db.Create(star).Error
}

func (r *StarRepo) Delete(userID, workflowID uint) error {
	return r.db.Where("user_id = ? AND workflow_id = ?", userID, workflowID).Delete(&model.Star{}).Error
}

func (r *StarRepo) Exists(userID, workflowID uint) (bool, error) {
	var count int64
	err := r.db.Model(&model.Star{}).Where("user_id = ? AND workflow_id = ?", userID, workflowID).Count(&count).Error
	return count > 0, err
}

func (r *StarRepo) ListByUser(userID uint, page, pageSize int) ([]model.Workflow, int64, error) {
	var total int64
	err := r.db.Table("stars").
		Joins("JOIN workflows ON workflows.id = stars.workflow_id AND workflows.deleted_at IS NULL").
		Where("stars.user_id = ?", userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	var workflows []model.Workflow
	offset := (page - 1) * pageSize
	err = r.db.Table("workflows").
		Joins("JOIN stars ON stars.workflow_id = workflows.id AND stars.user_id = ?", userID).
		Where("workflows.deleted_at IS NULL").
		Preload("User").
		Order("stars.created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&workflows).Error

	return workflows, total, err
}

type CivitaiFavoriteRepo struct {
	db *gorm.DB
}

func NewCivitaiFavoriteRepo(db *gorm.DB) *CivitaiFavoriteRepo {
	return &CivitaiFavoriteRepo{db: db}
}

func (r *CivitaiFavoriteRepo) Create(fav *model.CivitaiFavorite) error {
	return r.db.Create(fav).Error
}

func (r *CivitaiFavoriteRepo) Delete(userID uint, civitaiModelID int) error {
	return r.db.Where("user_id = ? AND civitai_model_id = ?", userID, civitaiModelID).Delete(&model.CivitaiFavorite{}).Error
}

func (r *CivitaiFavoriteRepo) Exists(userID uint, civitaiModelID int) (bool, error) {
	var count int64
	err := r.db.Model(&model.CivitaiFavorite{}).Where("user_id = ? AND civitai_model_id = ?", userID, civitaiModelID).Count(&count).Error
	return count > 0, err
}

func (r *CivitaiFavoriteRepo) ListByUser(userID uint) ([]model.CivitaiFavorite, error) {
	var favs []model.CivitaiFavorite
	err := r.db.Where("user_id = ?", userID).Order("created_at DESC").Find(&favs).Error
	return favs, err
}
