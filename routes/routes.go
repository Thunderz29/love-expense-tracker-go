package routes

import (
	"love-expense-tracker-go/internal/handler"
	"love-expense-tracker-go/internal/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(router *gin.Engine) {

	api := router.Group("/api")

	{
		api.POST("/register", handler.Register)
		api.POST("/login", handler.Login)
	}

	protected := api.Group("/")

	protected.Use(middleware.AuthMiddleware())

	{
		protected.POST("/expenses", handler.CreateExpense)
		protected.GET("/expenses", handler.GetExpenses)
		protected.PUT("/expenses/:id", handler.UpdateExpense)
		protected.DELETE("/expenses/:id", handler.DeleteExpense)
		protected.GET("/summary", handler.GetSummary)
		protected.GET("/analytics", handler.GetAnalytics)
	}

	router.GET("/ping", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"message": "pong",
		})

	})

	router.GET("/health", func(c *gin.Context) {

		c.JSON(200, gin.H{
			"status": "ok",
		})
	})
}
