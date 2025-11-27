package popgen

import (
	"fmt"
	"math/rand"
	"time"
	"github.com/Migueldsc12/Tesis/cvrp"
)

func GreedyProbabilistic(locations []cvrp.Location, vehicleCapacity int) []*cvrp.Route {
	rand.Seed(time.Now().UnixNano())

	// Validacion de demandas
	for _, loc := range locations[1:] {
		if loc.Demand > vehicleCapacity {
			panic(fmt.Sprintf("Cliente %d tiene demanda mayor que la capacidad del vehículo", loc.ID))
		}
	}

	routes := []*cvrp.Route{}
	unvisited := make(map[int]bool)
	for  i := 1; i < len(locations); i++ {
	unvisited[i] = true
	}

	distanceMatrix := buildDistanceMatrix(locations)

	routeCount := 0

	for len(unvisited) > 0 {
		routeCount++

		route := cvrp.NewRoute()
		route.Append(locations[0]) // empezar en depsito

		currentLocationID := 0
		remainingCapacity := vehicleCapacity

		step := 0
		for {
			step++
			candidates := getCandidateClients(unvisited, locations, remainingCapacity)

			if len(candidates) == 0 {
				break
			}

			nextClientID := rouletteWheelSelection(currentLocationID, candidates, distanceMatrix)
			if nextClientID == -1 {
				break
			}

			route.Append(locations[nextClientID])

			remainingCapacity -= locations[nextClientID].Demand
			delete(unvisited, nextClientID)
			currentLocationID = nextClientID

			if step > len(locations)*2 {
				break
			}
		}

		route.Append(locations[0])
		routes = append(routes, route)
	}

	return routes
}

func buildDistanceMatrix(locations []cvrp.Location) [][]float64 {
	n := len(locations)
	distanceMatrix := make([][]float64, n)
	for i := range distanceMatrix {
		distanceMatrix[i] = make([]float64, n)
		for j := range distanceMatrix[i] {
			distanceMatrix[i][j] = locations[i].Distance(locations[j])
		}
	}
	return distanceMatrix
}

// Obtiene clientes no visitados que caben en la ruta
func getCandidateClients(unvisited map[int]bool, locations []cvrp.Location, remainingCapacity int) []int {
	candidates := []int{}
	for id := range unvisited {
		if locations[id].Demand <= remainingCapacity {
			candidates = append(candidates, id)
		}
	}
	return candidates
}

func rouletteWheelSelection(currentLocationID int, candidates []int, distanceMatrix [][]float64) int {
	if len(candidates) == 0 {
		return -1
	}
	if len(candidates) == 1 {
		return candidates[0]
	}

	weights := make([]float64, len(candidates))
	totalWeight := 0.0

	for i, client := range candidates {
		dist := distanceMatrix[currentLocationID][client]
		if dist < 1e-6 {
			dist = 1e-6
		}
		weights[i] = 1.0 / dist
		totalWeight += weights[i]
	}

	probabilities := make([]float64, len(candidates))
	for i := range probabilities {
		probabilities[i] = weights[i] / totalWeight
	}

	r := rand.Float64()
	cumulative := 0.0
	for i, p := range probabilities {
		cumulative += p
		if r <= cumulative {
			return candidates[i]
		}
	}

	return candidates[len(candidates)-1] // fallback
}
