package model

import "time"

// Order 订单结构体
type Order struct {
	ID          uint       `gorm:"primaryKey" json:"id"`                // 主键 ID，自增
	UserID      uint       `gorm:"not null;index" json:"user_id"`       // 下单用户 ID（外键关联 User 表）
	OrderNo     string     `gorm:"size:50;uniqueIndex" json:"order_no"` // 订单号，唯一索引，一般用时间戳+随机数生成
	TotalAmount int        `gorm:"not null" json:"total_amount"`        // 订单总金额（建议用分存储，避免浮点误差）
	Status      int        `gorm:"default:0" json:"status"`             // 订单状态：0=待支付，1=已支付，2=已发货，3=已完成，4=已取消
	IsPaid      bool       `gorm:"default:false" json:"is_paid"`        // 是否已支付，冗余字段，加快查询
	PaymentTime *time.Time `json:"payment_time"`                        // 支付时间，未支付则为 NULL
	CreatedAt   time.Time  `gorm:"autoCreateTime" json:"created_at"`    // 创建时间
	UpdatedAt   time.Time  `gorm:"autoUpdateTime" json:"updated_at"`    // 更新时间

	User       *User       `gorm:"foreignKey:UserID" json:"user"`         // 关联用户（一个订单属于一个用户）
	OrderItems []OrderItem `gorm:"foreignKey:OrderID" json:"order_items"` // 关联订单项（一个订单包含多个订单项）
}

// OrderItem 订单项结构体
type OrderItem struct {
	ID        uint      `gorm:"primaryKey" json:"id"`             // 主键 ID，自增
	OrderID   uint      `gorm:"not null;index" json:"order_id"`   // 所属订单 ID（外键关联 Order 表）
	BookID    uint      `gorm:"not null;index" json:"book_id"`    // 图书 ID（外键关联 Book 表）
	Quantity  uint      `gorm:"not null" json:"quantity"`         // 购买数量
	Price     int       `gorm:"not null" json:"price"`            // 商品单价（存分，避免浮点误差）
	Subtotal  int       `gorm:"not null" json:"subtotal"`         // 小计（= Quantity * Price，冗余字段方便查询）
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"` // 创建时间
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"` // 更新时间

	Book *Book `gorm:"foreignKey:BookID" json:"book,omitempty"` // 关联图书信息（一个订单项对应一本书）
}

// 指定表名，防止 gorm 自动复数化
func (Order) TableName() string {
	return "orders"
}

func (OrderItem) TableName() string {
	return "order_items"
}
