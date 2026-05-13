package main

import (
	"fmt"
	"log"
	"os"

	"backend/handlers" // 引入我们刚才写的包
	"backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func initEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("未找到 .env 文件，使用系统环境变量")
	}
}

func initDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))

	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	DB = db
	log.Println("数据库连接成功!")
}

func main() {
	initEnv()
	initDB()

	r := gin.Default()
// 公开路由 (无需登录)
	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register(DB))
		api.POST("/login", handlers.Login(DB))
	}

	// 受保护路由 (需要登录)
	// r.Group() 可以再嵌套一层，并应用刚才写的 JWT 中间件
	protected := r.Group("/api")
	protected.Use(utils.JWTAuthMiddleware()) // <--- 关键！加上门卫
	{
		protected.GET("/words/query", handlers.QueryWord(DB)) // 智能查询
		protected.POST("/words", handlers.SaveWord(DB))       // 手动保存
		protected.GET("/words", handlers.ListWords(DB))       // 获取列表(分页)
		protected.DELETE("/words/:id", handlers.DeleteWord(DB)) // 删除某条
	}
	
	r.Run()
}