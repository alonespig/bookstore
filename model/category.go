package model

import "time"

// Category 表示图书分类的数据模型，对应数据库表 categories
type Category struct {
	ID          int       `gorm:"primaryKey" json:"id"`                      // 主键，自增 ID
	Name        string    `gorm:"size:191;not null;uniqueIndex" json:"name"` // 分类名称，最长 191 字符，不能为空，唯一索引
	Description string    `gorm:"type:text" json:"description"`              // 分类描述，支持长文本
	Icon        string    `gorm:"size:255" json:"icon"`                      // 分类图标 URL，最长 255 字符
	Color       string    `gorm:"size:50" json:"color"`                      // 颜色标识（前端 UI 使用，例如 #FF0000）
	Gradient    string    `gorm:"size:50" json:"gradient"`                   // 渐变色标识，用于前端 UI
	Sort        int       `gorm:"default:0" json:"sort"`                     // 排序字段，数值越小越靠前，默认 0
	IsActive    bool      `gorm:"default:true" json:"is_active"`             // 是否启用，true=启用，false=禁用
	BookCount   int       `gorm:"default:0" json:"book_count"`               // 分类下书籍数量，默认 0，可冗余存储加速统计
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`          // 创建时间，自动写入
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`          // 更新时间，自动写入
}

// TableName 指定数据库表名为 categories
func (Category) TableName() string {
	return "categories"
}
