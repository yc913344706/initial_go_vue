package routes

import (
	"os"

	"github.com/gin-gonic/gin"

	"vibe-backend/handlers"
)

// SetupRoutes 设置所有路由
func SetupRoutes(r *gin.Engine) {
	// 初始化Hydra服务
	hydraAdminURL := os.Getenv("HYDRA_ADMIN_URL")
	if hydraAdminURL == "" {
		hydraAdminURL = "http://hydra:4445" // 默认Hydra管理API地址
	}
	handlers.InitializeHydraService(hydraAdminURL)

	// API版本化路由组
	v1 := r.Group("/api/v1")
	{
		// Hello World 示例
		v1.GET("/hello", handlers.HelloHandler)

		// 用户相关路由
		v1.GET("/users", handlers.GetUsers)
		v1.GET("/users/:id", handlers.GetUser)
		v1.GET("/users/uuid/:uuid", handlers.GetUserByUUID) // 添加UUID路由
		v1.POST("/users", handlers.CreateUser)
		v1.PUT("/users/:id", handlers.UpdateUser)
		v1.DELETE("/users/:id", handlers.DeleteUser)

		// 认证相关路由
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/login/", handlers.StandardLoginHandler)
			authGroup.POST("/refresh-token/", handlers.RefreshTokenHandler)
			authGroup.POST("/logout/", handlers.AuthLogoutHandler)
			authGroup.GET("/get-async-routes/", handlers.GetAsyncRoutesHandler)
			authGroup.GET("/info/", handlers.GetAuthInfo)
		}

		// Hydra认证回调路由
		hydraGroup := v1.Group("/hydra")
		{
			// Hydra登录回调
			hydraGroup.GET("/login/:challenge", handlers.LoginHandler)
			hydraGroup.POST("/login/:challenge", handlers.LoginHandler)

			// Hydra授权同意回调
			hydraGroup.GET("/consent/:challenge", handlers.ConsentHandler)
			hydraGroup.POST("/consent/:challenge", handlers.ConsentHandler)

			// Hydra登出回调
			hydraGroup.GET("/logout", handlers.LogoutHandler)
			hydraGroup.POST("/logout", handlers.LogoutHandler)

			// Hydra token验证接口
			hydraGroup.POST("/verify-token", handlers.VerifyTokenHandler)

			// Hydra客户端管理接口（仅用于开发/管理目的）
			hydraGroup.POST("/clients", handlers.CreateHydraClient)
		}
	}

}