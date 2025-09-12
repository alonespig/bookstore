package middleware

import (
	"net/http"
	"strings"

	jwt "bookstore/JWT"

	"github.com/gin-gonic/gin"
)

//从请求头中获取认证信息

// JWTAuthMiddleware JWT认证中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    -1,
				"message": "请求头中缺少Authorization字段",
			})
			c.Abort()
			return
		}
		//检查 Bearer 前缀
		tokenParts := strings.SplitN(authHeader, " ", 2)
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    -1,
				"message": "Authorization 格式错误",
			})
			c.Abort()
			return
		}

		tokenString := tokenParts[1]

		//解析并验证token
		claims, err := jwt.ParseToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    -1,
				"message": "无效的token",
				"error":   err.Error(),
			})
			c.Abort()
			return
		}

		//检查token类型，只允许access token 访问 API
		if claims.TokenType != "access" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code":    -1,
				"message": "token 类型错误",
			})
			c.Abort()
			return
		}

		//将用户信息存储在上下文中
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)

		//继续处理请求
		c.Next()
	}
}
