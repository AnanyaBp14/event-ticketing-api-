package services

import (
	"errors"

	"event-ticketing-api/internal/config"
	"event-ticketing-api/internal/models"

	"gorm.io/gorm/clause"
)

func RegisterForEvent(userID uint, eventID uint) error {

	tx := config.DB.Begin()

	var event models.Event
	if err := tx.
		Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&event, eventID).Error; err != nil {
		tx.Rollback()
		return err
	}

	if event.AvailableSeats <= 0 {
		tx.Rollback()
		return errors.New("event full")
	}

	event.AvailableSeats -= 1
	tx.Save(&event)

	reg := models.Registration{
		UserID:  userID,
		EventID: eventID,
	}

	tx.Create(&reg)

	return tx.Commit().Error
}
