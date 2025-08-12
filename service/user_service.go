package service

import (
	"blog-plus/model"
	"blog-plus/repository"
	"blog-plus/utils"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(username, password, email string) (*model.User, error)
	Login(username, password string) (string, error)
}

type authService struct {
	userRepo repository.UserRepository
	jwtUtil  utils.JWTUtil
}

func NewAuthService(userRepo repository.UserRepository, jwtUtil utils.JWTUtil) AuthService {
	return &authService{
		userRepo: userRepo,
		jwtUtil:  jwtUtil,
	}
}

func (s *authService) Register(username, password, email string) (*model.User, error) {
	// 检查用户名是否已存在
	if _, err := s.userRepo.FindByUsername(username); err == nil {
		return nil, errors.New("username already exists")
	}

	// 密码加密
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: username,
		Password: string(hashedPassword),
		Email:    email,
		Status:   1,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *authService) Login(username, password string) (string, error) {
	user, err := s.userRepo.FindByUsername(username)
	if err != nil {
		return "", errors.New("user not found")
	}

	if user.Status != 1 {
		return "", errors.New("user is disabled")
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid password")
	}

	// 生成JWT
	token, err := s.jwtUtil.GenerateToken(user.ID, user.Username)
	if err != nil {
		return "", err
	}

	return token, nil
}
