package routing

import (
	"net/http"
	"os"

	httpSwagger "github.com/swaggo/http-swagger"

	"base/handlers"
	"base/modules/context"
)

func mountSystemRoutes(r *Route) {
	r.Clear()
	r.Get("/swagger/*any", wrapHttp(httpSwagger.Handler(
		httpSwagger.URL("/docs/swagger.json"),
		httpSwagger.DocExpansion("none"),
	)))
	r.Get("/docs/swagger.json", func(ctx *context.ApiContext) {
		data, err := os.ReadFile("docs/swagger.json")
		if err != nil {
			ctx.ApiError(http.StatusInternalServerError, "Failed to read Swagger JSON")
			return
		}
		ctx.String(http.StatusOK, string(data))
	})

	r.Get("/health", handlers.HealthCheck)
	r.Get("/health/ready", handlers.ReadinessCheck)
	r.Get("/health/live", handlers.LivenessCheck)
}
