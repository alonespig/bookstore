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

func (s *CategoryService) Create(c *model.Category) error {
    return s.DAO.Create(c)
}

func (s *CategoryService) Update(c *model.Category) error {
    return s.DAO.Update(c)
}

func (s *CategoryService) Delete(id int) error {
    return s.DAO.Delete(id)
}

func (s *CategoryService) List(page, pageSize int, onlyActive bool) ([]*model.Category, int64, error) {
    return s.DAO.List(page, pageSize, onlyActive)
}


