package service

import (
	"errors"
	"time"

	"aikp-trpg/server/config"
	"aikp-trpg/server/model"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthService struct {
	db  *gorm.DB
	cfg *config.Config
}

func NewAuthService(db *gorm.DB, cfg *config.Config) *AuthService {
	return &AuthService{db: db, cfg: cfg}
}

// Register 注册新用户，返回用户信息。邮箱重复返回错误。
func (s *AuthService) Register(req *model.RegisterRequest) (*model.UserInfo, error) {
	// 检查邮箱是否已注册
	var existing model.User
	if err := s.db.Where("email = ?", req.Email).First(&existing).Error; err == nil {
		return nil, errors.New("该邮箱已被注册")
	}

	// bcrypt 哈希
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("密码加密失败")
	}

	user := model.User{
		Email:    req.Email,
		Password: string(hash),
		Nickname: req.Nickname,
	}
	if err := s.db.Create(&user).Error; err != nil {
		return nil, errors.New("创建用户失败: " + err.Error())
	}

	info := user.ToInfo()
	return &info, nil
}

// Login 验证邮箱密码，返回 JWT + 用户信息。
func (s *AuthService) Login(req *model.LoginRequest) (*model.LoginResponse, error) {
	var user model.User
	if err := s.db.Where("email = ?", req.Email).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("邮箱或密码错误")
		}
		return nil, errors.New("查询用户失败")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("邮箱或密码错误")
	}

	token, err := s.issueToken(&user)
	if err != nil {
		return nil, errors.New("生成令牌失败")
	}

	return &model.LoginResponse{
		Token: token,
		User:  user.ToInfo(),
	}, nil
}

// GetProfile 根据 ID 获取用户信息。
func (s *AuthService) GetProfile(userID uint) (*model.UserInfo, error) {
	var user model.User
	if err := s.db.First(&user, userID).Error; err != nil {
		return nil, errors.New("用户不存在")
	}
	info := user.ToInfo()
	return &info, nil
}

func (s *AuthService) issueToken(user *model.User) (string, error) {
	claims := jwt.MapClaims{
		"user_id":  user.ID,
		"email":    user.Email,
		"nickname": user.Nickname,
		"exp":      time.Now().Add(time.Duration(s.cfg.JWTExpire) * time.Hour).Unix(),
		"iat":      time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.cfg.JWTSecret))
}
