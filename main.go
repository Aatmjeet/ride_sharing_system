package main

import (
	"Meesho_mc/dto"
	"Meesho_mc/handler"
	"Meesho_mc/models"
	"fmt"
	"time"
)

func main() {
	fmt.Println("Meesho machine coding.")

	// All users will go from start to end.

	//  User System -> For the sake of simplicity assuming users already (inject User_id)

	// Ride -> (id, start_end, end_point, status: Created, booking, fullfilled, total_seats, seats_booked)

	// Register User
	// Create ride -> ()
	// Ride discover -> Start and end destination. Where we would want to consider that start and end are in under 5k radius.
	// once a Ride has been booked, we would want to hide from all potential users.
	// Strategy on how to discover ride: Distance strategy.
	// Book ride API -> a user finally books.
	// Lat long to distance
	// distance = sqrt((lat2-lat1)² + (long2-long1)²) * 111

	sharedRideBookingSystem := handler.NewSharedRideBookingSystem()

	// Create John
	sharedRideBookingSystem.RegisterUser(&dto.RegisterUserRequest{Name: "John"})

	// Alice
	sharedRideBookingSystem.RegisterUser(&dto.RegisterUserRequest{Name: "Alice"})

	// Mike
	sharedRideBookingSystem.RegisterUser(&dto.RegisterUserRequest{Name: "Mike"})

	// Bob
	sharedRideBookingSystem.RegisterUser(&dto.RegisterUserRequest{Name: "Bob"})

	// Printing all the users
	sharedRideBookingSystem.PrintAllUsers()

	// John creates a ride
	//4 12.9716 77.5946 12.9816 77.6946 0900
	now := time.Now()
	_, err := sharedRideBookingSystem.CreateRide(&dto.CreateRideRequest{
		CustomerName: "John",
		TotalSeats:   4.0,
		Start: &models.Coordinate{
			Latitude:  12.9716,
			Longitude: 77.5946,
		},
		End: &models.Coordinate{
			Latitude:  12.9816,
			Longitude: 77.6946,
		},
		StartTime: time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location()),
	})
	if err != nil {
		fmt.Println(err)
	}

	// Mike creates a ride
	//6 12.9815 77.5932 12.9915 77.6932 0900
	now = time.Now()
	_, err = sharedRideBookingSystem.CreateRide(&dto.CreateRideRequest{
		CustomerName: "Mike",
		TotalSeats:   6.0,
		Start: &models.Coordinate{
			Latitude:  12.9815,
			Longitude: 77.5932,
		},
		End: &models.Coordinate{
			Latitude:  12.9915,
			Longitude: 77.6932,
		},
		StartTime: time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, now.Location()),
	})
	if err != nil {
		fmt.Println(err)
	}

	// Printing all rides
	sharedRideBookingSystem.PrintAllRides()

	// Find rides for alice
	//12.9716 77.5946 12.9816 77.6946
	rides, _ := sharedRideBookingSystem.DiscoverRides(&dto.RideDiscoveryRequest{
		CustomerName: "Alice",
		Start: &models.Coordinate{
			Latitude:  12.9816,
			Longitude: 77.5946,
		},
		End: &models.Coordinate{
			Latitude:  12.9816,
			Longitude: 77.6946,
		},
	})

	for _, ride := range rides {
		fmt.Println(ride.Id, ride.Owner.Name)
	}

	_, err = sharedRideBookingSystem.BookRide(1, 2)
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Printf("Ride %d booked successfully \n", 1)
	}

	// Find rides for Bob
	// 12.9716 77.5946 12.9816 77.6946
	rides, _ = sharedRideBookingSystem.DiscoverRides(&dto.RideDiscoveryRequest{
		CustomerName: "Bob",
		Start: &models.Coordinate{
			Latitude:  12.9716,
			Longitude: 77.5946,
		},
		End: &models.Coordinate{
			Latitude:  12.9816,
			Longitude: 77.6946,
		},
	})

	for _, ride := range rides {
		fmt.Println(ride.Id, ride.Owner.Name)
	}
}
