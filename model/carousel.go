package model

type Carousel struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Title       uint   `gorm:"not null" json:"book_id"`
	Description string `gorm:"type:text" json:"description"`
	ImageURL    string `gorm:"size:255;not null" json:"image_url"`
	LinkURL     string `gorm:"size:255" json:"link_url"`
	SortOrder   int    `gorm:"default:0" json:"sort_order"`
	IsActive    bool   `gorm:"default:true" json:"is_active"`
	CreatedAt   int64  `gorm:"autoCreateTime:milli" json:"created_at"`
	UpdatedAt   int64  `gorm:"autoUpdateTime:milli" json:"updated_at"`
}

func (Carousel) TableName() string {
	return "carousels"
}
