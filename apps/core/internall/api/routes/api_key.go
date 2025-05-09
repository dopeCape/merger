package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterAPIKeyRoutes(
	router *gin.RouterGroup,
	handler *handlers.APIKeyHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeySerivice *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeySerivice, obs)
	apiKeyGroup := router.Group("/api-keys")
	apiKeyGroup.Use(authMiddleware)
	{
		apiKeyGroup.POST("", handler.CreateAPIKey)

		apiKeyGroup.GET("", handler.ListAPIKeys)

		apiKeyGroup.GET("/:id", handler.GetAPIKeyDetails)

		apiKeyGroup.DELETE("/:id", handler.RevokeAPIKey)
	}
}
