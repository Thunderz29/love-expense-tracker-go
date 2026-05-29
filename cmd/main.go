package main

import (
	"love-expense-tracker-go/config"
	"love-expense-tracker-go/internal/middleware"
	"love-expense-tracker-go/internal/model"
	"love-expense-tracker-go/routes"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	config.DB.AutoMigrate(
		&model.User{},
		&model.Expense{},
	)

	router := gin.Default()

	router.Use(middleware.LoggingMiddleware())

	routes.SetupRoutes(router)

	port := os.Getenv("APP_PORT")

	router.Run(":" + port)
}
