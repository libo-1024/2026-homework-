package middlewares

import (
	"net/http"
	"strings"

	"photo-album-server/utils"

	"github.com/gin-gonic/gin"
)

// JWTAuth 统一鉴权拦截器
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未登录或未提供Bearer Token"})
			c.Abort()
			return
		}

		tokenStr := authHeader[7:]
		claims, err := utils.ParseToken(tokenStr)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token无效或已过期"})
			c.Abort()
			return
		}

		// 传递用户ID到上下文中
		c.Set("userID", claims.UserID)
		c.Next()
	}
}