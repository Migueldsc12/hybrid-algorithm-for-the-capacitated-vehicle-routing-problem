package core

import "math"

// SplitOptimal aplica el algoritmo de partición óptima
// Recibe la distMatrix precalculada para evitar reconstruirla en cada llamada
func SplitOptimal(giantTour []int, locations []Location, capacity int, distMatrix [][]float64) []*Route {

	// 1. Preparación de datos
	tour := []int{}
	for _, id := range giantTour {
		if id != 0 {
			tour = append(tour, id)
		}
	}

	n := len(tour)

	// V[i] almacenará el costo mínimo acumulado para atender a los primeros i clientes
	V := make([]float64, n+1)

	P := make([]int, n+1)

	// Inicializamos V con infinito, excepto el punto de partida V[0]
	for i := 1; i <= n; i++ {
		V[i] = math.MaxFloat64
	}
	V[0] = 0

	// 2. Construcción del Grafo Auxiliar y Búsqueda del Camino Más Corto
	for i := 0; i < n; i++ {

		// Si V[i] es infinito, no podemos alcanzar este estado (no debería pasar)
		if V[i] == math.MaxFloat64 {
			continue
		}

		load := 0
		cost := 0.0

		// Exploramos rutas posibles comenzando después del cliente i
		for j := i + 1; j <= n; j++ {

			currClientID := tour[j-1]
			currClient := locations[currClientID]

			// --- A. Chequeo de Capacidad ---
			load += currClient.Demand
			if load > capacity {
				break
			}

			// --- B. Cálculo Incremental del Costo de la Ruta ---
			if j == i+1 {
				cost = distMatrix[0][currClientID] + distMatrix[currClientID][0]
			} else {

				// 1. Quitamos el viaje de vuelta al depósito del cliente anterior
				prevClientID := tour[j-2]
				cost -= distMatrix[prevClientID][0]

				// 2. Sumamos viaje del anterior al actual
				cost += distMatrix[prevClientID][currClientID]

				// 3. Sumamos nuevo viaje de vuelta al depósito
				cost += distMatrix[currClientID][0]
			}

			// --- C. Actualización de Bellman ---
			if V[i]+cost < V[j] {
				V[j] = V[i] + cost
				P[j] = i
			}
		}
	}

	// 3. Reconstrucción de la Solución
	routes := []*Route{}
	curr := n

	// Vamos desde el final hacia el principio usando los predecesores
	for curr > 0 {
		start := P[curr]

		newRoute := NewRoute()
		newRoute.Append(locations[0])

		// Agregamos los clientes del segmento
		for k := start; k < curr; k++ {
			clientID := tour[k]
			newRoute.Append(locations[clientID])
		}

		newRoute.Append(locations[0]) // Fin en Depósito

		routes = append(routes, newRoute)

		curr = start
	}

	// Invertir el orden de las rutas para que coincida con el tour original
	for i, j := 0, len(routes)-1; i < j; i, j = i+1, j-1 {
		routes[i], routes[j] = routes[j], routes[i]
	}

	return routes
}
