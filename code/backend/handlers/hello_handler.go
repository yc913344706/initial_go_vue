package handlers

import (
	"vibe-backend/utils"

	"github.com/gin-gonic/gin"
)

// HelloHandler godoc
// @Summary Say hello
// @Description Returns a simple hello world message
// @Tags hello
// @Accept json
// @Produce json
// @Success 200 {object} map[string]string
// @Router /hello [get]
func HelloHandler(c *gin.Context) {
	utils.SuccessResponse(c, gin.H{
		"message": "Hello, World!",
		"status":  "success",
	}, "success")
}