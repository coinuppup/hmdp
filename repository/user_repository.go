package repository

import (
	"hmdp-go/model"

	"gorm.io/gorm"
)

// UserRepository 用户数据访问层
type UserRepository struct {
	db *gorm.DB
}

// NewUserRepository 创建用户仓库
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

// GetByID 根据ID获取用户
func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	var user model.User
	result := r.db.First(&user, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// GetByPhone 根据手机号获取用户
func (r *UserRepository) GetByPhone(phone string) (*model.User, error) {
	var user model.User
	result := r.db.Where("phone = ?", phone).First(&user)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &user, nil
}

// Create 创建用户
func (r *UserRepository) Create(user *model.User) error {
	return r.db.Create(user).Error
}

// Update 更新用户
func (r *UserRepository) Update(user *model.User) error {
	return r.db.Save(user).Error
}

// UserInfoRepository 用户详情数据访问层
type UserInfoRepository struct {
	db *gorm.DB
}

// NewUserInfoRepository 创建用户详情仓库
func NewUserInfoRepository(db *gorm.DB) *UserInfoRepository {
	return &UserInfoRepository{db: db}
}

// GetByID 根据用户ID获取详情
func (r *UserInfoRepository) GetByID(userID int64) (*model.UserInfo, error) {
	var info model.UserInfo
	result := r.db.First(&info, userID)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &info, nil
}

// Create 创建用户详情
func (r *UserInfoRepository) Create(info *model.UserInfo) error {
	return r.db.Create(info).Error
}

// Update 更新用户详情
func (r *UserInfoRepository) Update(info *model.UserInfo) error {
	return r.db.Save(info).Error
}
