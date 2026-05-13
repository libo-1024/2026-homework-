package models

import "time"

// User 对应数据库中的 users 表
type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Username     string    `gorm:"unique" json:"username"`
	PasswordHash string    `json:"-"` // json:"-" 表示在返回给前端的 JSON 中隐藏该字段，防止密码泄露！
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// TableName 告诉 GORM 这个结构体对应哪张真实存在的表
func (User) TableName() string {
	return "users"
}