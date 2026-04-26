package controllers

import (
	"net/http"
	"strconv"

	"photo-album-server/models"

	"github.com/gin-gonic/gin"
)

type AlbumPayload struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	IsPublic    int    `json:"is_public"`
}

// CreateAlbum 创建相册
func CreateAlbum(c *gin.Context) {
	var payload AlbumPayload
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不正确"})
		return
	}

	userID, _ := c.Get("userID")

	album := models.Album{
		UserID:      userID.(uint),
		Name:        payload.Name,
		Description: payload.Description,
		IsPublic:    payload.IsPublic,
	}

	if err := models.DB.Create(&album).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建相册失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "相册创建成功", "data": album})
}

// GetMyAlbums 获取我的相册列表 (带分页)
func GetMyAlbums(c *gin.Context) {
	userID, _ := c.Get("userID")
	
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	offset := (page - 1) * size

	var albums []models.Album
	var total int64

	query := models.DB.Where("user_id = ?", userID)
	query.Model(&models.Album{}).Count(&total) // 获取总数
	query.Offset(offset).Limit(size).Order("created_at desc").Find(&albums)

	c.JSON(http.StatusOK, gin.H{
		"data":  albums,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// GetPublicAlbums 获取公开广场相册列表 (带分页与创建者信息)
func GetPublicAlbums(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "10"))
	offset := (page - 1) * size

	var albums []models.Album
	var total int64

	query := models.DB.Where("is_public = ?", 1)
	query.Model(&models.Album{}).Count(&total)
	
	// Preload("User") 自动关联 User 表，填充 creator 字段
	query.Preload("User").Offset(offset).Limit(size).Order("created_at desc").Find(&albums)

	c.JSON(http.StatusOK, gin.H{
		"data":  albums,
		"total": total,
		"page":  page,
		"size":  size,
	})
}