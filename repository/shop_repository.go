package repository

import (
	"hmdp-go/model"

	"gorm.io/gorm"
)

// ShopRepository 商铺数据访问层
type ShopRepository struct {
	db *gorm.DB
}

// NewShopRepository 创建商铺仓库
func NewShopRepository(db *gorm.DB) *ShopRepository {
	return &ShopRepository{db: db}
}

// GetByID 根据ID获取商铺
func (r *ShopRepository) GetByID(id int64) (*model.Shop, error) {
	var shop model.Shop
	result := r.db.First(&shop, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, result.Error
	}
	return &shop, nil
}

// GetByTypeID 根据类型ID获取商铺列表
func (r *ShopRepository) GetByTypeID(typeID int64, page, size int) ([]model.Shop, error) {
	var shops []model.Shop
	offset := (page - 1) * size
	result := r.db.Where("type_id = ?", typeID).Offset(offset).Limit(size).Find(&shops)
	return shops, result.Error
}

// GetAll 获取所有商铺
func (r *ShopRepository) GetAll() ([]model.Shop, error) {
	var shops []model.Shop
	result := r.db.Find(&shops)
	return shops, result.Error
}

// Update 更新商铺
func (r *ShopRepository) Update(shop *model.Shop) error {
	return r.db.Save(shop).Error
}

// ShopTypeRepository 商铺类型数据访问层
type ShopTypeRepository struct {
	db *gorm.DB
}

// NewShopTypeRepository 创建商铺类型仓库
func NewShopTypeRepository(db *gorm.DB) *ShopTypeRepository {
	return &ShopTypeRepository{db: db}
}

// GetAll 获取所有类型
func (r *ShopTypeRepository) GetAll() ([]model.ShopType, error) {
	var types []model.ShopType
	result := r.db.Order("sort").Find(&types)
	return types, result.Error
}
