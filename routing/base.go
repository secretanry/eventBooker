package routing

import (
	"github.com/wb-go/wbf/ginext"

	"base/container"
	"base/routing/middlewares"
)

func Mount(e *ginext.Engine, serviceContainer *container.ServiceContainer) {
	e.Use(middlewares.ApiContextMiddleware())
	r := NewRoute(e)
	r.Use(middlewares.MonitoringMiddleware())


	mountSystemRoutes(r)
	setupEventRoutes(r, serviceContainer)
	setupBookingRoutes(r, serviceContainer)
}
