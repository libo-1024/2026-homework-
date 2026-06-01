package utils

import (
	"os"
	"time"
	"github.com/golang-jwt/jwt/v5"
)

func getJWTSecret() []byte {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "smart_recruitment_super_secret_key" // 兜底密钥
	}
	return []byte(secret)
}

// CustomClaims 自定义要在 JWT 里携带的私有数据 (Payload)
type CustomClaims struct {
	UserID int64 `json:"user_id"`
	Role   int8  `json:"role"` // 1: HR, 2: 候选人
	jwt.RegisteredClaims // 包含过期时间等标准字段
}

// GenerateToken 签发真实的 JWT
func GenerateToken(userID int64, role int8) (string, error) {
	// 设置 Token 24 小时后过期
	expirationTime := time.Now().Add(24 * time.Hour)

	claims := CustomClaims{
		UserID: userID,
		Role:   role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "logic-grpc-service", // 签发者
		},
	}

	// 使用 HS256 算法生成 token 对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 使用我们的私钥进行最终的签名加密
	return token.SignedString(getJWTSecret())
}