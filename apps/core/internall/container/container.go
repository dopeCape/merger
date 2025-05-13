package container

import (
	"go.uber.org/dig"
)

func BuildContainer() *dig.Container {
	container := dig.New()
	RegisterConfigs(container)
	RegisterUtils(container)
	RegisterObservability(container)
	RegisterRepositories(container)
	RegisterQueueProvider(container)
	RegisterServices(container)
	RegisterHandlers(container)
	RegisterAuthService(container)

	return container
}
