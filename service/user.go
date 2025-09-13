package service

import (
	jwt "bookstore/JWT"
	"bookstore/model"
	"bookstore/repository"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

type UserService struct {
	UserDB *repository.UserDAO
}

func NewUserService() *UserService {
	return &UserService{
		UserDB: repository.NewUserDAO(),
	}
}

type UserInfo struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
}

type LoginResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresIn    int64     `json:"expires_in"`
	UserInfo     *UserInfo `json:"user_info"`
}

// Register 注册用户
func (s *UserService) Register(user *model.User) error {
	// 检查用户名是否已存在
	exists, err := s.UserDB.CheckUserExists(user)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("用户已存在")
	}

	// 对密码进行哈希处理
	user.Password = s.hashPassword(user.Password)

	// 创建用户
	return s.UserDB.CreateUser(user)
}

// hashPassword 哈希密码
func (u *UserService) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

// Login 用户登录 返回对应的信息
func (s *UserService) Login(username, password string) (*LoginResponse, error) {
	// 根据用户名查找用户
	user, err := s.UserDB.GetUserByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("用户不存在")
	}

	if !s.VerifyPassword(password, user.Password) {
		return nil, fmt.Errorf("密码错误")
	}

	//JWT
	token, err := jwt.GenerateTokensPair(uint(user.ID), user.Username)

	if err != nil {
		return nil, errors.New("生成token失败")
	}

	return &LoginResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    token.ExpiresIn,
		UserInfo: &UserInfo{
			ID:       user.ID,
			Username: user.Username,
			Email:    user.Email,
			Phone:    user.Phone,
		},
	}, nil
}

// VerifyPassword 验证密码
func (s *UserService) VerifyPassword(inputPassword, storedPassword string) bool {
	hashedInput := s.hashPassword(inputPassword)
	return hashedInput == storedPassword
}

// GetUserByID 获取用户信息
func (s *UserService) GetUserByID(userID uint) (*model.User, error) {
	user, err := s.UserDB.GetUserByID(userID)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// UpdateUserInfo 更新用户信息
func (s *UserService) UpdateUserInfo(user *model.User) error {
	existingUser, err := s.UserDB.GetUserByID(uint(user.ID))
	if err != nil {
		return errors.New("用户不存在")
	}
	existingUser.Email = user.Email
	existingUser.Phone = user.Phone
	existingUser.Avatar = user.Avatar

	//调用更新方法
	return s.UserDB.UpdateUser(existingUser)
}
