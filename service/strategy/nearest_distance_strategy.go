package strategy

import (
	"Meesho_mc/dto"
	"Meesho_mc/models"
	"Meesho_mc/utils"
)

type NearestDistanceStrategy struct {
	minDistance float64
}

func NewNearestDistanceStrategy(minDistance float64) RideDiscoveryStrategy {
	return &NearestDistanceStrategy{
		minDistance: minDistance,
	}
}

func (nds *NearestDistanceStrategy) DiscoverRide(request *dto.RideDiscoveryRequest, availableRides []*models.Ride) []*models.Ride {
	var potentialRides []*models.Ride
	for _, ride := range availableRides {
		distanceFromSource := utils.DistanceBetweenLocations(request.Start, ride.Start)
		distanceFromDestination := utils.DistanceBetweenLocations(request.End, ride.Destination)

		if distanceFromSource <= nds.minDistance && distanceFromDestination <= nds.minDistance {
			potentialRides = append(potentialRides, ride)
		}
	}
	return potentialRides
}
