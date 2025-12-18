package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

// Config 应用配置结构体
type Config struct {
	ServerPort string
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	AccessTokenName string
	RefershTokenName string
}

// LoadConfig 加载配置
func LoadConfig() (*Config, error) {
	// 尝试加载.env文件
	CURRENT_ENV := getEnvOrDefault("CURRENT_ENV", "development")
	current_env_file := ".env" + "." + CURRENT_ENV
	err := godotenv.Load(current_env_file)
	if err != nil {
		fmt.Println("Warning: No " + current_env_file + " file found, using system environment variables")
	}
	fmt.Println("Using environment:", current_env_file)

	return &Config{
		ServerPort: 		getEnvOrDefault("SERVER_PORT", "8080"),
		DBHost:     		getEnvOrDefault("DB_HOST", "db_postgres"), // 在Docker环境中指向PostgreSQL容器名
		DBPort:     		getEnvOrDefault("DB_PORT", "5432"),
		DBUser:     		getEnvOrDefault("DB_USER", "postgres"),
		DBPassword: 		getEnvOrDefault("DB_PASSWORD", "Admin@123"),
		DBName:     		getEnvOrDefault("DB_NAME", "initial_go_vue"),
		AccessTokenName:    getEnvOrDefault("ACCESS_TOKEN_NAME", "dev_igv_access_token"),
		RefershTokenName:   getEnvOrDefault("REFRESH_TOKEN_NAME", "dev_igv_refresh_token"),
	}, nil
}

// getEnvOrDefault 获取环境变量，如果不存在则返回默认值
func getEnvOrDefault(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}