package service

import (
	"bookstore/model"
	"bookstore/repository"
	"errors"
	"fmt"
	"time"
)

type OrderService struct {
	OrderDao *repository.OrderDAO
	BookDao  *repository.BookDAO
}

func NewOrderService() *OrderService {
	return &OrderService{
		OrderDao: repository.NewOrderDAO(),
		BookDao:  repository.NewBookDAO(),
	}
}

type OrderItems struct {
	BookID   int `json:"book_id" binding:"required"`
	Quantity int `json:"quantity" binding:"required"`
	Price    int `json:"price" binding:"required"`
}

type CreateOrderRequest struct {
	// TODO
	UserID int          `json:"user_id" binding:"required"`
	Items  []OrderItems `json:"items"`
}

func (os *OrderService) IsStockEnough(req *CreateOrderRequest) error {
	for _, item := range req.Items {
		book, err := os.BookDao.GetBookByID(uint(item.BookID))
		if err != nil {
			return err
		}
		if book.Status != 1 {
			return errors.New("书籍已下架")
		}
		if book.Stock < uint(item.Quantity) {
			return errors.New("书籍库存不足")
		}
	}
	return nil
}

func (os *OrderService) CreateOrder(req *CreateOrderRequest) (*model.Order, error) {
	if len(req.Items) == 0 {
		return nil, errors.New("订单项不能为空")
	}

	//1. 判断书籍库存是都充足

	err := os.IsStockEnough(req)
	if err != nil {
		return nil, err
	}

	//2. 生成订单号
	orderNo := os.GenerateOrderNo()

	//3. 计算总价
	var totalPrice int
	var orderItems []*model.OrderItem
	for _, item := range req.Items {
		totalPrice += item.Price * item.Quantity
		orderItem := &model.OrderItem{
			BookID:   uint(item.BookID),
			Quantity: uint(item.Quantity),
			Price:    item.Price,
		}
		orderItems = append(orderItems, orderItem)
	}

	//4. 创建订单
	order := &model.Order{
		OrderNo:     orderNo,
		UserID:      uint(req.UserID),
		TotalAmount: totalPrice,
		Status:      0, // 待支付
		IsPaid:      false,
	}

	err = os.OrderDao.CreateOrder(order, orderItems)
	if err != nil {
		return nil, err
	}

	return order, nil
}

func (os *OrderService) GenerateOrderNo() string {
	return fmt.Sprintf("ORD%d", time.Now().UnixNano())
}

func (os *OrderService) GetOrderList(userID, page, pageSize int) ([]*model.Order, int64, error) {
	return os.OrderDao.GetOrderList(userID, page, pageSize)
}

func (os *OrderService) GetOrderByID(id uint) (*model.Order, error) {
	return os.OrderDao.GetOrderByID(id)
}

func (os *OrderService) PayOrder(orderID uint) error {
	order, err := os.OrderDao.GetOrderByID(orderID)
	if err != nil {
		return err
	}
	if order.IsPaid {
		return errors.New("订单已支付")
	}
	now := time.Now()
	order.IsPaid = true
	order.Status = 1 // 已支付
	order.PaymentTime = &now

	return os.OrderDao.UpdatedAteOrder(order)
}
