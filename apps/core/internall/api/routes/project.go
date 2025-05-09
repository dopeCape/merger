package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterProjectRoutes(
	router *gin.RouterGroup,
	handler *handlers.ProjectHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeySerivice *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeySerivice, obs)
	projectGroup := router.Group("/projects")
	projectGroup.Use(authMiddleware)
	{
		projectGroup.POST("", handler.CreateProjectHandler)

		projectGroup.GET("", handler.ListProjectsHandler)

		projectGroup.GET("/details/:id", handler.GetProjectHandler)
	}
}
