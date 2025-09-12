package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

type BookDAO struct {
	db *gorm.DB
}

func NewBookDAO() *BookDAO {
	return &BookDAO{
		db: global.GetDB(),
	}
}

// GetHotBooks 获取热门书籍
func (b *BookDAO) GetHotBooks(limit int) ([]*model.Book, error) {
	var books []*model.Book
	err := b.db.Where("status = ?", 1).Order("sale DESC").Limit(limit).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

// GetNewBooks 获取最新书籍
func (b *BookDAO) GetNewBooks(limit int) ([]*model.Book, error) {
	var books []*model.Book
	err := b.db.Where("status = ?", 1).Order("created_at DESC").Limit(limit).Find(&books).Error
	if err != nil {
		return nil, err
	}
	return books, nil
}

// GetBooksByPage 分页获取书籍
func (b *BookDAO) GetBooksByPage(page, pageSize int) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64
	if err := b.db.Model(&model.Book{}).Where("status = ?", 1).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := b.db.Where("status = ?", 1).Offset((page - 1) * pageSize).Limit(pageSize).Find(&books).Error
	if err != nil {
		return nil, total, err
	}
	return books, total, nil
}

// GetBooksByCategory 按分类分页获取书籍
func (b *BookDAO) GetBooksByCategory(categoryID string, page, pageSize int) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64
	query := b.db.Model(&model.Book{}).Where("status = ?", 1)
	if categoryID != "" {
		query = query.Where("category_id = ?", categoryID)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&books).Error; err != nil {
		return nil, total, err
	}
	return books, total, nil
}

// SearchBooks 查找书籍 title、author、description
func (b *BookDAO) SearchBooks(q string, page, pageSize int) ([]*model.Book, int64, error) {
	var books []*model.Book
	var total int64
	query := b.db.Model(&model.Book{}).Where("status = ?", 1)
	if q != "" {
		likeQuery := "%" + q + "%"
		query = query.Where("title LIKE ? OR author LIKE ? OR description LIKE ?", likeQuery, likeQuery, likeQuery)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Offset((page - 1) * pageSize).Limit(pageSize).Find(&books).Error
	if err != nil {
		return nil, total, err
	}
	return books, total, nil
}

// GetBookByID 通过书籍的 ID 查找书籍
func (b *BookDAO) GetBookByID(id uint) (*model.Book, error) {
	var book model.Book
	err := b.db.Where("status = ?", 1).First(&book, id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}
