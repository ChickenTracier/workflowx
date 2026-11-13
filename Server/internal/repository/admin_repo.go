package repository

import (
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type ModelBlockRepo struct {
	db *gorm.DB
}

func NewModelBlockRepo(db *gorm.DB) *ModelBlockRepo {
	return &ModelBlockRepo{db: db}
}

func (r *ModelBlockRepo) Create(block *model.ModelBlock) error {
	return r.db.Create(block).Error
}

func (r *ModelBlockRepo) DeleteByModelID(modelID int) error {
	return r.db.Where("civitai_model_id = ?", modelID).Delete(&model.ModelBlock{}).Error
}

func (r *ModelBlockRepo) FindByModelID(modelID int) (*model.ModelBlock, error) {
	var block model.ModelBlock
	err := r.db.Where("civitai_model_id = ?", modelID).First(&block).Error
	if err != nil {
		return nil, err
	}
	return &block, nil
}

func (r *ModelBlockRepo) List(page, pageSize int) ([]model.ModelBlock, int64, error) {
	query := r.db.Model(&model.ModelBlock{}).Preload("BlockedByUser")
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	var blocks []model.ModelBlock
	err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&blocks).Error
	return blocks, total, err
}

func (r *ModelBlockRepo) GetAllModelIDs() ([]int, error) {
	var ids []int
	err := r.db.Model(&model.ModelBlock{}).Pluck("civitai_model_id", &ids).Error
	return ids, err
}

func (r *ModelBlockRepo) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.ModelBlock{}).Count(&count).Error
	return count, err
}

type ModelSummaryRepo struct {
	db *gorm.DB
}

func NewModelSummaryRepo(db *gorm.DB) *ModelSummaryRepo {
	return &ModelSummaryRepo{db: db}
}

func (r *ModelSummaryRepo) Create(summary *model.ModelSummary) error {
	return r.db.Create(summary).Error
}

func (r *ModelSummaryRepo) Upsert(summary *model.ModelSummary) error {
	var existing model.ModelSummary
	err := r.db.Where("civitai_model_id = ?", summary.CivitaiModelID).First(&existing).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return r.db.Create(summary).Error
		}
		return err
	}
	if err := r.db.Model(&existing).Updates(map[string]interface{}{
		"summary_text":    summary.SummaryText,
		"summary_text_en": summary.SummaryTextEn,
		"persona_id":      summary.PersonaID,
		"status":          summary.Status,
		"summarized_by":   summary.SummarizedBy,
		"summarized_at":   gorm.Expr("CURRENT_TIMESTAMP"),
	}).Error; err != nil {
		return err
	}
	summary.ID = existing.ID
	return nil
}

func (r *ModelSummaryRepo) UpdateStatus(id uint, status, zh, en string) error {
	updates := map[string]interface{}{"status": status}
	if zh != "" {
		updates["summary_text"] = zh
	}
	if en != "" {
		updates["summary_text_en"] = en
	}
	return r.db.Model(&model.ModelSummary{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ModelSummaryRepo) FindByModelID(modelID int) (*model.ModelSummary, error) {
	var summary model.ModelSummary
	err := r.db.Preload("SummarizedByUser").Where("civitai_model_id = ? AND is_hidden = ?", modelID, false).First(&summary).Error
	if err != nil {
		return nil, err
	}
	return &summary, nil
}

func (r *ModelSummaryRepo) FindAnyByModelID(modelID int) (*model.ModelSummary, error) {
	var summary model.ModelSummary
	err := r.db.Where("civitai_model_id = ?", modelID).First(&summary).Error
	return &summary, err
}

func (r *ModelSummaryRepo) FindByModelIDs(modelIDs []int) (map[int]*model.ModelSummary, error) {
	result := make(map[int]*model.ModelSummary, len(modelIDs))
	if len(modelIDs) == 0 {
		return result, nil
	}
	var summaries []model.ModelSummary
	if err := r.db.Where("civitai_model_id IN ? AND is_hidden = ?", modelIDs, false).Find(&summaries).Error; err != nil {
		return nil, err
	}
	for index := range summaries {
		result[summaries[index].CivitaiModelID] = &summaries[index]
	}
	return result, nil
}

func (r *ModelSummaryRepo) List(page, pageSize int, includeHidden bool) ([]model.ModelSummary, int64, error) {
	query := r.db.Model(&model.ModelSummary{}).Preload("SummarizedByUser")
	if !includeHidden {
		query = query.Where("is_hidden = ?", false)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	var summaries []model.ModelSummary
	err := query.Order("id DESC").Offset(offset).Limit(pageSize).Find(&summaries).Error
	return summaries, total, err
}

func (r *ModelSummaryRepo) Hide(id uint, hidden bool) error {
	updates := map[string]interface{}{
		"is_hidden": hidden,
	}
	if hidden {
		updates["hidden_at"] = gorm.Expr("CURRENT_TIMESTAMP")
	} else {
		updates["hidden_at"] = nil
	}
	return r.db.Model(&model.ModelSummary{}).Where("id = ?", id).Updates(updates).Error
}

func (r *ModelSummaryRepo) DeleteByID(id uint) error {
	return r.db.Unscoped().Delete(&model.ModelSummary{}, id).Error
}

func (r *ModelSummaryRepo) Count() (int64, error) {
	var count int64
	err := r.db.Model(&model.ModelSummary{}).Count(&count).Error
	return count, err
}
