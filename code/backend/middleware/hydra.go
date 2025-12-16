package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	hydra "github.com/ory/hydra-client-go/v2"
)

// HydraMiddleware Hydra token验证中间件
type HydraMiddleware struct {
	adminClient *hydra.APIClient
}

// NewHydraMiddleware 创建新的Hydra中间件实例
func NewHydraMiddleware(adminURL string) *HydraMiddleware {
	// 配置Hydra管理API客户端
	configuration := hydra.NewConfiguration()
	configuration.Servers = []hydra.ServerConfiguration{
		{
			URL: adminURL, // Hydra admin API地址
		},
	}

	adminClient := hydra.NewAPIClient(configuration)

	return &HydraMiddleware{
		adminClient: adminClient,
	}
}

// ValidateToken 验证Hydra签发的token
func (hm *HydraMiddleware) ValidateToken() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		// 检查是否是Bearer token
		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization header format"})
			c.Abort()
			return
		}

		token := tokenParts[1]

		// 使用Hydra introspect API验证token
		result, _, err := hm.adminClient.OAuth2API.IntrospectOAuth2Token(context.Background()).Token(token).Execute()
		if err != nil {
			log.Printf("Error introspecting token: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// 检查token是否有效
		if !result.GetActive() {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is not active"})
			c.Abort()
			return
		}

		// 将用户信息添加到上下文中
		c.Set("user_id", result.GetSub())
		c.Set("scope", result.GetScope())

		// 继续处理请求
		c.Next()
	}
}

// ValidateTokenFromCookie 验证从Cookie中获取的token
func (hm *HydraMiddleware) ValidateTokenFromCookie(cookieName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, err := c.Cookie(cookieName)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token cookie not found"})
			c.Abort()
			return
		}

		// 使用Hydra introspect API验证token
		result, _, err := hm.adminClient.OAuth2API.IntrospectOAuth2Token(context.Background()).Token(token).Execute()
		if err != nil {
			log.Printf("Error introspecting token: %v", err)
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// 检查token是否有效
		if !result.GetActive() {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token is not active"})
			c.Abort()
			return
		}

		// 将用户信息添加到上下文中
		c.Set("user_id", result.GetSub())
		c.Set("scope", result.GetScope())

		// 继续处理请求
		c.Next()
	}
}