package container

import (
	"context"
	"time"

	auth "github.com/dopeCape/merger/internall/adapters/auth"
	"github.com/dopeCape/merger/internall/adapters/observibility"
	"github.com/dopeCape/merger/internall/adapters/queue"
	"github.com/dopeCape/merger/internall/adapters/repository"
	"github.com/dopeCape/merger/internall/adapters/services"
	utils "github.com/dopeCape/merger/internall/adapters/utils"
	"github.com/dopeCape/merger/internall/api/handlers"
	"github.com/dopeCape/merger/internall/pkg/db"
	"go.uber.org/dig"
)

func RegisterConfigs(c *dig.Container) {
	c.Provide(func() observibility.ObservibilityOpts {
		//TODO:FIX this
		return observibility.ObservibilityOpts{
			IsProduction: false,
			Ip:           "",
			Service:      "",
		}
	})
	c.Provide(func() context.Context {
		return context.Background()
	})

	c.Provide(func() queue.AsynqCronManagerOpts {
		return queue.AsynqCronManagerOpts{
			SyncInterval: 30,
		}

	})

	//TODO: move opts to env.
	c.Provide(func() auth.GoPkgzAuthenticationOpts {
		return auth.GoPkgzAuthenticationOpts{
			JWTSecret:          "test123123",
			TokenDuration:      time.Hour * 24,
			CookieDuration:     time.Hour * 1,
			Issuer:             "merger",
			RootURL:            "http://localhost:8080",
			EnablePasswordAuth: true,
		}
	})
}
func RegisterObservability(c *dig.Container) {
	c.Provide(observibility.NewObservability)
}
func RegisterRepositories(c *dig.Container) {
	c.Provide(db.GetDB)
	c.Provide(repository.NewRepository)
}

func RegisterQueueProvider(c *dig.Container) {
	c.Provide(queue.NewAsynqCronManager)
	c.Provide(queue.NewAsynqQueueManager)

}

func RegisterServices(c *dig.Container) {
	c.Provide(services.NewUserService)
	c.Provide(services.NewAPIKeyService)
	c.Provide(services.NewProjectService)
	c.Provide(services.NewEnvironmentService)
	c.Provide(services.NewQueueService)
	c.Provide(services.NewTaskService)
}

func RegisterHandlers(c *dig.Container) {
	c.Provide(handlers.NewUserHandler)
	c.Provide(handlers.NewAPIKeyHandler)
	c.Provide(handlers.NewProjectHandler)
	c.Provide(handlers.NewEnvironmentHandler)
	c.Provide(handlers.NewQueueHandler)
	c.Provide(handlers.NewTaskHandler)
}

func RegisterUtils(c *dig.Container) {
	c.Provide(utils.NewSHA256Provider)
}

func RegisterAuthService(c *dig.Container) {
	c.Provide(auth.NewGoPkgzAuthentication)
}
