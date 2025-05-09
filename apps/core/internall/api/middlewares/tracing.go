package middlewares

import (
	"github.com/dopeCape/merger/internall/ports/observibility"
	"github.com/gin-gonic/gin"
)

func TracingMiddleware(obs *observibility.Observibility) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, span := obs.Tracing.AddRequestDataToContext(c.Request)
		defer span.End()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
