package utils

import "github.com/gin-gonic/gin"

func ResponseCreator(c *gin.Context, status int, message string, success bool, data interface{}) {
	c.JSON(status, gin.H{
		"message": message,
		"data":    data,
		"success": success,
	})
}

func ErrorCreator(c *gin.Context, status int, message string, success bool, errors interface{}) {
	c.JSON(status, gin.H{
		"message": message,
		"errors":  errors,
		"success": success,
	})
}
