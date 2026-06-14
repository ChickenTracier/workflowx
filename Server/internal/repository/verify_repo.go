package repository

import (
	"time"

	"wf-server/internal/model"

	"gorm.io/gorm"
)

type VerifyRepo struct {
	db *gorm.DB
}

func NewVerifyRepo(db *gorm.DB) *VerifyRepo {
	return &VerifyRepo{db: db}
}

func (r *VerifyRepo) Create(vc *model.VerificationCode) error {
	return r.db.Create(vc).Error
}

func (r *VerifyRepo) FindValid(email, code, typ string) (*model.VerificationCode, error) {
	var vc model.VerificationCode
	err := r.db.Where("email = ? AND code = ? AND type = ? AND used = ? AND expires_at > ?",
		email, code, typ, false, time.Now()).
		First(&vc).Error
	if err != nil {
		return nil, err
	}
	return &vc, nil
}

func (r *VerifyRepo) FindValidByCode(code, typ string) (*model.VerificationCode, error) {
	var vc model.VerificationCode
	err := r.db.Where("code = ? AND type = ? AND used = ? AND expires_at > ?",
		code, typ, false, time.Now()).
		First(&vc).Error
	if err != nil {
		return nil, err
	}
	return &vc, nil
}

func (r *VerifyRepo) InvalidateUsed(vc *model.VerificationCode) error {
	return r.db.Model(vc).Update("used", true).Error
}

func (r *VerifyRepo) InvalidatePrevious(email, typ string) error {
	return r.db.Model(&model.VerificationCode{}).
		Where("email = ? AND type = ? AND used = ?", email, typ, false).
		Update("used", true).Error
}

func (r *VerifyRepo) MarkEmailVerified(userID uint) error {
	return r.db.Model(&model.User{}).Where("id = ?", userID).Update("email_verified", true).Error
}
