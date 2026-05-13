package utils

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// JWTAuthMiddleware 验证 Token 的中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头获取 Authorization 字段
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "请求头中缺少 Authorization"})
			c.Abort() // 拦截请求，不再往下执行
			return
		}

		// 2. 按照 "Bearer <token>" 格式分离出 token
		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token 格式错误，必须为 Bearer <token>"})
			c.Abort()
			return
		}

		tokenString := parts[1]
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "fallback_secret_key"
		}

		// 3. 解析并校验 Token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("未知的签名方法")
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的或已过期的 Token"})
			c.Abort()
			return
		}

		// 4. 将提取出的 user_id 存入 Gin 上下文 (相当于 req.user = id)
		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// jwt 解析出来的数字默认是 float64，需要转换一下
			userID := uint(claims["user_id"].(float64))
			c.Set("userID", userID) 
			c.Next() // 放行，继续执行后续的 Handler
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无法解析 Token 载荷"})
			c.Abort()
			return
		}
	}
}