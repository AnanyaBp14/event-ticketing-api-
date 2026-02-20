package tests

import (
	"sync"
	"testing"

	"event-ticketing-api/internal/config"
	"event-ticketing-api/internal/models"
	"event-ticketing-api/internal/services"
)

func TestConcurrentBooking(t *testing.T) {

	// 🔥 Initialize DB for test
	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.User{}, &models.Event{}, &models.Registration{})

	// 🔥 Create fresh event for testing
	event := models.Event{
		Title:          "Test Event",
		Description:    "Concurrency Test",
		TotalCapacity:  3,
		AvailableSeats: 3,
	}
	config.DB.Create(&event)

	var wg sync.WaitGroup
	successCount := 0
	mu := sync.Mutex{}

	for i := 0; i < 10; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			err := services.RegisterForEvent(1, event.ID)

			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if successCount > 3 {
		t.Errorf("Overbooking occurred! Successful bookings: %d", successCount)
	}
}
