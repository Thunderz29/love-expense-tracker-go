package middleware

import (
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func LoggingMiddleware() gin.HandlerFunc {

	return func(c *gin.Context) {

		start := time.Now()

		c.Next()

		fmt.Printf(
			"%s | %d | %s | %s\n",
			time.Now().Format("2006-01-02 15:04:05"),
			c.Writer.Status(),
			c.Request.Method,
			c.Request.URL.Path,
		)

		fmt.Println("Duration:", time.Since(start))
	}
}
