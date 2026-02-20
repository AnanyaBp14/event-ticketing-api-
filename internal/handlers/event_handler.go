package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"event-ticketing-api/internal/config"
	"event-ticketing-api/internal/models"
	"event-ticketing-api/internal/services"
)

func CreateEvent(c *gin.Context) {
	var event models.Event
	c.BindJSON(&event)

	event.AvailableSeats = event.TotalCapacity
	event.EventDate = time.Now()

	config.DB.Create(&event)

	c.JSON(http.StatusOK, event)
}

func GetEvents(c *gin.Context) {
	var events []models.Event
	config.DB.Find(&events)
	c.JSON(http.StatusOK, events)
}

func Register(c *gin.Context) {
	idParam := c.Param("id")
	eventID, _ := strconv.Atoi(idParam)

	var input struct {
		UserID uint
	}
	c.BindJSON(&input)

	err := services.RegisterForEvent(input.UserID, uint(eventID))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registered successfully"})
}