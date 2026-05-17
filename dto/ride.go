package dto

import (
	"Meesho_mc/models"
	"time"
)

type RideDiscoveryRequest struct {
	CustomerId   int
	CustomerName string
	Start        *models.Coordinate
	End          *models.Coordinate
}

type CreateRideRequest struct {
	CustomerName string
	CustomerId   int
	Customer     *models.User
	Start        *models.Coordinate
	End          *models.Coordinate
	TotalSeats   int
	StartTime    time.Time
}

type RegisterUserRequest struct {
	CustomerId int
	Name       string
}

type BookRideRequest struct {
	RideId int
	Rider  *models.User
}
