package routes

import (
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterUserRoutes(
	router *gin.RouterGroup,
	handler *handlers.UserHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
) {
	authMiddleware := middlewares.JWTOnlyMiddleware(authService, obs)

	userGroup := router.Group("/user")
	userGroup.Use(authMiddleware)
	{
		userGroup.GET("/me", handler.HandleMe)
	}
}
