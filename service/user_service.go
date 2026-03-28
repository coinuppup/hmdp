package service

import (
	"context"
	"fmt"
	"hmdp-go/model"
	"hmdp-go/repository"
	"hmdp-go/utils"
	"math/rand"
	"time"

	"github.com/redis/go-redis/v9"
)

// UserService 用户服务
type UserService struct {
	userRepo     *repository.UserRepository
	userInfoRepo *repository.UserInfoRepository
	rdb          *redis.Client
}

// NewUserService 创建用户服务
func NewUserService(userRepo *repository.UserRepository, userInfoRepo *repository.UserInfoRepository, rdb *redis.Client) *UserService {
	return &UserService{
		userRepo:     userRepo,
		userInfoRepo: userInfoRepo,
		rdb:          rdb,
	}
}

// LoginFormDTO 登录表单
type LoginFormDTO struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

// UserDTO 用户DTO
type UserDTO struct {
	ID       int64  `json:"id"`
	Phone    string `json:"phone"`
	NickName string `json:"nickName"`
	Icon     string `json:"icon"`
}

// SendCode 发送验证码
func (s *UserService) SendCode(phone string) error {
	// 校验手机号
	if !utils.IsPhoneValid(phone) {
		return fmt.Errorf("手机号格式错误")
	}

	// 生成验证码
	rnd := rand.New(rand.NewSource(time.Now().UnixNano()))
	code := fmt.Sprintf("%06d", rnd.Intn(1000000))

	// 保存验证码到Redis
	ctx := context.Background()
	key := utils.LoginCodeKey + phone
	err := s.rdb.Set(ctx, key, code, utils.LoginCodeTTL).Err()
	if err != nil {
		return err
	}

	// 发送验证码（实际项目中需要调用短信服务）
	fmt.Printf("发送验证码成功，验证码：%s\n", code)

	return nil
}

// Login 登录
func (s *UserService) Login(loginForm LoginFormDTO) (string, error) {
	// 校验手机号
	if !utils.IsPhoneValid(loginForm.Phone) {
		return "", fmt.Errorf("手机号格式错误")
	}

	// 从Redis中获取验证码并校验
	ctx := context.Background()
	key := utils.LoginCodeKey + loginForm.Phone
	cacheCode, err := s.rdb.Get(ctx, key).Result()
	if err != nil {
		return "", fmt.Errorf("验证码错误")
	}

	if cacheCode != loginForm.Code {
		return "", fmt.Errorf("验证码错误")
	}

	// 根据手机号查询用户
	user, err := s.userRepo.GetByPhone(loginForm.Phone)
	if err != nil {
		return "", err
	}

	// 判断用户是否存在
	if user == nil {
		// 不存在，创建新用户
		user, err = s.createUserWithPhone(loginForm.Phone)
		if err != nil {
			return "", err
		}
	}

	// 生成token
	token, err := utils.GenerateToken(user.ID, user.NickName, user.Icon)
	if err != nil {
		return "", err
	}

	// 保存用户信息到Redis
	userDTO := UserDTO{
		ID:       user.ID,
		Phone:    user.Phone,
		NickName: user.NickName,
		Icon:     user.Icon,
	}

	// 构建用户信息map
	userMap := map[string]interface{}{
		"id":       userDTO.ID,
		"phone":    userDTO.Phone,
		"nickName": userDTO.NickName,
		"icon":     userDTO.Icon,
	}

	// 保存到Redis
	userKey := utils.LoginUserKey + token
	err = s.rdb.HSet(ctx, userKey, userMap).Err()
	if err != nil {
		return "", err
	}

	// 设置过期时间
	err = s.rdb.Expire(ctx, userKey, utils.LoginUserTTL).Err()
	if err != nil {
		return "", err
	}

	return token, nil
}

// Sign 签到
func (s *UserService) Sign(userID int64) error {
	// 获取当前日期
	now := time.Now()
	// 拼接key
	yyyyMM := now.Format("2006:01:")
	key := utils.UserSignKey + yyyyMM + fmt.Sprintf("%d", userID)
	// 获取今天是本月的第几天
	dayOfMonth := now.Day()

	// 写Redis
	ctx := context.Background()
	err := s.rdb.SetBit(ctx, key, int64(dayOfMonth-1), 1).Err()
	return err
}

// SignCount 获取连续签到次数
func (s *UserService) SignCount(userID int64) (int, error) {
	// 获取当前日期
	now := time.Now()
	// 拼接key
	yyyyMM := now.Format("2006:01:")
	key := utils.UserSignKey + yyyyMM + fmt.Sprintf("%d", userID)
	// 获取今天是本月的第几天
	dayOfMonth := now.Day()

	// 获取截至本月今天的所有签到记录
	ctx := context.Background()
	bitfield := s.rdb.BitField(ctx, key, "GET", "u"+fmt.Sprintf("%d", dayOfMonth), "0")
	if bitfield.Err() != nil {
		return 0, bitfield.Err()
	}

	// 处理结果
	if len(bitfield.Val()) == 0 {
		return 0, nil
	}

	num := bitfield.Val()[0]
	if num == 0 {
		return 0, nil
	}

	// 计算连续签到天数
	count := 0
	for num > 0 {
		if num&1 == 1 {
			count++
		} else {
			break
		}
		num >>= 1
	}

	return count, nil
}

// GetUserByID 根据ID获取用户
func (s *UserService) GetUserByID(id int64) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

// createUserWithPhone 根据手机号创建用户
func (s *UserService) createUserWithPhone(phone string) (*model.User, error) {
	user := &model.User{
		Phone:    phone,
		NickName: "user_" + utils.RandomString(10),
	}

	err := s.userRepo.Create(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// UserInfoService 用户详情服务
type UserInfoService struct {
	userInfoRepo *repository.UserInfoRepository
}

// NewUserInfoService 创建用户详情服务
func NewUserInfoService(userInfoRepo *repository.UserInfoRepository) *UserInfoService {
	return &UserInfoService{
		userInfoRepo: userInfoRepo,
	}
}

// GetByUserID 根据用户ID获取详情
func (s *UserInfoService) GetByUserID(userID int64) (*model.UserInfo, error) {
	return s.userInfoRepo.GetByID(userID)
}

// Create 创建用户详情
func (s *UserInfoService) Create(info *model.UserInfo) error {
	return s.userInfoRepo.Create(info)
}

// Update 更新用户详情
func (s *UserInfoService) Update(info *model.UserInfo) error {
	return s.userInfoRepo.Update(info)
}
