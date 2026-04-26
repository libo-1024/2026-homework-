package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"photo-album-server/models"

	"github.com/gin-gonic/gin"
)

// UploadPhoto 上传照片到相册
func UploadPhoto(c *gin.Context) {
	albumIDStr := c.Param("id")
	albumID, _ := strconv.Atoi(albumIDStr)
	userID, _ := c.Get("userID")

	// 1. 安全校验：确认相册存在，且当前用户是相册创建者
	var album models.Album
	if err := models.DB.First(&album, albumID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}
	if album.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "越权操作：只能向自己的相册上传照片"})
		return
	}

	// 2. 处理文件
	file, err := c.FormFile("photo")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "必须上传照片文件"})
		return
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".png" && ext != ".jpeg" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 jpg/png 格式图片"})
		return
	}

	// 按相册 ID 分目录存放
	newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	uploadDir := fmt.Sprintf("uploads/albums/%d", albumID)
	os.MkdirAll(uploadDir, os.ModePerm)
	savePath := filepath.Join(uploadDir, newFileName)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "文件保存失败"})
		return
	}

	// 3. 数据落盘
	photo := models.Photo{
		AlbumID:  uint(albumID),
		FilePath: "/" + filepath.ToSlash(savePath),
		FileSize: file.Size, // Byte为单位
	}
	models.DB.Create(&photo)

	c.JSON(http.StatusOK, gin.H{"message": "上传成功", "data": photo})
}

// GetPhotos 查看相册内的照片列表
func GetPhotos(c *gin.Context) {
	albumID := c.Param("id")
	userID, _ := c.Get("userID")

	// 1. 越权校验逻辑
	var album models.Album
	if err := models.DB.First(&album, albumID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "相册不存在"})
		return
	}

	// 如果相册是私有的 (is_public == 0) 并且 当前用户不是创建者，拒绝访问
	if album.IsPublic == 0 && album.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权访问他人私有相册"})
		return
	}

	// 2. 分页查询
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	offset := (page - 1) * size

	var photos []models.Photo
	var total int64

	query := models.DB.Where("album_id = ?", albumID)
	query.Model(&models.Photo{}).Count(&total)
	query.Offset(offset).Limit(size).Order("created_at desc").Find(&photos)

	c.JSON(http.StatusOK, gin.H{
		"data":  photos,
		"total": total,
		"page":  page,
		"size":  size,
	})
}