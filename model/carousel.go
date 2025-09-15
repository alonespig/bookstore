package model

// Carousel 表示首页轮播图的数据模型，对应数据库表 carousels
type Carousel struct {
	ID          uint   `gorm:"primaryKey" json:"id"`                   // 主键，自增 ID
	Title       uint   `gorm:"not null" json:"book_id"`                // 【注意】你这里字段叫 Title，但 json 是 book_id，看起来更像是外键 → 建议改为 BookID
	Description string `gorm:"type:text" json:"description"`           // 描述，支持长文本
	ImageURL    string `gorm:"size:255;not null" json:"image_url"`     // 图片地址，最长 255，不能为空
	LinkURL     string `gorm:"size:255" json:"link_url"`               // 点击图片后跳转的链接地址
	SortOrder   int    `gorm:"default:0" json:"sort_order"`            // 排序字段，数值越小越靠前
	IsActive    bool   `gorm:"default:true" json:"is_active"`          // 是否启用，true=启用，false=禁用
	CreatedAt   int64  `gorm:"autoCreateTime:milli" json:"created_at"` // 创建时间，毫秒级时间戳
	UpdatedAt   int64  `gorm:"autoUpdateTime:milli" json:"updated_at"` // 更新时间，毫秒级时间戳
}

// TableName 指定数据库表名为 carousels
func (Carousel) TableName() string {
	return "carousels"
}
