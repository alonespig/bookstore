package model

import "time"

// Favorite 表示用户收藏（喜欢）的书籍，对应数据库表 favorites
type Favorite struct {
	ID        int       `gorm:"primaryKey" json:"id"`             // 主键，自增 ID
	UserID    uint      `gorm:"not null;index" json:"user_id"`    // 用户 ID，不能为空，并建立索引（外键可关联 users.id）
	BookID    uint      `gorm:"not null;index" json:"book_id"`    // 书籍 ID，不能为空，并建立索引（外键可关联 books.id）
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"` // 收藏时间，自动写入
	Book      *Book     `gorm:"foreignKey:BookID" json:"book,omitempty"`
	// 关联的书籍对象，使用 BookID 作为外键
	// omitempty 表示序列化为 JSON 时，如果 Book 为空则不输出
}

// TableName 指定数据库表名为 favorites
func (Favorite) TableName() string {
	return "favorites"
}
