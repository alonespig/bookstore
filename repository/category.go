package repository

import (
	"bookstore/global"
	"bookstore/model"

	"gorm.io/gorm"
)

// CategoryDAO 分类数据访问对象
type CategoryDAO struct {
	db *gorm.DB
}

func NewCategoryDAO() *CategoryDAO {
	return &CategoryDAO{db: global.GetDB()}
}

// Create 创建一个类别
func (dao *CategoryDAO) Create(category *model.Category) error {
	return dao.db.Create(category).Error
}

// Update 更新
func (dao *CategoryDAO) Update(category *model.Category) error {
	return dao.db.Model(&model.Category{}).Where("id = ?", category.ID).Updates(category).Error
}

// Delete 删除
func (dao *CategoryDAO) Delete(id int) error {
	return dao.db.Delete(&model.Category{}, id).Error
}

// GetByID 通过 id 查询类别
func (dao *CategoryDAO) GetByID(id int) (*model.Category, error) {
	var c model.Category
	if err := dao.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}

// List 获得分类 onlyActive = true 的时候会筛选 avtive = true
func (dao *CategoryDAO) List(page, pageSize int, onlyActive bool) ([]*model.Category, int64, error) {
	var list []*model.Category
	var total int64
	query := dao.db.Model(&model.Category{})
	if onlyActive {
		query = query.Where("is_active = ?", true)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Order("sort ASC, id ASC").Offset((page - 1) * pageSize).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, total, err
	}
	return list, total, nil
}

// ListAllActive 获得所有 active = true的分类
func (dao *CategoryDAO) ListAllActive() ([]*model.Category, error) {
	var list []*model.Category
	if err := dao.db.Where("is_active = ?", true).Order("sort ASC, id ASC").Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
