package service

import (
	"context"
	"errors"

	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/middleware"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/model"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/admin/repository"
	"github.com/BuYaoNiLiKai/ai-toolhub/internal/common/config"
)

// AuthService 认证服务
type AuthService struct {
	userRepo *repository.UserRepo
	cfg      *config.AuthConfig
}

// NewAuthService 创建认证服务
func NewAuthService(userRepo *repository.UserRepo, cfg *config.AuthConfig) *AuthService {
	return &AuthService{userRepo: userRepo, cfg: cfg}
}

// Register 注册
func (s *AuthService) Register(ctx context.Context, req *model.RegisterRequest) (*model.UserInfo, error) {
	user, err := s.userRepo.Create(ctx, req)
	if err != nil {
		return nil, err
	}

	return &model.UserInfo{
		ID:       user.ID,
		Username: user.Username,
		Email:    user.Email,
		Role:     user.Role,
	}, nil
}

// Login 登录
func (s *AuthService) Login(ctx context.Context, req *model.LoginRequest) (*model.LoginResponse, error) {
	user, err := s.userRepo.FindByUsername(ctx, req.Username)
	if err != nil {
		return nil, errors.New("用户名或密码错误")
	}

	if !s.userRepo.VerifyPassword(user, req.Password) {
		return nil, errors.New("用户名或密码错误")
	}

	if user.Status != "active" {
		return nil, errors.New("账户已被禁用")
	}

	// 生成Token
	token, expiresIn, err := middleware.GenerateToken(user.ID, user.Username, user.Role, s.cfg)
	if err != nil {
		return nil, err
	}

	refreshToken, err := middleware.GenerateRefreshToken(user.ID, s.cfg)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:        token,
		RefreshToken: refreshToken,
		ExpiresIn:    expiresIn,
		User: &model.UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Role:     user.Role,
		},
	}, nil
}
