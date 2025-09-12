package jwt

import (
	"bookstore/global"
	"context"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// JWT 签名密钥
// 警告：生产环境中应该从环境变量或配置文件中读取，不应硬编码
var jwtSecret = []byte("your_secret_key")

// Token 过期时间常量
const (
	AccessTokenExpire  = 2 * time.Hour      // 访问令牌有效期：2小时
	RefreshTokenExpire = 7 * 24 * time.Hour // 刷新令牌有效期：7天
)

// Claims JWT 载荷结构体，包含用户信息和标准声明
type Claims struct {
	UserID               uint   `json:"user_id"`    // 用户ID
	Username             string `json:"name"`       // 用户名
	TokenType            string `json:"token_type"` // 令牌类型：access 或 refresh
	jwt.RegisteredClaims        // JWT 标准声明（过期时间、签发时间等）
}

// TokenResponse 返回给客户端的令牌响应结构体
type TokenResponse struct {
	AccessToken  string `json:"access_token"`  // 访问令牌
	RefreshToken string `json:"refresh_token"` // 刷新令牌
	ExpiresIn    int64  `json:"expires_in"`    // 访问令牌过期时间（秒）
}

// GenerateTokensPair 生成访问令牌和刷新令牌对
func GenerateTokensPair(userID uint, username string) (*TokenResponse, error) {
	// 创建访问令牌 (Access Token) 的载荷
	accessClaims := &Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "access", // 标记为访问令牌
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(AccessTokenExpire)), // 设置过期时间
			IssuedAt:  jwt.NewNumericDate(time.Now()),                        // 签发时间
			NotBefore: jwt.NewNumericDate(time.Now()),                        // 生效时间
		},
	}

	// 创建刷新令牌 (Refresh Token) 的载荷
	refreshClaims := &Claims{
		UserID:    userID,
		Username:  username,
		TokenType: "refresh", // 标记为刷新令牌
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(RefreshTokenExpire)), // 设置更长的过期时间
		},
	}

	// 使用 HS256 签名算法和密钥生成访问令牌字符串
	accessTokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).SignedString(jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("创建 access token 失败: %w", err)
	}

	// 生成刷新令牌字符串
	refreshTokenString, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).SignedString(jwtSecret)
	if err != nil {
		return nil, fmt.Errorf("创建 refresh token 失败: %w", err)
	}

	// 将生成的令牌存储到 Redis 中，用于后续的验证
	if err := StoreTokenInRedis(userID, accessTokenString, refreshTokenString); err != nil {
		return nil, err
	}

	// 返回令牌对和过期信息
	return &TokenResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
		ExpiresIn:    int64(AccessTokenExpire / time.Second), // 返回以秒为单位的过期时间
	}, nil
}

// StoreTokenInRedis 将令牌存储到 Redis 中
func StoreTokenInRedis(userID uint, accessToken, refreshToken string) error {
	ctx := context.Background()
	userKey := fmt.Sprintf("user_token:%d", userID)

	// 使用 Redis Hash 来存储同一个用户的不同令牌信息
	// 注意：HMSet 在新版本的 redis/go 库中可能被标记为已弃用，可改用 HSet
	err := global.RedisClient.HMSet(ctx, userKey, map[string]interface{}{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
		"created_at":    time.Now().Unix(),
	}).Err()

	if err != nil {
		return fmt.Errorf("redis HMSet 失败: %w", err)
	}

	// 为整个 Hash 设置过期时间，应与刷新令牌的有效期保持一致
	return global.RedisClient.Expire(ctx, userKey, RefreshTokenExpire).Err()
}

// IsTokenValidInRedis 检查令牌在 Redis 中是否有效
// 这主要用于验证提交的令牌是否是最后签发的那个，防止令牌泄露风险
func IsTokenValidInRedis(userID uint, token string, tokenType string) bool {
	ctx := context.Background()
	userKey := fmt.Sprintf("user_token:%d", userID)

	var redisToken string
	var err error

	// 根据令牌类型，从 Redis Hash 中获取对应的令牌
	if tokenType == "access" {
		redisToken, err = global.RedisClient.HGet(ctx, userKey, "access_token").Result()
	} else {
		redisToken, err = global.RedisClient.HGet(ctx, userKey, "refresh_token").Result()
	}

	// 如果获取失败（例如 key 不存在或 Redis 出错），则认为无效
	if err != nil {
		return false
	}

	// 比较提交的令牌和 Redis 中存储的令牌是否一致
	return redisToken == token
}

// ParseToken 解析 JWT 字符串，返回包含用户信息的 Claims
func ParseToken(tokenString string) (*Claims, error) {
	// 使用密钥解析和验证 token
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		// 确保签名算法是 HS256
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("未预期的签名算法: %v", token.Header["alg"])
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, fmt.Errorf("token 解析失败: %w", err)
	}

	// 检查 token 是否有效，并获取载荷信息
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		// 二次确认：检查该 token 是否存在于 Redis 中
		if !IsTokenValidInRedis(claims.UserID, tokenString, claims.TokenType) {
			return nil, fmt.Errorf("token 已失效或被替换") // Token may have been logged out or superseded
		}
		return claims, nil
	}

	return nil, fmt.Errorf("invalid token")
}

func RevokeUserTokens(userID uint) error {
	ctx := context.Background()
	userKey := fmt.Sprintf("user_token:%d", userID)

	// 删除 Redis 中存储的用户令牌信息
	return global.RedisClient.Del(ctx, userKey).Err()
}
