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
	RegisterAuthService(container)
	RegisterServices(container)
	RegisterHandlers(container)
	RegisterQueueProvider(container)
	RegisterWorkers(container)

	return container
}
