package repository

import (
	"Meesho_mc/dto"
	"Meesho_mc/errors"
	"Meesho_mc/models"
	"sync"
	"time"
)

type RideRepository struct {
	rides []*models.Ride
	mu    sync.RWMutex
}

func NewRideRepository() *RideRepository {
	return &RideRepository{
		rides: make([]*models.Ride, 0),
	}
}

func (repo *RideRepository) CreateRide(request *dto.CreateRideRequest) (*models.Ride, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	rideId := len(repo.rides) + 1

	newRide := &models.Ride{
		Id:          rideId,
		Owner:       request.Customer,
		Creator:     request.Customer,
		Start:       request.Start,
		Destination: request.End,
		TotalSeats:  request.TotalSeats,
		BookedSeats: 0,
		Riders:      make([]*models.User, 0),
		StartTime:   request.StartTime,
		Status:      models.RideStatus(0),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	repo.rides = append(repo.rides, newRide)

	return newRide, nil
}

func (repo *RideRepository) GetRide(id int) (*models.Ride, error) {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	for _, ride := range repo.rides {
		if ride.Id == id {
			return ride, nil
		}
	}
	return nil, errors.NewException(errors.ErrorCodeNotFound, "Ride not found")
}

func (repo *RideRepository) ListAllRides() []*models.Ride {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	return repo.rides
}

func (repo *RideRepository) ListAllActiveRides() []*models.Ride {
	repo.mu.RLock()
	defer repo.mu.RUnlock()

	activeRides := make([]*models.Ride, 0)

	for _, ride := range repo.rides {
		if ride.Status == models.RideStatus(0) || ride.Status == models.RideStatus(1) {
			activeRides = append(activeRides, ride)
		}
	}
	return activeRides
}

func (repo *RideRepository) BookRide(request *dto.BookRideRequest) (*models.Ride, error) {
	repo.mu.Lock()
	defer repo.mu.Unlock()

	var rideToBook *models.Ride
	for _, ride := range repo.rides {
		if ride.Id == request.RideId {
			rideToBook = ride
		}
	}
	if rideToBook == nil {
		return nil, errors.NewException(errors.ErrorCodeNotFound, "Ride not found")
	}

	if rideToBook.BookedSeats < rideToBook.TotalSeats {
		rideToBook.BookedSeats += 1
		rideToBook.Riders = append(rideToBook.Riders, request.Rider)

		// Move status to booking
		if rideToBook.Status == models.RideStatus(0) {
			rideToBook.Status = models.RideStatus(1)
		}

		if rideToBook.BookedSeats == rideToBook.TotalSeats {
			rideToBook.Status = models.RideStatus(2)
		}

		return rideToBook, nil
	}

	return nil, errors.NewException(errors.ErrorCodeNotFound, "Ride already booked")

}
