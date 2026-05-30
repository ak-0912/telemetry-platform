package ginhttp

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// NewRouter builds the root http.Handler with all routes, middleware, and probes.
func NewRouter(h *TelemetryHandler, ready ReadinessChecker) http.Handler {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	registerHealthRoutes(r, ready)

	registerSwaggerRoutes(r)
	registerTelemetryRoutes(r.Group("/api/v1"), h)
	return r
}

func registerTelemetryRoutes(v1 gin.IRoutes, h *TelemetryHandler) {
	v1.GET("/gpus", h.ListGPUs)
	v1.GET("/gpus/:id/telemetry", h.GetGPUTelemetry)
}
