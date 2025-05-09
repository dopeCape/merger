package routes

import (
	utils "github.com/dopeCape/merger/internall/api/utils"
	"github.com/gin-gonic/gin"
)

func RegisterHealthCheckRoutes(r *gin.RouterGroup) {
	r.GET("/health", func(c *gin.Context) {
		utils.ResponseCreator(c, 200, "healthy", true, nil)
	})
}
