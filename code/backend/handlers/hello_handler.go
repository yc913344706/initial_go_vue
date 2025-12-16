package handlers

import (
	"net/http"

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
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello, World!",
		"status":  "success",
	})
}