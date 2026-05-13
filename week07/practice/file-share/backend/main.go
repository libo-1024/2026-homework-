package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// 1. 定义数据模型 (对应数据库表)
type FileInfo struct {
	ID       uint      `gorm:"primaryKey;column:id"`
	FileName string    `gorm:"column:file_name"`
	FilePath string    `gorm:"column:file_path"`
	FileSize int64     `gorm:"column:file_size"`
	FileType string    `gorm:"column:file_type"`
	FileTime time.Time `gorm:"column:upload_time"`
}

// 这是一个特定接口，用来覆盖 GORM 的默认表名
func (FileInfo) TableName() string {
	return "file_info"
}
func main() {
	// 2. 连接数据库 (使用我们验证成功的 DSN)
	//dsn := "root:root@tcp(127.0.0.1:3306)/file_share_db?charset=utf8mb4&parseTime=True&loc=Local"
	dsn := "root:root@tcp(mysql-server:3306)/file_share_db?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("连接数据库失败: ", err)
	}
	fmt.Println("🚀 数据库连接成功！")

	// 3. 初始化 Gin Web 框架 (类似 Node.js 里的 const app = express())
	r := gin.Default()

	// 跨域：意思是：当用户访问根路径 "/" 时，去 "../frontend" 文件夹里找文件返回给浏览器
	//r.StaticFile("/", "../frontend/index.html") 不用单体架构 前后端分离

	// 4. 定义文件上传接口 (Method: POST, Path: /api/file/upload)
	r.POST("/api/file/upload", func(c *gin.Context) {
		// 改进：支持多文件上传
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单失败"})
			return
		}
		// 4.2 获取名为 "files" 的所有文件对象 (注意这里加了 s)
		files := form.File["files"]
		if len(files) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"error": "没有接收到任何文件"})
			return
		}

		// 准备一个空数组，用来装所有成功存入数据库的记录，最后返回给前端
		var savedFiles []FileInfo

		// 4.3 核心：遍历文件数组，逐一处理
		for _, file := range files {
			// (1) 决定保存路径
			savePath := filepath.Join("../upload-files", filepath.Base(file.Filename))

			// (2) 保存到本地硬盘
			if err := c.SaveUploadedFile(file, savePath); err != nil {
				fmt.Println("文件保存本地失败: ", file.Filename)
				continue // 如果这个文件失败了，跳过它，继续传下一个
			}

			// (3) 准备存入数据库的对象
			newFileRecord := FileInfo{
				FileName: file.Filename,
				FilePath: savePath,
				FileSize: file.Size,
				FileType: file.Header.Get("Content-Type"),
				FileTime: time.Now(),
			}

			// (4) 写入 MySQL
			if result := db.Create(&newFileRecord); result.Error == nil {
				// 只有数据库也写入成功了，才把它塞进结果数组里
				savedFiles = append(savedFiles, newFileRecord)
			}
		}

		// 4.4 返回批量上传的结果
		c.JSON(http.StatusOK, gin.H{
			"status": "批量上传完成",
			"total":  len(files),      // 客户端一共传了几个
			"saved":  len(savedFiles), // 我们成功保存了几个
			"data":   savedFiles,      // 成功文件的详细信息列表
		})
	})

	//定义文件列表查询接口
	r.GET("api/file/list", func(c *gin.Context) {

		var files []FileInfo
		// 使用GORM查询数据库中所有记录
		if result := db.Find(&files); result.Error != nil {
			// 如果查询报错，返回 500 状态码
			c.JSON(http.StatusInternalServerError, gin.H{"error": "查询数据库失败"})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   files, // 这里就是包含所有文件信息的数组
		})

	})

	////
	r.POST("api/file/delete", func(c *gin.Context) {
		// 获取前端表单ID字段数据
		id := c.PostForm("id")
		if id == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "必须提供文件ID"})
			return
		}
		// 6.2 第一步：先去数据库查一下，看看这个文件是否存在，获取它的物理路径
		var file FileInfo
		if err := db.First(&file, id).Error; err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "数据库中找不到该文件记录"})
			return
		}

		// 6.3 第二步：从硬盘上删除物理文件
		// os.Remove 就是 Go 语言删除文件的方法
		err := os.Remove(file.FilePath)
		if err != nil {
			// 如果文件已经不存在了，我们也继续往后走，去删数据库记录
			fmt.Println("物理文件删除失败（可能已不存在）: ", err)
		}

		// 6.4 第三步：从数据库中删除记录
		if err := db.Delete(&file).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "数据库记录删除失败"})
			return
		}

		// 6.5 返回成功响应
		c.JSON(http.StatusOK, gin.H{
			"status": "删除成功",
			"id":     id,
		})

	})

	// 5. 启动服务器，监听在 8080 端口 (类似 app.listen(8080))
	fmt.Println("🌍 Web 服务器已启动，请用 Postman 测试: POST http://127.0.0.1:8080/api/file/upload")
	r.Run(":8080")
}
