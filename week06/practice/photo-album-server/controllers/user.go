package controllers

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"photo-album-server/models"
	"photo-album-server/utils"

	"github.com/gin-gonic/gin"
)

// Register 账号注册
func Register(c *gin.Context) {
	username := c.PostForm("username")
	password := c.PostForm("password")
	file, err := c.FormFile("avatar")

	if username == "" || password == "" || err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名、密码或头像不可为空"})
		return
	}

	// 校验文件格式
	ext := strings.ToLower(filepath.Ext(file.Filename))
	if ext != ".jpg" && ext != ".png" && ext != ".jpeg" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "仅支持 jpg/png 格式图片"})
		return
	}

	// 校验文件大小 (限制 5MB = 5 * 1024 * 1024 bytes)
	if file.Size > 5<<20 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "头像大小不能超过 5MB"})
		return
	}

	// 防重名：时间戳纳秒 + 扩展名
	newFileName := fmt.Sprintf("%d%s", time.Now().UnixNano(), ext)
	uploadDir := "uploads/avatar"
	os.MkdirAll(uploadDir, os.ModePerm)
	savePath := filepath.Join(uploadDir, newFileName)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "头像保存失败"})
		return
	}

	hashedPwd, _ := utils.HashPassword(password)
	user := models.User{
		Username:  username,
		Password:  hashedPwd,
		AvatarUrl: "/" + filepath.ToSlash(savePath), // 转为 URL 友好的相对路径
	}

	if err := models.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户名已被注册"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "注册成功", "data": user})
}

// LoginPayload 登录请求结构
type LoginPayload struct {
	Username string `json:"username" form:"username" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

// Login 账号登录
func Login(c *gin.Context) {
	var payload LoginPayload
	if err := c.ShouldBind(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误或缺失"})
		return
	}

	var user models.User
	if err := models.DB.Where("username = ?", payload.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	if !utils.CheckPassword(payload.Password, user.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Token生成失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "登录成功",
		"token":   token,
		"user":    user,
	})
}