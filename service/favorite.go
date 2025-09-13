package service

import (
	"bookstore/model"
	"bookstore/repository"
)

type FavoriteService struct {
	favoriteDAO *repository.FavoriteDAO
}

func NewFavoriteService() *FavoriteService {
	return &FavoriteService{
		favoriteDAO: repository.NewFavoriteDAO(),
	}
}

// AddFavorite 添加收藏
func (fs *FavoriteService) AddFavorite(userID, bookID uint) error {
	return fs.favoriteDAO.AddFavorite(userID, bookID)
}

// RemoveFavorite 删除收藏
func (fs *FavoriteService) RemoveFavorite(userID, bookID uint) error {
	return fs.favoriteDAO.RemoveFavorite(userID, bookID)
}

// GetFavoriteList 获取收藏列表
func (fs *FavoriteService) GetFavoriteList(userID uint, page, pageSize int, timeFilter string) ([]*model.Favorite, int64, error) {
	favorites, err := fs.favoriteDAO.GetUserFavorites(userID)
	if err != nil {
		return nil, 0, err
	}

	total := int64(len(favorites))
	start := (page - 1) * pageSize
	end := start + pageSize
	if start >= int(total) {
		return []*model.Favorite{}, total, nil
	}
	if end > int(total) {
		end = int(total)
	}
	return favorites[start:end], total, nil
}

// GetUserFavoriteCount 获取用户收藏数量
func (fs *FavoriteService) GetUserFavoriteCount(userID uint) (int64, error) {
	return fs.favoriteDAO.GetUserFavoriteCount(userID)
}

// IsFavorited 判断是否收藏
func (fs *FavoriteService) IsFavorited(userID, bookID uint) (bool, error) {
	return fs.favoriteDAO.IsFavorited(userID, bookID)
}
