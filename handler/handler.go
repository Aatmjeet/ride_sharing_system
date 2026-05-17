package handler

import (
	"Meesho_mc/dto"
	"Meesho_mc/models"
	"Meesho_mc/repository"
	"Meesho_mc/service"
	"Meesho_mc/service/strategy"
	"fmt"
)

type SharedRideBookingSystem struct {
	rideService *service.RideService
	userService *service.UserService
}

func NewSharedRideBookingSystem() *SharedRideBookingSystem {
	// Init repositories
	rideRepository := repository.NewRideRepository()
	userRepository := repository.NewUserRepository()

	nearestDistanceStrategy := strategy.NewNearestDistanceStrategy(5.0)
	rideService := service.NewRideService(rideRepository, userRepository, nearestDistanceStrategy)
	userService := service.NewUserService(userRepository)

	return &SharedRideBookingSystem{
		rideService: rideService,
		userService: userService,
	}
}

func (s *SharedRideBookingSystem) RegisterUser(request *dto.RegisterUserRequest) (*models.User, error) {
	return s.userService.RegisterUser(request)
}

func (s *SharedRideBookingSystem) PrintAllUsers() {
	users := s.userService.ListAllUsers()
	for _, user := range users {
		fmt.Println(user.Name, user.Id)
	}
}

func (s *SharedRideBookingSystem) CreateRide(request *dto.CreateRideRequest) (*models.Ride, error) {
	return s.rideService.CreateRide(request)
}

func (s *SharedRideBookingSystem) PrintAllRides() {
	fmt.Println("--------- All Rides -------")
	for _, ride := range s.rideService.ListAllRides() {
		fmt.Println(ride.Id, ride.Owner.Name)
	}
}

func (s *SharedRideBookingSystem) DiscoverRides(request *dto.RideDiscoveryRequest) ([]*models.Ride, error) {
	return s.rideService.DiscoverRides(request)
}

func (s *SharedRideBookingSystem) BookRide(rideId int, userId int) (*models.Ride, error) {
	return s.rideService.BookRide(rideId, userId)
}
