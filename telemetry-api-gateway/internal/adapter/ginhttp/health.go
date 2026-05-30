package ginhttp

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ReadinessChecker verifies dependencies required to serve traffic (e.g. Postgres).
type ReadinessChecker interface {
	Ping(ctx context.Context) error
}

func registerHealthRoutes(r gin.IRoutes, ready ReadinessChecker) {
	live := func(c *gin.Context) { c.Status(http.StatusNoContent) }
	r.GET("/health/live", live)
	r.GET("/healthz", live) // backward compatible alias

	r.GET("/health/ready", func(c *gin.Context) {
		if ready != nil {
			if err := ready.Ping(c.Request.Context()); err != nil {
				c.JSON(http.StatusServiceUnavailable, gin.H{"error": "database unavailable"})
				return
			}
		}
		c.Status(http.StatusNoContent)
	})
}
