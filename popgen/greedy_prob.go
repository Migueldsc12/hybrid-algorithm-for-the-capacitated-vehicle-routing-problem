package popgen

import (
	"fmt"
	"math/rand"
	"time"
	"github.com/Migueldsc12/Tesis/cvrp"
)

// ------- Algoritmo de construcción de rutas Greedy Probabilístico ------- //
func GreedyProbabilistic(locations []cvrp.Location, vehicleCapacity int) []*cvrp.Route {

	// Semilla aleatoria para que las ejecuciones no sean idénticas
	rand.Seed(time.Now().UnixNano())

	// Validación de demandas
	for _, loc := range locations[1:] { // ignoramos depósito (ID=0)
		if loc.Demand > vehicleCapacity {
			panic(fmt.Sprintf(
				"⚠ Error: el cliente %d tiene demanda %d mayor a la capacidad %d",
				loc.ID, loc.Demand, vehicleCapacity))
		}
	}

	// Rutas resultantes
	routes := []*cvrp.Route{}

	// Mapa con los clientes sin visitar
	unvisited := make(map[int]bool)
	for i := 1; i < len(locations); i++ {
		unvisited[i] = true
	}

	// Matriz de distancias para accesos rápidos
	distanceMatrix := buildDistanceMatrix(locations)

	routeCount := 0 // contador de rutas creadas

	// Mientras existan clientes sin visitar, seguiremos creando rutas
	for len(unvisited) > 0 {

		routeCount++

		// Inicialización de una nueva ruta
		route := cvrp.NewRoute()
		route.Append(locations[0]) // agregamos depósito como punto inicial

		currentLocationID := 0
		remainingCapacity := vehicleCapacity

		step := 0

		// Construcción de la ruta usando selección por ruleta
		for {
			step++

			// 1. Obtener los clientes que caben en la capacidad restante
			candidates := getCandidateClients(unvisited, locations, remainingCapacity)

			// Si no hay candidatos posibles, cerramos la ruta
			if len(candidates) == 0 {
				break
			}

			// 2. Selección por ruleta según distancia inversa
			nextClientID := rouletteWheelSelection(currentLocationID, candidates, distanceMatrix)

			if nextClientID == -1 {
				// No se encontró candidato (caso extremo)
				break
			}

			// 3. Agregamos el cliente seleccionado a la ruta
			route.Append(locations[nextClientID])

			// Reducimos la capacidad disponible
			remainingCapacity -= locations[nextClientID].Demand

			// Marcamos el cliente como visitado
			delete(unvisited, nextClientID)

			// Actualizamos la posición actual
			currentLocationID = nextClientID

			// 4. Medida de seguridad para evitar loops infinitos
			if step > len(locations)*2 {
				fmt.Println("⚠ Advertencia: prevención de loop infinito, cerrando ruta.")
				break
			}
		}

		// Cerrar la ruta regresando al depósito
		route.Append(locations[0])

		// Guardamos la ruta terminada
		routes = append(routes, route)
	}

	return routes
}

// ----  Matriz de Distancias

func buildDistanceMatrix(locations []cvrp.Location) [][]float64 {
	n := len(locations)
	distanceMatrix := make([][]float64, n)

	for i := range distanceMatrix {
		distanceMatrix[i] = make([]float64, n)
		for j := range distanceMatrix[i] {
			// Usamos la función Distance del modelo CVRP
			distanceMatrix[i][j] = locations[i].Distance(locations[j])
		}
	}

	return distanceMatrix
}


// Clientes candidatos que caben en la capacidad restante
func getCandidateClients(unvisited map[int]bool, locations []cvrp.Location, remainingCapacity int) []int {
	candidates := []int{}
	for id := range unvisited {
		// Solo agregamos clientes que aún no están visitados
		// y cuya demanda cabe en la capacidad disponible
		if locations[id].Demand <= remainingCapacity {
			candidates = append(candidates, id)
		}
	}
	return candidates
}

// Selección por ruleta basada en distancia inversa
func rouletteWheelSelection(currentLocationID int, candidates []int, distanceMatrix [][]float64) int {

	// Caso trivial: 0 candidatos → error
	if len(candidates) == 0 {
		return -1
	}

	// Caso trivial: solo 1 candidato → devolverlo directamente
	if len(candidates) == 1 {
		return candidates[0]
	}

	// Calculamos los pesos usando distancia inversa
	weights := make([]float64, len(candidates))
	totalWeight := 0.0

	for i, client := range candidates {
		dist := distanceMatrix[currentLocationID][client]

		// Evitamos división entre cero
		if dist < 1e-6 {
			dist = 1e-6
		}

		// Mayor peso = más probabilidad = clientes cercanos
		weights[i] = 1.0 / dist
		totalWeight += weights[i]
	}

	// Convertimos pesos en probabilidades
	probabilities := make([]float64, len(candidates))
	for i := range probabilities {
		probabilities[i] = weights[i] / totalWeight
	}

	// Selección aleatoria en [0,1]
	r := rand.Float64()
	cumulative := 0.0

	for i, p := range probabilities {
		cumulative += p
		if r <= cumulative {
			return candidates[i]
		}
	}

	// En caso extremo, devolver el último candidato
	return candidates[len(candidates)-1]
}
