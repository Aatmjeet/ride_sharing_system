package utils

import (
	"Meesho_mc/models"
	"math"
)

const (
	LocationConstantMultiplier = 111
)

func DistanceBetweenLocations(source *models.Coordinate, end *models.Coordinate) float64 {
	return math.Sqrt(math.Pow(source.Latitude-end.Latitude, 2)+math.Pow(source.Longitude-end.Longitude, 2)) * LocationConstantMultiplier
}
