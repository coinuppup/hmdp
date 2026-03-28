package service

import (
	"context"
	"fmt"
	"hmdp-go/model"
	"hmdp-go/repository"
	"hmdp-go/utils"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// BlogService 博客服务
type BlogService struct {
	blogRepo   *repository.BlogRepository
	userRepo   *repository.UserRepository
	followRepo *repository.FollowRepository
	rdb        *redis.Client
}

// NewBlogService 创建博客服务
func NewBlogService(blogRepo *repository.BlogRepository, userRepo *repository.UserRepository, followRepo *repository.FollowRepository, rdb *redis.Client) *BlogService {
	return &BlogService{
		blogRepo:   blogRepo,
		userRepo:   userRepo,
		followRepo: followRepo,
		rdb:        rdb,
	}
}

// BlogCommentsService 博客评论服务
type BlogCommentsService struct {
	// 后续实现
}

// NewBlogCommentsService 创建博客评论服务
func NewBlogCommentsService() *BlogCommentsService {
	return &BlogCommentsService{}
}

// ScrollResult 滚动查询结果
type ScrollResult struct {
	List    []model.Blog `json:"list"`
	MinTime int64        `json:"minTime"`
	Offset  int          `json:"offset"`
}

// GetHotBlogs 获取热门博客
func (s *BlogService) GetHotBlogs(current int) ([]model.Blog, error) {
	// 获取热门博客
	blogs, err := s.blogRepo.GetHot(current, 50) // 50是默认每页大小
	if err != nil {
		return nil, err
	}

	// 查询用户信息并设置点赞状态
	for i := range blogs {
		s.queryBlogUser(&blogs[i])
		// TODO: 设置点赞状态
	}

	return blogs, nil
}

// GetBlogByID 根据ID获取博客
func (s *BlogService) GetBlogByID(id int64) (*model.Blog, error) {
	// 查询博客
	blog, err := s.blogRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if blog == nil {
		return nil, fmt.Errorf("博客不存在")
	}

	// 查询用户信息并设置点赞状态
	s.queryBlogUser(blog)
	// TODO: 设置点赞状态

	return blog, nil
}

// LikeBlog 点赞/取消点赞
func (s *BlogService) LikeBlog(id int64, userID int64) error {
	ctx := context.Background()
	key := utils.BlogLikedKey + strconv.FormatInt(id, 10)

	// 检查是否已点赞
	_, err := s.rdb.ZScore(ctx, key, strconv.FormatInt(userID, 10)).Result()

	if err == redis.Nil {
		// 未点赞，执行点赞操作
		// TODO: 更新数据库点赞数
		// 保存到Redis
		s.rdb.ZAdd(ctx, key, redis.Z{
			Score:  float64(time.Now().Unix()),
			Member: strconv.FormatInt(userID, 10),
		})
	} else if err == nil {
		// 已点赞，执行取消点赞操作
		// TODO: 更新数据库点赞数
		// 从Redis中删除
		s.rdb.ZRem(ctx, key, strconv.FormatInt(userID, 10))
	} else {
		return err
	}

	return nil
}

// GetBlogLikes 获取博客的点赞用户
func (s *BlogService) GetBlogLikes(id int64) ([]UserDTO, error) {
	ctx := context.Background()
	key := utils.BlogLikedKey + strconv.FormatInt(id, 10)

	// 查询top5的点赞用户
	members, err := s.rdb.ZRange(ctx, key, 0, 4).Result()
	if err != nil {
		return nil, err
	}

	if len(members) == 0 {
		return []UserDTO{}, nil
	}

	// 解析用户ID
	var userIDs []int64
	for _, member := range members {
		userID, err := strconv.ParseInt(member, 10, 64)
		if err == nil {
			userIDs = append(userIDs, userID)
		}
	}

	// TODO: 根据ID查询用户
	// 这里暂时返回空列表，后续需要实现
	return []UserDTO{}, nil
}

// SaveBlog 保存博客
func (s *BlogService) SaveBlog(blog *model.Blog, userID int64) (int64, error) {
	// 设置用户ID
	blog.UserID = userID

	// 保存博客
	err := s.blogRepo.Create(blog)
	if err != nil {
		return 0, err
	}

	// 查询用户的所有粉丝
	follows, err := s.followRepo.GetFansList(userID)
	if err != nil {
		return blog.ID, err
	}

	// 推送博客给所有粉丝
	ctx := context.Background()
	for _, follow := range follows {
		feedKey := utils.FeedKey + strconv.FormatInt(follow.UserID, 10)
		s.rdb.ZAdd(ctx, feedKey, redis.Z{
			Score:  float64(time.Now().Unix()),
			Member: strconv.FormatInt(blog.ID, 10),
		})
	}

	return blog.ID, nil
}

// GetBlogOfFollow 获取关注的博客
func (s *BlogService) GetBlogOfFollow(userID int64, max int64, offset int) (*ScrollResult, error) {
	ctx := context.Background()
	key := utils.FeedKey + strconv.FormatInt(userID, 10)

	// 查询收件箱
	results, err := s.rdb.ZRevRangeByScoreWithScores(ctx, key, &redis.ZRangeBy{
		Min:    "0",
		Max:    strconv.FormatInt(max, 10),
		Offset: int64(offset),
		Count:  2,
	}).Result()

	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return &ScrollResult{List: []model.Blog{}}, nil
	}

	// 解析数据
	var ids []int64
	minTime := int64(0)
	os := 1

	for _, result := range results {
		blogID, err := strconv.ParseInt(result.Member.(string), 10, 64)
		if err == nil {
			ids = append(ids, blogID)
		}

		time := int64(result.Score)
		if time == minTime {
			os++
		} else {
			minTime = time
			os = 1
		}
	}

	// 查询博客
	var blogs []model.Blog
	for _, id := range ids {
		blog, err := s.blogRepo.GetByID(id)
		if err == nil && blog != nil {
			s.queryBlogUser(blog)
			// TODO: 设置点赞状态
			blogs = append(blogs, *blog)
		}
	}

	return &ScrollResult{
		List:    blogs,
		MinTime: minTime,
		Offset:  os,
	}, nil
}

// queryBlogUser 查询博客的用户信息
func (s *BlogService) queryBlogUser(blog *model.Blog) {
	user, err := s.userRepo.GetByID(blog.UserID)
	if err == nil && user != nil {
		blog.Name = user.NickName
		blog.Icon = user.Icon
	}
}
