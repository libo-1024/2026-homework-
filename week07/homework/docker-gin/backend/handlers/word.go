package handlers

import (
	"backend/models"
	"backend/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// 1. 智能查询单词
func QueryWord(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		word := c.Query("word")
		provider := c.Query("ai_provider") // e.g., "deepseek"
		userID := c.MustGet("userID").(uint) // 从中间件取 user_id

		if word == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "单词不能为空"})
			return
		}

		// 逻辑 i, ii: 检查数据库是否已保存
		var existingWord models.Word
		if err := db.Where("user_id = ? AND word = ?", userID, word).First(&existingWord).Error; err == nil {
			// 数据库里有，直接返回
			c.JSON(http.StatusOK, existingWord)
			return
		}

		// 逻辑 iii, iv: 数据库没有，调用 AI
		aiResult, err := services.FetchWordFromAI(word, provider)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "调用 AI 失败: " + err.Error()})
			return
		}

		// 逻辑 v: 将 AI 结果直接返回给前端，但不保存到数据库
		c.JSON(http.StatusOK, gin.H{
			"word":        word,
			"definition":  aiResult.Definition,
			"examples":    aiResult.Examples,
			"ai_provider": provider,
		})
	}
}

// 2. 手动保存单词
func SaveWord(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.MustGet("userID").(uint)
		var input models.Word // 复用结构体接收 JSON

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "参数格式错误"})
			return
		}

		input.UserID = userID // 强制绑定当前登录用户！防止越权
		input.ID = 0          // 确保是新增

		if err := db.Create(&input).Error; err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "保存失败"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "保存成功", "data": input})
	}
}

// 3. 获取单词列表 (分页)
func ListWords(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.MustGet("userID").(uint)
		
		// 接收分页参数，默认 page=1, size=10
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))
		
		// 计算 Offset (在 SQL 里的偏移量)
		offset := (page - 1) * pageSize

		var words []models.Word
		var total int64

		// 查总数 (用于前端分页器)
		db.Model(&models.Word{}).Where("user_id = ?", userID).Count(&total)

		// 查数据，使用 Offset 和 Limit
		db.Where("user_id = ?", userID).Order("created_at DESC").Offset(offset).Limit(pageSize).Find(&words)

		c.JSON(http.StatusOK, gin.H{
			"total":     total,
			"page":      page,
			"page_size": pageSize,
			"data":      words,
		})
	}
}

// 4. 删除单词 (软删除)
func DeleteWord(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.MustGet("userID").(uint)
		wordID := c.Param("id") // 从 URL 路径获取 /api/words/:id

		// GORM 只要检测到模型有 DeletedAt 字段，这里的 Delete 会自动变成 UPDATE deleted_at = NOW()
		result := db.Where("id = ? AND user_id = ?", wordID, userID).Delete(&models.Word{})
		
		if result.RowsAffected == 0 {
			c.JSON(http.StatusNotFound, gin.H{"error": "记录不存在或无权限"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
	}
}