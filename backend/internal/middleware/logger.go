package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

// Logger returns a middleware that logs basic request information.
// It logs method, path, client IP, status code, latency and any errors recorded in the context.
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Proceed with the request
		c.Next()

		latency := time.Since(start)
		method := c.Request.Method
		path := c.Request.URL.Path
		clientIP := c.ClientIP()
		status := c.Writer.Status()
		errs := c.Errors.ByType(gin.ErrorTypePrivate).String()

		// Keep the log line compact and human readable
		log.Printf("%s %s | %d | %s | %s | errors=%s",
			method,
			path,
			status,
			latency.String(),
			clientIP,
			errs,
		)
	}
}
