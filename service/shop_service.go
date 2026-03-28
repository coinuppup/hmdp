package service

import (
	"context"
	"encoding/json"
	"fmt"
	"hmdp-go/model"
	"hmdp-go/repository"
	"hmdp-go/utils"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// ShopService 商铺服务
type ShopService struct {
	shopRepo     *repository.ShopRepository
	shopTypeRepo *repository.ShopTypeRepository
	rdb          *redis.Client
}

// NewShopService 创建商铺服务
func NewShopService(shopRepo *repository.ShopRepository, shopTypeRepo *repository.ShopTypeRepository, rdb *redis.Client) *ShopService {
	return &ShopService{
		shopRepo:     shopRepo,
		shopTypeRepo: shopTypeRepo,
		rdb:          rdb,
	}
}

// ShopTypeService 商铺类型服务
type ShopTypeService struct {
	shopTypeRepo *repository.ShopTypeRepository
	rdb          *redis.Client
}

// NewShopTypeService 创建商铺类型服务
func NewShopTypeService(shopTypeRepo *repository.ShopTypeRepository, rdb *redis.Client) *ShopTypeService {
	return &ShopTypeService{
		shopTypeRepo: shopTypeRepo,
		rdb:          rdb,
	}
}

// GetShopByID 根据ID获取商铺
func (s *ShopService) GetShopByID(id int64) (*model.Shop, error) {
	// 从缓存中查询
	ctx := context.Background()
	key := utils.CacheShopKey + strconv.FormatInt(id, 10)

	// 尝试从缓存获取
	val, err := s.rdb.Get(ctx, key).Result()
	if err == nil {
		// 缓存命中
		var shop model.Shop
		if err := json.Unmarshal([]byte(val), &shop); err == nil {
			return &shop, nil
		}
	}

	// 缓存未命中，从数据库查询
	shop, err := s.shopRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if shop == nil {
		// 数据库中不存在，设置空值缓存
		s.rdb.Set(ctx, key, "", utils.CacheNullTTL*time.Second)
		return nil, nil
	}

	// 写入缓存
	shopJson, err := json.Marshal(shop)
	if err == nil {
		s.rdb.Set(ctx, key, shopJson, utils.CacheShopTTL*time.Minute)
	}

	return shop, nil
}

// UpdateShop 更新商铺
func (s *ShopService) UpdateShop(shop *model.Shop) error {
	if shop.ID == 0 {
		return fmt.Errorf("id不能为空")
	}

	// 更新数据库
	err := s.shopRepo.Update(shop)
	if err != nil {
		return err
	}

	// 删除缓存
	ctx := context.Background()
	key := utils.CacheShopKey + strconv.FormatInt(shop.ID, 10)
	s.rdb.Del(ctx, key)

	return nil
}

// QueryShopByType 根据类型查询商铺
func (s *ShopService) QueryShopByType(typeID int64, current int, x, y float64) ([]model.Shop, error) {
	// 判断是否需要坐标查询
	if x == 0 || y == 0 {
		// 不需要坐标查询，直接分页查询
		return s.shopRepo.GetByTypeID(typeID, current, 50) // 50是默认每页大小
	}

	// 计算分页参数
	from := (current - 1) * 50
	end := current * 50

	// 搜索附近的商铺
	// TODO: 实现地理位置搜索
	// 暂时返回空列表
	results := []string{}

	if len(results) == 0 {
		return []model.Shop{}, nil
	}

	// 解析结果
	var ids []int64

	for _, shopID := range results {
		id, err := strconv.ParseInt(shopID, 10, 64)
		if err == nil {
			ids = append(ids, id)
		}
	}

	if len(ids) < from {
		// 没有下一页
		return []model.Shop{}, nil
	}

	// 截取需要的部分
	if len(ids) > end {
		ids = ids[from:end]
	} else if len(ids) > from {
		ids = ids[from:]
	} else {
		return []model.Shop{}, nil
	}

	// TODO: 根据ID查询商铺，需要在repository中添加批量查询方法
	// 这里暂时返回空列表，后续需要实现
	return []model.Shop{}, nil
}

// GetShopTypes 获取所有商铺类型
func (s *ShopTypeService) GetShopTypes() ([]model.ShopType, error) {
	ctx := context.Background()
	key := utils.CacheTypeKey

	// 从Redis中查询
	typeListSize, err := s.rdb.LLen(ctx, key).Result()
	if err == nil && typeListSize > 0 {
		// Redis存在数据
		typeJsonList, err := s.rdb.LRange(ctx, key, 0, typeListSize-1).Result()
		if err == nil {
			var typeList []model.ShopType
			for _, typeJson := range typeJsonList {
				var shopType model.ShopType
				if err := json.Unmarshal([]byte(typeJson), &shopType); err == nil {
					typeList = append(typeList, shopType)
				}
			}
			return typeList, nil
		}
	}

	// Redis不存在数据，查询数据库
	typeList, err := s.shopTypeRepo.GetAll()
	if err != nil {
		return nil, err
	}

	if len(typeList) == 0 {
		return []model.ShopType{}, nil
	}

	// 写入Redis
	var typeJsonList []string
	for _, shopType := range typeList {
		typeJson, err := json.Marshal(shopType)
		if err == nil {
			typeJsonList = append(typeJsonList, string(typeJson))
		}
	}

	if len(typeJsonList) > 0 {
		s.rdb.RPush(ctx, key, typeJsonList)
	}

	return typeList, nil
}
