package metrics

import "github.com/gin-gonic/gin"

func Register(r *gin.Engine) {
	// simple health + placeholder for Prometheus metrics endpoint
	r.GET("/metrics", func(c *gin.Context) {
		c.String(200, "metrics not configured")
	})
}
