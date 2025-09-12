package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

type FavoriteDAO struct {
	db *gorm.DB
}

func NewFavoriteDAO() *FavoriteDAO {
	return &FavoriteDAO{
		db: global.GetDB(),
	}
}

// AddFavorite 添加喜欢的书籍
func (f *FavoriteDAO) AddFavorite(userID, bookID uint) error {
	favorite := &model.Favorite{
		UserID: userID,
		BookID: bookID,
	}
	return f.db.Create(favorite).Error
}

// RemoveFavorite 移除喜欢的书籍
func (f *FavoriteDAO) RemoveFavorite(userID, bookID uint) error {
	return f.db.Where("user_id = ? AND book_id = ?", userID, bookID).Delete(&model.Favorite{}).Error
}

// GetUserFavorites 获取喜欢的书籍
func (f *FavoriteDAO) GetUserFavorites(userID uint) ([]*model.Favorite, error) {
	var favorites []*model.Favorite

	err := f.db.Preload("Book").Where("user_id = ?", userID).Find(&favorites).Error
	if err != nil {
		return nil, err
	}

	return favorites, nil
}

// GetUserFavoriteCount 获取喜欢书籍的数量
func (f *FavoriteDAO) GetUserFavoriteCount(userID uint) (int64, error) {
	var count int64
	err := f.db.Model(&model.Favorite{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return 0, err
	}
	return int64(count), nil
}

// IsFavorited 判断这本书有没有被添加到喜欢
func (f *FavoriteDAO) IsFavorited(userID, bookID uint) (bool, error) {
	var count int64
	err := f.db.Model(&model.Favorite{}).Where("user_id = ? AND book_id = ?", userID, bookID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}
