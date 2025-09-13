package service

import (
    "bookstore/model"
    "bookstore/repository"
)

// CategoryService 分类业务
type CategoryService struct {
    DAO *repository.CategoryDAO
}

func NewCategoryService() *CategoryService {
    return &CategoryService{DAO: repository.NewCategoryDAO()}
}

// Create 创建分类
func (s *CategoryService) Create(c *model.Category) error {
    return s.DAO.Create(c)
}

// Update 更新分类
func (s *CategoryService) Update(c *model.Category) error {
    return s.DAO.Update(c)
}

// Delete 删除分类
func (s *CategoryService) Delete(id int) error {
    return s.DAO.Delete(id)
}

// List 分页获取分类
func (s *CategoryService) List(page, pageSize int, onlyActive bool) ([]*model.Category, int64, error) {
    return s.DAO.List(page, pageSize, onlyActive)
}


