package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterQueueRoutes(
	router *gin.RouterGroup,
	handler *handlers.QueueHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeyService *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeyService, obs)

	environmentQueues := router.Group("/environments/:environmentId/queues")
	environmentQueues.Use(authMiddleware)
	{
		environmentQueues.GET("", handler.ListQueuesHandler)
		environmentQueues.POST("", handler.CreateQueueHandler)
		environmentQueues.GET("/:queueId", handler.GetQueueHandler)
		environmentQueues.PUT("/:queueId", handler.UpdateQueueHandler)
		environmentQueues.DELETE("/:queueId", handler.DeleteQueueHandler)
	}

	queues := router.Group("/queues")
	queues.Use(authMiddleware)
	{
		queues.GET("/:queueId", handler.GetQueueHandler)
		queues.PUT("/:queueId", handler.UpdateQueueHandler)
		queues.DELETE("/:queueId", handler.DeleteQueueHandler)
	}
}
