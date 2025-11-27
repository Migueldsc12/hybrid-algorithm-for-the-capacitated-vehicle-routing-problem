package main

import (
	"fmt"
	"github.com/Migueldsc12/Tesis/cvrp"
	"github.com/Migueldsc12/Tesis/popgen"
)

func main() {
	fmt.Println("=== Prueba GP ===")

	locations := []cvrp.Location{
		{ID: 0, X: 0, Y: 0, Demand: 0},
		{ID: 1, X: 2, Y: 3, Demand: 2},
		{ID: 2, X: 5, Y: 1, Demand: 1},
		{ID: 3, X: 1, Y: 4, Demand: 3},
		{ID: 4, X: 3, Y: 5, Demand: 2},
	}

	vehicleCapacity := 5

	routes := popgen.GreedyProbabilistic(locations, vehicleCapacity)

	for i, route := range routes {
		fmt.Printf("Ruta %d: %v\n", i+1, route.ToSlice())
		totalDist := cvrp.TotalDistance(route, locations)
		fmt.Printf("Distancia total de la ruta: %.2f\n", totalDist)
	}
}
