package container

var (
	globalContainer *ServiceContainer
)


func SetGlobalContainer(container *ServiceContainer) {
	globalContainer = container
}


func GetGlobalContainer() *ServiceContainer {
	return globalContainer
}
