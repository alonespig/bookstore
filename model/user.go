package model

import "time"

// User 用户结构体，存储用户基本信息
type User struct {
	ID        int       `gorm:"primaryKey" json:"id"`                                       // 主键 ID，自增
	Username  string    `gorm:"size:191;uniqueIndex" json:"username"`                       // 用户名，唯一索引，长度限制 191（兼容 utf8mb4 索引）
	Password  string    `gorm:"size:255" json:"password"`                                   // 用户密码（建议存储哈希值，而不是明文）
	Email     string    `gorm:"type:varchar(255);unique" json:"email"`                      // 邮箱，唯一，用于登录或找回密码
	Phone     string    `gorm:"size:20" json:"phone"`                                       // 手机号，可选字段
	Avatar    string    `gorm:"size:255;default:https://tutu.to/image/DsShH" json:"avatar"` // 头像 URL，默认一张图片
	IsAdmin   bool      `gorm:"default:false" json:"is_admin"`                              // 是否为管理员，默认 false
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`                           // 创建时间
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`                           // 更新时间
}

// 指定表名，防止 gorm 自动复数化
func (u *User) TableName() string {
	return "users"
}
