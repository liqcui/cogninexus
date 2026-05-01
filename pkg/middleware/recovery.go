package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/liqcui/cogninexus/pkg/errors"
	"github.com/liqcui/cogninexus/pkg/logger"
)

// RecoveryMiddleware creates a panic recovery middleware
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
					zap.String("stack", string(debug.Stack())),
				)

				// Return error response
				appErr := errors.Internal(fmt.Sprintf("internal server error: %v", err), nil)
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": gin.H{
						"code":    appErr.Code,
						"message": "An internal error occurred",
					},
				})

				c.Abort()
			}
		}()

		c.Next()
	}
}
