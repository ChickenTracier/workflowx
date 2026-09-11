package repository

import (
	"wf-server/internal/model"

	"gorm.io/gorm"
)

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(user *model.User) error {
	return r.db.Create(user).Error
}

func (r *UserRepo) FindByID(id uint) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) FindByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *UserRepo) Update(user *model.User) error {
	return r.db.Save(user).Error
}

type UserListParams struct {
	Page     int
	PageSize int
	Search   string
	Banned   *bool
}

func (r *UserRepo) List(params UserListParams) ([]model.User, int64, error) {
	query := r.db.Model(&model.User{})

	if params.Search != "" {
		search := "%" + params.Search + "%"
		query = query.Where("username LIKE ? OR email LIKE ?", search, search)
	}
	if params.Banned != nil {
		query = query.Where("is_banned = ?", *params.Banned)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (params.Page - 1) * params.PageSize
	var users []model.User
	err := query.Order("id DESC").Offset(offset).Limit(params.PageSize).Find(&users).Error
	return users, total, err
}

func (r *UserRepo) Delete(id uint) error {
	return r.db.Unscoped().Delete(&model.User{}, id).Error
}

func (r *UserRepo) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Count(&count).Error
	return count, err
}
