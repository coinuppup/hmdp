package repository

import (
	"hmdp-go/model"

	"gorm.io/gorm"
)

// BlogRepository 博客数据访问层
type BlogRepository struct {
	db *gorm.DB
}

// NewBlogRepository 创建博客仓库
func NewBlogRepository(db *gorm.DB) *BlogRepository {
	return &BlogRepository{db: db}
}

// GetByID 根据ID获取博客
func (r *BlogRepository) GetByID(id int64) (*model.Blog, error) {
	var blog model.Blog
	result := r.db.First(&blog, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &blog, nil
}

// GetHot 获取热门博客
func (r *BlogRepository) GetHot(page, size int) ([]model.Blog, error) {
	var blogs []model.Blog
	offset := (page - 1) * size
	result := r.db.Order("liked DESC").Offset(offset).Limit(size).Find(&blogs)
	return blogs, result.Error
}

// GetByUserID 获取用户的博客列表
func (r *BlogRepository) GetByUserID(userID int64, page, size int) ([]model.Blog, error) {
	var blogs []model.Blog
	offset := (page - 1) * size
	result := r.db.Where("user_id = ?", userID).Order("create_time DESC").Offset(offset).Limit(size).Find(&blogs)
	return blogs, result.Error
}

// Create 创建博客
func (r *BlogRepository) Create(blog *model.Blog) error {
	return r.db.Create(blog).Error
}

// Update 更新博客
func (r *BlogRepository) Update(blog *model.Blog) error {
	return r.db.Save(blog).Error
}

// Delete 删除博客
func (r *BlogRepository) Delete(id int64) error {
	return r.db.Delete(&model.Blog{}, id).Error
}

// FollowRepository 关注数据访问层
type FollowRepository struct {
	db *gorm.DB
}

// NewFollowRepository 创建关注仓库
func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

// IsFollowed 判断是否已关注
func (r *FollowRepository) IsFollowed(userID, followUserID int64) (bool, error) {
	var count int64
	result := r.db.Model(&model.Follow{}).Where("user_id = ? AND follow_user_id = ?", userID, followUserID).Count(&count)
	return count > 0, result.Error
}

// Follow 关注用户
func (r *FollowRepository) Follow(follow *model.Follow) error {
	return r.db.Create(follow).Error
}

// Unfollow 取消关注
func (r *FollowRepository) Unfollow(userID, followUserID int64) error {
	return r.db.Where("user_id = ? AND follow_user_id = ?", userID, followUserID).Delete(&model.Follow{}).Error
}

// GetFollowList 获取关注列表
func (r *FollowRepository) GetFollowList(userID int64) ([]model.Follow, error) {
	var follows []model.Follow
	result := r.db.Where("user_id = ?", userID).Find(&follows)
	return follows, result.Error
}

// GetFansList 获取粉丝列表
func (r *FollowRepository) GetFansList(followUserID int64) ([]model.Follow, error) {
	var follows []model.Follow
	result := r.db.Where("follow_user_id = ?", followUserID).Find(&follows)
	return follows, result.Error
}

// GetCommonFollows 获取共同关注
func (r *FollowRepository) GetCommonFollows(userID1, userID2 int64) ([]int64, error) {
	var ids []int64
	subQuery := r.db.Model(&model.Follow{}).Select("follow_user_id").Where("user_id = ?", userID2)
	result := r.db.Model(&model.Follow{}).Select("follow_user_id").
		Where("user_id = ? AND follow_user_id IN (?)", userID1, subQuery).
		Pluck("follow_user_id", &ids)
	return ids, result.Error
}
