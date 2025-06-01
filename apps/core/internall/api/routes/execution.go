package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterExecutionRoutes(
	router *gin.RouterGroup,
	handler *handlers.ExecutionHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeyService *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeyService, obs)

	taskExecutions := router.Group("/tasks/:taskId/executions")
	taskExecutions.Use(authMiddleware)
	{
		taskExecutions.GET("", handler.ListExecutionsByTaskHandler)
		taskExecutions.GET("/:executionId", handler.GetExecutionHandler)
	}

	executions := router.Group("/executions")
	executions.Use(authMiddleware)
	{
		executions.GET("", handler.ListRecentExecutionsHandler)
		executions.GET("/:executionId", handler.GetExecutionHandler)
	}
}
