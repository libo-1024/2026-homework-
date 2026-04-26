package models

import (
	"log"
	"time"
    "github.com/glebarez/sqlite" // 替换成这个
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

type User struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	Username  string    `gorm:"not null;unique" json:"username"`
	Password  string    `gorm:"not null" json:"-"` 
	AvatarUrl string    `json:"avatar_url"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

type Album struct {
	ID          uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	Name        string    `gorm:"not null" json:"name"`
	Description string    `json:"description"`
	IsPublic    int       `gorm:"default:0" json:"is_public"` 
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	User        User      `gorm:"foreignKey:UserID" json:"creator"` // 关联创建者
}

type Photo struct {
	ID        uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	AlbumID   uint      `gorm:"not null" json:"album_id"`
	FilePath  string    `gorm:"not null" json:"file_path"`
	FileSize  int64     `json:"file_size"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("photo_album.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info), // 打印 SQL 方便调试
	})
	if err != nil {
		log.Fatalf("连接数据库失败: %v", err)
	}

	err = DB.AutoMigrate(&User{}, &Album{}, &Photo{})
	if err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	log.Println("数据库初始化与自动迁移成功")
}