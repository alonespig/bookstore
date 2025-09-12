package model

import "time"

// Favorite 喜欢的类别
type Favorite struct {
	ID        int       `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;index" json:"user_id"`
	BookID    uint      `gorm:"not null;index" json:"book_id"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	Book      *Book     `gorm:"foreignKey:BookID" json:"book,omitempty"`
}

func (Favorite) TableName() string {
	return "favorites"
}
