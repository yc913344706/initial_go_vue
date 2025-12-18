package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response 统一响应结构
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Msg     string      `json:"msg"`
	Code    interface{} `json:"code"` // 保持与前端API的一致性，code可以是数字
}

// SuccessResponse 成功响应
func SuccessResponse(c *gin.Context, data interface{}, msg string) {
	response := Response{
		Success: true,
		Data:    data,
		Msg:     msg,
		Code:    0, // 成功时code为0
	}
	c.JSON(http.StatusOK, response)
}

// SuccessResponseWithCode 成功响应（自定义code）
func SuccessResponseWithCode(c *gin.Context, code interface{}, data interface{}, msg string) {
	response := Response{
		Success: true,
		Data:    data,
		Msg:     msg,
		Code:    code,
	}
	c.JSON(http.StatusOK, response)
}

// ErrorResponse 错误响应
func ErrorResponse(c *gin.Context, code interface{}, data interface{}, msg string) {
	response := Response{
		Success: false,
		Data:    data,
		Msg:     msg,
		Code:    code,
	}
	// 根据错误码决定HTTP状态码
	httpCode := http.StatusOK // 默认200，前端可能期望业务错误也是200
	if codeFloat, ok := code.(float64); ok {
		if codeFloat >= 400 {
			httpCode = int(codeFloat)
		}
	} else if codeInt, ok := code.(int); ok {
		if codeInt >= 400 {
			httpCode = codeInt
		}
	}
	c.JSON(httpCode, response)
}

// ErrorResponseWithHTTPCode 错误响应（自定义HTTP状态码）
func ErrorResponseWithHTTPCode(c *gin.Context, httpCode int, code interface{}, data interface{}, msg string) {
	response := Response{
		Success: false,
		Data:    data,
		Msg:     msg,
		Code:    code,
	}
	c.JSON(httpCode, response)
}