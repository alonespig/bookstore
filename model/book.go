package model

import "time"

type Book struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Title       string    `gorm:"size:255;not null" json:"title"`
	Author      string    `gorm:"size:191;not null" json:"author"`
	Price       uint      `gorm:"not null" json:"price"`
	Discount    uint      `gorm:"default:0" json:"discount"`
	Type        string    `gorm:"size:50" json:"type"`
	Stock       uint      `gorm:"default:0" json:"stock"`
	Status      int       `gorm:"default:1" json:"status"`
	Description string    `gorm:"type:text" json:"description"`
	CoverURL    string    `gorm:"size:255" json:"cover_url"`
	ISBN        string    `gorm:"size:20;uniqueIndex" json:"isbn"`
	Publisher   string    `gorm:"size:191" json:"publisher"`
	Pages       uint      `json:"pages"`
	Language    string    `gorm:"size:50" json:"language"`
	Format      string    `gorm:"size:50" json:"format"`
	CategoryID  string    `gorm:"size:50;index" json:"category_id"`
	Sale        int       `gorm:"default:0" json:"sale"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func (b *Book) TableName() string {
	return "books"
}
