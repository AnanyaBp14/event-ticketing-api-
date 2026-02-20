package main

import (
	"event-ticketing-api/internal/config"
	"event-ticketing-api/internal/handlers"
	"event-ticketing-api/internal/models"

	"github.com/gin-gonic/gin"
)

func main() {

	config.ConnectDatabase()

	config.DB.AutoMigrate(&models.User{}, &models.Event{}, &models.Registration{})

	r := gin.Default()

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Server is running"})
	})

	r.POST("/events", handlers.CreateEvent)
	r.GET("/events", handlers.GetEvents)
	r.POST("/events/:id/register", handlers.Register)

	r.Run(":8080")
}
