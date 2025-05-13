package routes

import (
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func RegisterTaskRoutes(
	router *gin.RouterGroup,
	handler *handlers.TaskHandler,
	obs *observibility.Observibility,
	authService auth.Authentication,
	apikeyService *services.APIKeyService,
) {
	authMiddleware := middlewares.CombinedAuthMiddleware(authService, apikeyService, obs)

	// Routes under queues
	queueTasks := router.Group("/queues/:queueId/tasks")
	queueTasks.Use(authMiddleware)
	{
		queueTasks.GET("", handler.ListTasksHandler)
		queueTasks.POST("", handler.CreateTaskHandler)
		queueTasks.GET("/:taskId", handler.GetTaskHandler)
		queueTasks.PUT("/:taskId", handler.UpdateTaskHandler)
		queueTasks.DELETE("/:taskId", handler.DeleteTaskHandler)
		queueTasks.POST("/:taskId/run", handler.RunTaskNowHandler)
	}

	// Direct task routes
	tasks := router.Group("/tasks")
	tasks.Use(authMiddleware)
	{
		tasks.GET("", handler.ListTasksHandler)
		tasks.GET("/:taskId", handler.GetTaskHandler)
		tasks.PUT("/:taskId", handler.UpdateTaskHandler)
		tasks.DELETE("/:taskId", handler.DeleteTaskHandler)
		tasks.POST("/:taskId/run", handler.RunTaskNowHandler)
	}

	// Cron task routes
	crons := router.Group("/crons")
	crons.Use(authMiddleware)
	{
		crons.GET("", handler.ListCronTasksHandler)
		crons.GET("/:taskId", handler.GetTaskHandler) // Reuse the get task handler
		crons.PUT("/:taskId", handler.UpdateCronTaskHandler)
		crons.DELETE("/:taskId", handler.DeleteCronTaskHandler)
	}
}
