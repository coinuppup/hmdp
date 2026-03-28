package service

import (
	"context"
	"hmdp-go/model"
	"hmdp-go/repository"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// FollowService 关注服务
type FollowService struct {
	followRepo *repository.FollowRepository
	userRepo   *repository.UserRepository
	rdb        *redis.Client
}

// NewFollowService 创建关注服务
func NewFollowService(followRepo *repository.FollowRepository, userRepo *repository.UserRepository, rdb *redis.Client) *FollowService {
	return &FollowService{
		followRepo: followRepo,
		userRepo:   userRepo,
		rdb:        rdb,
	}
}

// Follow 关注/取消关注
func (s *FollowService) Follow(userID, followUserID int64, isFollow bool) error {
	ctx := context.Background()
	key := "follows:" + strconv.FormatInt(userID, 10)

	if isFollow {
		// 关注，新增数据
		follow := &model.Follow{
			UserID:       userID,
			FollowUserID: followUserID,
		}

		err := s.followRepo.Follow(follow)
		if err == nil {
			// 保存到Redis
			s.rdb.SAdd(ctx, key, strconv.FormatInt(followUserID, 10))
		}

		return err
	} else {
		// 取消关注，删除数据
		err := s.followRepo.Unfollow(userID, followUserID)
		if err == nil {
			// 从Redis中删除
			s.rdb.SRem(ctx, key, strconv.FormatInt(followUserID, 10))
		}

		return err
	}
}

// IsFollow 判断是否已关注
func (s *FollowService) IsFollow(userID, followUserID int64) (bool, error) {
	return s.followRepo.IsFollowed(userID, followUserID)
}

// GetFollowCommons 获取共同关注
func (s *FollowService) GetFollowCommons(userID, targetID int64) ([]UserDTO, error) {
	ctx := context.Background()
	key1 := "follows:" + strconv.FormatInt(userID, 10)
	key2 := "follows:" + strconv.FormatInt(targetID, 10)

	// 求交集
	intersect, err := s.rdb.SInter(ctx, key1, key2).Result()
	if err != nil {
		return nil, err
	}

	if len(intersect) == 0 {
		return []UserDTO{}, nil
	}

	// 解析用户ID
	var userIDs []int64
	for _, idStr := range intersect {
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err == nil {
			userIDs = append(userIDs, id)
		}
	}

	// TODO: 根据ID查询用户
	// 这里暂时返回空列表，后续需要实现
	return []UserDTO{}, nil
}

// GetFollowList 获取关注列表
func (s *FollowService) GetFollowList(userID int64) ([]model.Follow, error) {
	return s.followRepo.GetFollowList(userID)
}

// GetFansList 获取粉丝列表
func (s *FollowService) GetFansList(userID int64) ([]model.Follow, error) {
	return s.followRepo.GetFansList(userID)
}
