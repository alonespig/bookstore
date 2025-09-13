package repository

import (
	"bookstore/global"
	"bookstore/model"
	"errors"

	"gorm.io/gorm"
)

type OrderDAO struct {
	db *gorm.DB
}

func NewOrderDAO() *OrderDAO {
	return &OrderDAO{
		db: global.GetDB(),
	}
}

// CreateOrder 创建订单
func (dao *OrderDAO) CreateOrder(order *model.Order, items []*model.OrderItem) error {
	//事务 针对一系列的sql
	dao.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}
		//创建订单项
		for _, item := range items {
			item.OrderID = order.ID
			if err := tx.Create(item).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return nil
}

// GetOrderList 获取订单列表
func (dao *OrderDAO) GetOrderList(userID, page, pageSize int) ([]*model.Order, int64, error) {
	var orders []*model.Order
	var total int64
	if err := dao.db.Model(&model.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := dao.db.Preload("OrderItems.Book").Where("user_id = ?", userID).Order("created_at DESC").
		Offset((page - 1) * pageSize).Limit(pageSize).Find(&orders).Error

	if err != nil {
		return nil, 0, err
	}
	return orders, total, nil
}

// GetOrderByID  通过 ID 获取订单
func (dao *OrderDAO) GetOrderByID(id uint) (*model.Order, error) {
	var order model.Order
	err := dao.db.Preload("OrderItems.Book").First(&order, id).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

// UpdatedAteOrder 更新订单
func (dao *OrderDAO) UpdatedAteOrder(order *model.Order) error {
	dao.db.Transaction(func(tx *gorm.DB) error {
		//并发场景 再次检查
		for _, item := range order.OrderItems {
			var book model.Book
			if err := tx.First(&book, item.BookID).Error; err != nil {
				return errors.New("书籍不存在")
			}
			if book.Stock < item.Quantity {
				return errors.New("书籍库存不足")
			}
		}
		if err := tx.Model(&model.Order{}).Where("id = ?", order.ID).Updates(order).Error; err != nil {
			return err
		}
		//更新库存和销量
		for _, item := range order.OrderItems {
			if err := tx.Model(&model.Book{}).Where("id = ?", item.BookID).
				Updates(map[string]interface{}{
					"stock": gorm.Expr("stock - ?", item.Quantity),
					"sale":  gorm.Expr("sale + ?", item.Quantity),
				}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	return nil
}
