package model

import "time"

// Order 订单结构体
type Order struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	UserID      uint       `gorm:"not null;index" json:"user_id"`
	OrderNo     string     `gorm:"size:50;uniqueIndex" json:"order_no"`
	TotalAmount int        `gorm:"not null" json:"total_amount"`
	Status      int        `gorm:"default:0" json:"status"`
	IsPaid      bool       `gorm:"default:false" json:"is_paid"`
	PaymentTime *time.Time `json:"payment_time"`
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	User       *User       `gorm:"foreignKey:UserID" json:"user"`
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"`
}

// OrderItem 订单项结构体
type OrderItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	OrderID   uint      `gorm:"not null;index" json:"order_id"`
	BookID    uint      `gorm:"not null;index" json:"book_id"`
	Quantity  uint      `gorm:"not null" json:"quantity"`
	Price     int       `gorm:"not null" json:"price"`
	Subtotal  int       `gorm:"not null" json:"subtotal"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Book *Book `gorm:"foreignKey:BookID" json:"book,omitempty"`
}

func (Order) TableName() string {
	return "orders"
}

func (OrderItem) TableName() string {
	return "order_items"
}
