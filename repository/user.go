package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

type UserDAO struct {
	db *gorm.DB
}

func NewUserDAO() *UserDAO {
	return &UserDAO{
		db: global.GetDB(),
	}
}

// CreateUser 创建用户
func (u *UserDAO) CreateUser(user *model.User) error {
	return u.db.Create(user).Error
}

// CheckUserExists 检查用户信息是否存在
func (u *UserDAO) CheckUserExists(user *model.User) (bool, error) {
	var count int64
	err := u.db.Model(&model.User{}).Where("username = ?", user.Username).Count(&count).Error
	if err != nil {
		return true, err
	}
	if count > 0 {
		return true, nil
	}

	err = u.db.Model(&model.User{}).Where("username = ?", user.Email).Count(&count).Error
	if err != nil {
		return true, err
	}
	if count > 0 {
		return true, nil
	}

	err = u.db.Model(&model.User{}).Where("username = ?", user.Phone).Count(&count).Error
	if err != nil {
		return true, err
	}
	if count > 0 {
		return true, nil
	}

	return false, nil
}

// GetUserByUsername 通过用户名查找用户
func (u *UserDAO) GetUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := u.db.Where("username = ?", username).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetUserByID 通过用户 ID 查找用户
func (u *UserDAO) GetUserByID(userID uint) (*model.User, error) {
	var user model.User
	err := u.db.First(&user, userID).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UpdateUser 更新用户信息
func (u *UserDAO) UpdateUser(user *model.User) error {
	return u.db.Save(user).Error
}
