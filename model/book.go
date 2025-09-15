package model

import (
	"time"
)

// Book 表示书籍信息的数据模型，对应数据库中的 books 表。
type Book struct {
	ID          uint      `gorm:"primaryKey" json:"id"`             // 主键，自增 ID
	Title       string    `gorm:"size:255;not null" json:"title"`   // 书名，最长 255 个字符，不能为空
	Author      string    `gorm:"size:191;not null" json:"author"`  // 作者名，最长 191 个字符，不能为空
	Price       uint      `gorm:"not null" json:"price"`            // 价格（单位可以约定为分或整数元），不能为空
	Discount    uint      `gorm:"default:0" json:"discount"`        // 折扣，默认 0（例如按百分比存储：80 = 8 折）
	Type        string    `gorm:"size:50" json:"type"`              // 类型，例如“精装”“平装”等，最长 50 字符
	Stock       uint      `gorm:"default:0" json:"stock"`           // 库存数量，默认 0
	Status      int       `gorm:"default:1" json:"status"`          // 状态：1=上架，0=下架，默认 1
	Description string    `gorm:"type:text" json:"description"`     // 书籍描述，使用 text 类型存储大段文本
	CoverURL    string    `gorm:"size:255" json:"cover_url"`        // 封面图片的 URL，最长 255 字符
	ISBN        string    `gorm:"size:20;uniqueIndex" json:"isbn"`  // 国际标准书号 ISBN，最长 20 字符，唯一索引
	Publisher   string    `gorm:"size:191" json:"publisher"`        // 出版社，最长 191 字符
	Pages       uint      `json:"pages"`                            // 页数
	Language    string    `gorm:"size:50" json:"language"`          // 语言，例如 "中文"、"English"，最长 50 字符
	Format      string    `gorm:"size:50" json:"format"`            // 格式，例如 "纸质书"、"电子书"，最长 50 字符
	CategoryID  string    `gorm:"size:50;index" json:"category_id"` // 分类 ID（外键），最长 50 字符，并建立索引
	Sale        int       `gorm:"default:0" json:"sale"`            // 销量，默认 0
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"` // 创建时间，自动写入
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"` // 更新时间，自动写入
}

// TableName 指定表名为 books
func (b *Book) TableName() string {
	return "books"
}
