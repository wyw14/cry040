package middleware

import (
	"github.com/gin-gonic/gin"
	"strconv"
	"sync/atomic"
)

var counter uint64

func APIGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-ID")
		if requestID == "" {
			requestID = "quality-" + strconv.FormatUint(atomic.AddUint64(&counter, 1), 36)
		}
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("Permissions-Policy", "camera=(), microphone=()")
		c.Next()
	}
}
