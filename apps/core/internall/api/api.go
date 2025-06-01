package api

import (
	"fmt"

	auth_adapter "github.com/dopeCape/merger/internall/adapters/auth"
	"github.com/dopeCape/merger/internall/adapters/services"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/api/middlewares"
	"github.com/dopeCape/merger/internall/api/routes"
	"github.com/dopeCape/merger/internall/container"
	"github.com/dopeCape/merger/internall/ports/auth"
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

type Environmet int

const (
	DEVELOPMENT Environmet = iota
	PRODUCTION
)

var (
	R *gin.Engine
)

type ServerOpts struct {
	Port int
	Env  Environmet
}

func StartServer(opts ServerOpts) {
	if opts.Env == PRODUCTION {
		gin.SetMode(gin.ReleaseMode)
	}
	R = gin.Default()
	RegisterRoutes()
	R.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"message": "Route not found"})
	})
	R.Run(fmt.Sprintf(":%d", opts.Port))
}

func GetServer() *gin.Engine {
	return R
}

type SecretFunc func(id string) (string, error)

func RegisterRoutes() {
	if R == nil {
		panic("Server not initalized")
	}
	container := container.BuildContainer()
	group := R.Group("/api/v1")

	err := container.Invoke(func(
		userHandler *handlers.UserHandler,
		apikeyHandler *handlers.APIKeyHandler,
		projectHandler *handlers.ProjectHandler,
		obs *observibility.Observibility,
		userService *services.UserService,
		authService auth.Authentication,
		opts auth_adapter.GoPkgzAuthenticationOpts,
		apikeyService *services.APIKeyService,
		environmentHandler *handlers.EnvironmentHandler,
		queuHandler *handlers.QueueHandler,
		taskHandler *handlers.TaskHandler,
		executionHandler *handlers.ExecutionHandler,
	) {
		group.Use(middlewares.TracingMiddleware(obs))
		routes.RegisterHealthCheckRoutes(group)
		routes.RegisterUserRoutes(group, userHandler, obs, authService)
		routes.RegisterAuthRoutes(group, authService, userHandler)
		routes.RegisterAPIKeyRoutes(group, apikeyHandler, obs, authService, apikeyService)
		routes.RegisterProjectRoutes(group, projectHandler, obs, authService, apikeyService)
		routes.RegisterEnvironmentRoutes(group, environmentHandler, obs, authService, apikeyService)
		routes.RegisterQueueRoutes(group, queuHandler, obs, authService, apikeyService)
		routes.RegisterTaskRoutes(group, taskHandler, obs, authService, apikeyService)
		routes.RegisterExecutionRoutes(group, executionHandler, obs, authService, apikeyService)
	})

	if err != nil {
		panic(err)
	}
}
