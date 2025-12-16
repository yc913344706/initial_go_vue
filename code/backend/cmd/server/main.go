package main

import (
	"log"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"vibe-backend/config"
	"vibe-backend/internal/database"
	_ "vibe-backend/docs"
	"vibe-backend/routes"
)

// @title Vibe API
// @version 1.0
// @description This is a sample server for Vibe application.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	// 加载配置
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	// 初始化数据库连接
	if err := database.InitDB(cfg); err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer database.CloseDB()

	r := gin.Default()

	// 注册路由
	routes.SetupRoutes(r)

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	serverAddr := ":" + cfg.ServerPort
	log.Printf("Server starting on %s", serverAddr)
	if err := r.Run(serverAddr); err != nil {
		log.Fatal("Failed to run server:", err)
	}
}