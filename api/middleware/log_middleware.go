package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

// LogMiddleware logs only request metadata, including in development.
func LogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("http request", "method", c.Request.Method, "route", c.FullPath(),
			"status", c.Writer.Status(), "duration", time.Since(start))
	}
}
