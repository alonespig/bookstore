package service

import (
	"bookstore/model"
	"bookstore/repository"
)

type BookService struct {
	BookDB *repository.BookDAO
	//分类相关的DAO
	CategoryDB *repository.CategoryDAO
}

func NewBookService() *BookService {
	return &BookService{
		BookDB:     repository.NewBookDAO(),
		CategoryDB: repository.NewCategoryDAO(),
	}
}

// GetHotBooks 获取热门书籍
func (bs *BookService) GetHotBooks(limit int) ([]*model.Book, error) {
	return bs.BookDB.GetHotBooks(limit)
}

// GetNewBooks 获取最新书籍
func (bs *BookService) GetNewBooks(limit int) ([]*model.Book, error) {
	return bs.BookDB.GetNewBooks(limit)
}

// GetBooksByPage 分页获取书籍
func (bs *BookService) GetBooksByPage(page, page_size int) ([]*model.Book, int64, error) {
	return bs.BookDB.GetBooksByPage(page, page_size)
}

// SearchBooks 搜索书籍
func (bs *BookService) SearchBooks(q string, page, pageSize int) ([]*model.Book, int64, error) {
	return bs.BookDB.SearchBooks(q, page, pageSize)
}

// GetBookByID 获取书籍详情
func (bs *BookService) GetBookByID(id uint) (*model.Book, error) {
	return bs.BookDB.GetBookByID(id)
}

// GetCategoriesAllActive 获取所有有效分类
func (bs *BookService) GetCategoriesAllActive() ([]*model.Category, error) {
	return bs.CategoryDB.ListAllActive()
}

// GetBooksByCategory 分页按分类获取
func (bs *BookService) GetBooksByCategory(categoryID string, page, pageSize int) ([]*model.Book, int64, error) {
	return bs.BookDB.GetBooksByCategory(categoryID, page, pageSize)
}
