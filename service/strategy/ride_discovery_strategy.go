package strategy

import (
	"Meesho_mc/dto"
	"Meesho_mc/models"
)

type RideDiscoveryStrategy interface {
	DiscoverRide(request *dto.RideDiscoveryRequest, availableRides []*models.Ride) []*models.Ride
}
