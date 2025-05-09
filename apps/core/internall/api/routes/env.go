package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterEnvironmentRoutes(
	router *gin.RouterGroup,
	handler *handlers.EnvironmentHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeyService *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeyService, obs)
	projectEnvironments := router.Group("/projects/:projectId/environments")
	projectEnvironments.Use(authMiddleware)
	{
		projectEnvironments.GET("", handler.ListEnvironmentsHandler)

		projectEnvironments.POST("", handler.CreateEnvironmentHandler)

		projectEnvironments.GET("/:environmentId", handler.GetEnvironmentHandler)

		projectEnvironments.PUT("/:environmentId", handler.UpdateEnvironmentHandler)

		projectEnvironments.DELETE("/:environmentId", handler.DeleteEnvironmentHandler)
	}

	environments := router.Group("/environments")
	environments.Use(authMiddleware)
	{
		environments.GET("/:environmentId", handler.GetEnvironmentHandler)

		environments.PUT("/:environmentId", handler.UpdateEnvironmentHandler)

		environments.DELETE("/:environmentId", handler.DeleteEnvironmentHandler)
	}
}
