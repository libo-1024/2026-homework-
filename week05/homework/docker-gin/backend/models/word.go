package models

import (
	"time"
	"gorm.io/gorm"
)

// Word 单词本模型
type Word struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `json:"user_id"`
	Word       string         `json:"word"`
	Definition string         `json:"definition"`
	// GORM 1.25+ 支持直接把切片序列化为 JSON 存入数据库，非常方便！
	Examples   []string       `gorm:"serializer:json" json:"examples"` 
	AiProvider string         `json:"ai_provider"`
	CreatedAt  time.Time      `json:"created_at"`
	// 引入 GORM 的软删除机制，一旦调用 Delete，只会更新这个时间，不会物理删除
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"` 
}