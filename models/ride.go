package models

import "time"

type RideStatus int

const (
	RideStatusCreated RideStatus = iota
	RideStatusBooking
	RideStatusBooked
	RideStatusStarted
	RideStatusCompleted
)

type Ride struct {
	Id          int
	Owner       *User
	Riders      []*User
	Start       *Coordinate
	Destination *Coordinate
	TotalSeats  int
	BookedSeats int
	StartTime   time.Time
	EndTime     time.Time
	Creator     *User
	Updater     *User
	Status      RideStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
