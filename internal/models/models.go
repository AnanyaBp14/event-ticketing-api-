package models

import "time"

type User struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string
	Email string `gorm:"unique"`
}

type Event struct {
	ID             uint      `gorm:"primaryKey"`
	Title          string
	Description    string
	TotalCapacity  int
	AvailableSeats int
	EventDate      time.Time
}

type Registration struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint
	EventID   uint
	CreatedAt time.Time
}