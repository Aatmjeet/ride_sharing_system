package service

import (
	"Meesho_mc/dto"
	"Meesho_mc/models"
	"Meesho_mc/repository"
	"Meesho_mc/service/strategy"
)

type RideService struct {
	rideRepository       *repository.RideRepository
	userRepository       *repository.UserRepository
	rideDiscoverStrategy strategy.RideDiscoveryStrategy
}

func NewRideService(rideRepository *repository.RideRepository, userRepository *repository.UserRepository, rideDiscoverStrategy strategy.RideDiscoveryStrategy) *RideService {
	return &RideService{
		rideRepository:       rideRepository,
		userRepository:       userRepository,
		rideDiscoverStrategy: rideDiscoverStrategy,
	}
}

func (rs *RideService) CreateRide(request *dto.CreateRideRequest) (*models.Ride, error) {
	driver, err := rs.userRepository.FindByName(request.CustomerName)
	if err != nil {
		return nil, err
	}

	request.Customer = driver

	return rs.rideRepository.CreateRide(request)
}

func (rs *RideService) GetRideById(id int) (*models.Ride, error) {
	return rs.rideRepository.GetRide(id)
}

func (rs *RideService) GetRide(id int) (*models.Ride, error) {
	return rs.rideRepository.GetRide(id)
}

func (rs *RideService) DiscoverRides(request *dto.RideDiscoveryRequest) ([]*models.Ride, error) {
	queryUser, err := rs.userRepository.FindByName(request.CustomerName)
	if err != nil {
		return nil, err
	}
	availableRides := rs.rideRepository.ListAllActiveRides()

	// Filtering user's own ride
	filteredRides := make([]*models.Ride, 0)
	for _, ride := range availableRides {
		if ride.Owner.Id != queryUser.Id {
			filteredRides = append(filteredRides, ride)
		}
	}

	return rs.rideDiscoverStrategy.DiscoverRide(request, filteredRides), nil
}

func (rs *RideService) ListAllRides() []*models.Ride {
	return rs.rideRepository.ListAllRides()
}

func (rs *RideService) BookRide(rideId int, userId int) (*models.Ride, error) {
	user, err := rs.userRepository.GetUser(userId)
	if err != nil {
		return nil, err
	}
	rideBookingRequest := &dto.BookRideRequest{
		RideId: rideId,
		Rider:  user,
	}

	return rs.rideRepository.BookRide(rideBookingRequest)
}

func (rs *RideService) setStrategy(rideDiscoverStrategy strategy.RideDiscoveryStrategy) {
	rs.rideDiscoverStrategy = rideDiscoverStrategy
}
