package main

import (
	"github.com/Migueldsc12/Tesis/internal/algorithms/population"
	"github.com/Migueldsc12/Tesis/internal/io"
)

func main() {
	locations := []core.Location{
		{ID: 0, X: 0, Y: 0, Demand: 0},
		{ID: 1, X: 2, Y: 3, Demand: 2},
		{ID: 2, X: 5, Y: 1, Demand: 1},
		{ID: 3, X: 1, Y: 4, Demand: 3},
		{ID: 4, X: 3, Y: 5, Demand: 2},
		{ID: 5, X: 4, Y: 4, Demand: 1},
	}

	vehicleCapacity := 5

	// routes := population.GreedyProbabilistic(locations, vehicleCapacity)
	// core.SaveCVRPToJSON(locations, routes, vehicleCapacity, "solGP.json")
	// core.SaveCVRPToJSON(locations, routes, vehicleCapacity, "solC.json")

}
