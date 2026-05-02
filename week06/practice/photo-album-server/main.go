package main

import (
	"photo-album-server/controllers"
	"photo-album-server/middlewares"
	"photo-album-server/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 初始化数据库及自动建表
	models.InitDB()

	// 2. 实例化 Gin 引擎
	r := gin.Default()

	// 3. 静态资源映射 (访问 /uploads/... 直接指向本地的 uploads 文件夹) 只公开头像
	r.Static("/uploads/avatar", "./uploads/avatar")

	// 4. API 路由分组
	v1 := r.Group("/api/v1")
	{
		// ====== 公开接口 (无需鉴权) ======
		v1.POST("/register", controllers.Register)
		v1.POST("/login", controllers.Login)
		v1.GET("/albums/public", controllers.GetPublicAlbums) // 广场相册

		// ====== 私有接口 (需要鉴权) ======
		auth := v1.Group("")
		auth.Use(middlewares.JWTAuth())
		{
			// 相册模块
			auth.POST("/albums", controllers.CreateAlbum)
			auth.GET("/albums", controllers.GetMyAlbums)

			// 照片模块
			auth.POST("/albums/:id/photos", controllers.UploadPhoto)
			auth.GET("/albums/:id/photos", controllers.GetPhotos)
			// 访问模块
            auth.GET("/photos/view", controllers.ViewPhoto)
		}
	}

	// 5. 启动服务，默认监听 8080 端口
	r.Run(":8080")
}